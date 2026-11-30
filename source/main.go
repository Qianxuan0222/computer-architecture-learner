package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	webview2 "github.com/jchv/go-webview2"
)

//go:embed web/* knowledge/* config.json
var assets embed.FS

type Config struct {
	APIKey  string `json:"apiKey"`
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	Port    int    `json:"port"`
	Effort  string `json:"effort"`
}

type Msg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatReq struct {
	Question string `json:"question"`
	History  []Msg  `json:"history"`
	Scope    string `json:"scope"`
}

var cfg Config
var knowledge = map[string]string{}
var cnNum = map[int]string{1: "一", 2: "二", 3: "三", 4: "四", 5: "五"}

const SYSTEM = `你叫“鲸鱼老师”，是《计算机系统结构》课程的辅导老师，面向零基础学生。回答必须准确、贴近教材，先通俗再严谨；计算题要写公式和每一步；用短段落、分点，适合手机阅读；不要使用 LaTeX；只答当前章节范围。`

func initLog() {
	f, err := os.OpenFile(path.Join(os.TempDir(), "zongxuexi.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err == nil {
		log.SetOutput(f)
	}
}

func jsonResp(w http.ResponseWriter, code int, obj interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(obj)
}

func mimeOf(p string) string {
	switch strings.ToLower(path.Ext(p)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, 200, map[string]interface{}{
		"ok": true, "hasKey": cfg.APIKey != "", "model": cfg.Model,
		"baseUrl": cfg.BaseURL, "hasKnowledge": len(knowledge) > 0,
	})
}

var notesMu sync.Mutex

func notesFile() string {
	exe, _ := os.Executable()
	return filepath.Join(filepath.Dir(exe), "notes.json")
}

func notesHandler(w http.ResponseWriter, r *http.Request) {
	notesMu.Lock()
	defer notesMu.Unlock()
	switch r.Method {
	case "GET":
		b, err := os.ReadFile(notesFile())
		if err != nil || len(b) == 0 {
			b = []byte("[]")
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(b)
	case "POST":
		b, _ := io.ReadAll(io.LimitReader(r.Body, 5<<20))
		var arr []json.RawMessage
		if json.Unmarshal(b, &arr) != nil {
			jsonResp(w, 400, map[string]string{"error": "bad_json"})
			return
		}
		os.WriteFile(notesFile(), b, 0644)
		jsonResp(w, 200, map[string]interface{}{"ok": true, "count": len(arr)})
	default:
		w.WriteHeader(405)
	}
}

func chat(w http.ResponseWriter, r *http.Request) {
	data, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var req ChatReq
	if err := json.Unmarshal(data, &req); err != nil {
		jsonResp(w, 400, map[string]string{"error": "bad_json"})
		return
	}
	q := strings.TrimSpace(req.Question)
	if q == "" {
		jsonResp(w, 400, map[string]string{"error": "empty", "message": "问题为空"})
		return
	}
	scope := req.Scope
	hint := map[string]string{
		"ch1": "（本次只讨论第一章：计算机系统结构的基本概念）",
		"ch2": "（本次只讨论第二章：指令系统）",
		"ch3": "（本次只讨论第三章：存储系统）",
		"ch4": "（本次只讨论第四章：流水线技术）",
		"ch5": "（本次只讨论第五章：并行处理机和多处理机）",
	}[scope]
	sys := SYSTEM + hint
	if k := knowledge[scope]; k != "" {
		sys += "\n\n【本程序内置知识库（以此为准）】\n" + k
	}
	msgs := []Msg{{Role: "system", Content: sys}}
	for _, h := range req.History {
		if h.Role != "" && h.Content != "" {
			msgs = append(msgs, h)
		}
	}
	msgs = append(msgs, Msg{Role: "user", Content: q})

	body := map[string]interface{}{
		"model": cfg.Model, "messages": msgs, "temperature": 0.3,
		"max_tokens": 3000, "stream": false,
	}
	if cfg.Effort != "" {
		body["effort"] = cfg.Effort
	}
	jb, _ := json.Marshal(body)
	base := strings.TrimRight(cfg.BaseURL, "/")
	httpReq, err := http.NewRequest("POST", base+"/chat/completions", strings.NewReader(string(jb)))
	if err != nil {
		jsonResp(w, 500, map[string]string{"error": "request", "message": err.Error()})
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		jsonResp(w, 502, map[string]string{"error": "upstream", "message": err.Error()})
		return
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		jsonResp(w, 502, map[string]string{"error": "upstream", "message": string(raw)})
		return
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		jsonResp(w, 502, map[string]string{"error": "parse", "message": string(raw)})
		return
	}
	jsonResp(w, 200, map[string]string{"answer": out.Choices[0].Message.Content})
}

func mapAsset(p string) string {
	switch p {
	case "", "总学习器.html":
		return "index.html"
	case "第一章·互动学习器.html":
		return "ch1.html"
	case "第二章·互动学习器.html":
		return "ch2.html"
	case "第三章·互动学习器.html":
		return "ch3.html"
	case "第四章·互动学习器.html":
		return "ch4.html"
	case "第五章·互动学习器.html":
		return "ch5.html"
	}
	return p
}

func static(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p == "" {
		p = "总学习器.html"
	}
	if dec, err := url.PathUnescape(p); err == nil {
		p = dec
	}
	p = mapAsset(p)
	data, err := assets.ReadFile("web/" + p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mimeOf(p))
	w.Write(data)
}

func main() {
	initLog()
	log.Println("=== start ===")
	exePath, _ := os.Executable()
	extCfg := filepath.Join(filepath.Dir(exePath), "config.json")
	if b, err := os.ReadFile(extCfg); err == nil {
		json.Unmarshal(b, &cfg)
		log.Println("config: external", extCfg)
	} else {
		raw, err := assets.ReadFile("config.json")
		if err != nil {
			log.Println("config read err:", err)
		}
		json.Unmarshal(raw, &cfg)
		log.Println("config: embedded")
	}
	if cfg.Port == 0 {
		cfg.Port = 8765
	}
	for i := 1; i <= 5; i++ {
		name := fmt.Sprintf("knowledge/k%d.md", i)
		b, err := assets.ReadFile(name)
		if err == nil {
			knowledge["ch"+strconv.Itoa(i)] = string(b)
		}
	}
	log.Println("knowledge loaded:", len(knowledge), "key:", cfg.APIKey != "")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", health)
	mux.HandleFunc("/api/notes", notesHandler)
	mux.HandleFunc("/api/chat", chat)
	mux.HandleFunc("/go", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/"+url.PathEscape("总学习器.html"), http.StatusFound)
	})
	mux.HandleFunc("/", static)

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	go func() {
		log.Println("listen:", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Println("listen err:", err)
		}
	}()
	time.Sleep(300 * time.Millisecond)

	if os.Getenv("SERVER_ONLY") != "" {
		log.Println("server-only mode")
		select {}
	}

	dataPath := filepath.Join(filepath.Dir(exePath), "webview-data")
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataPath,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "计算机系统结构 · 总学习器",
			Width:  1280,
			Height: 860,
			Center: true,
			IconId: 1,
		},
	})
	if w == nil {
		log.Println("webview init failed")
		return
	}
	defer w.Destroy()
	w.Navigate("http://127.0.0.1:" + strconv.Itoa(cfg.Port) + "/go")
	w.Run()
}
