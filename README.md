# 计算机系统结构 · 总学习器

> 作者：**千萱** · GitHub：[@Qianxuan0222](https://github.com/Qianxuan0222)

一个 **Windows 原生桌面学习器**（Go + WebView2），把《计算机系统结构》五章做成可交互的"一对一课堂"：

| 章节 | 内容 |
|---|---|
| 第一章 | 计算机系统结构的基本概念（层次结构、Flynn/冯氏/汉德勒、Amdahl、CPI） |
| 第二章 | 指令系统（数据表示、哈夫曼/扩展编码、RISC） |
| 第三章 | 存储系统（并行存储、Cache 地址映像、LRU、写策略、虚存、保护） |
| 第四章 | 流水线技术（性能/相关/非线性调度/超标量/VLIW/向量链接） |
| 第五章 | 并行处理机和多处理机（互连函数、单级/多级互连网、STARAN/omega） |

每一章都有：**分步精讲、例题推导、动画/时空图、PPT 图表、小测验、速记卡、AI 答疑、笔记**。

## 功能

- **总学习器**：顶部五章导航，随时切换；记住上次章节。
- **AI 答疑**：内置五章知识库，按章节范围回答；每条回答可 **📌 一键存为笔记**。
- **笔记**：卡片列表、全屏编辑、**荧光笔**（黄/绿/蓝/红）、插入 AI 回答、导出/导入 JSON；五章 + 总学习器共享同一份笔记。
- **动画**：Amdahl 时间条、CPI 加权条、哈夫曼树、FIFO/LRU 地址流、流水线时空图，可暂停/单步/调速。
- **PPT 图表**：第四章 37 张图表已内嵌，点击放大。
- **离线可用**：所有内容打进 exe；只有「问 AI」需要联网和 API Key。

## 下载与运行

1. 在仓库的 **Releases** 页下载 `总学习器.exe`（或直接从 `release/` 目录取）；
2. 双击运行（Windows 10/11，需要系统自带 **WebView2 运行时**，一般已预装）；
3. 首次运行会在同目录生成 `webview-data/`（本地数据目录，**别删**，笔记存在这里）。

## 配置 AI（可选）

公开版**不内置 API Key**。在 `总学习器.exe` 同目录新建 `config.json`：

```json
{
  "apiKey": "YOUR_API_KEY",
  "baseUrl": "https://api.deepseek.com",
  "model": "deepseek-v4-pro",
  "effort": "max",
  "port": 8765
}
```

保存后重启 exe，右下角「问 AI」显示 🟢 即可。没有 Key 时，网页内容、测验、笔记仍可正常使用。

## 笔记与数据

- 笔记同时写入同目录的 `notes.json`（网页版的 Node 服务与 exe 的 Go 服务共用）；
- 把 exe 放在本目录时，**网页版和 exe 的笔记直接互通**，无需导入导出；
- 浏览器本地仍保留缓存（`webview-data/`、localStorage），断网也能查看；
- 「📝 我的笔记」也支持导出/导入 JSON（换电脑时用）；
- `notes.json`、`webview-data/` 属于个人数据，**不要**提交到公开仓库。

## 从源码构建

依赖：**Go 1.23+**、**MinGW（windres，用于图标和版本信息）**、WebView2 运行时。

```bash
cd source

# 1) 生成 Windows 资源（图标 + 版本信息：作者 千萱）
windres --codepage=65001 app.rc -O coff -o app.syso

# 2) 编译（无控制台窗口）
go build -ldflags "-H windowsgui -s -w" -o 总学习器.exe .
```

- `web/`（五章 HTML + 总学习器）与 `knowledge/`（五章知识库）通过 `go:embed` 打进 exe；
- `config.json` 是内置默认配置；运行时会优先读取 **exe 同目录的 config.json**（方便不重新编译就换 Key）；
- 图标/版本信息在 `app.rc` 中：`CompanyName = 千萱`。

## 目录结构

```
├─ README.md
├─ LICENSE
├─ .gitignore
├─ config.example.json
├─ release/                  # 公开版 exe（发 Releases 用）
└─ source/
   ├─ main.go                # WebView2 窗口 + 内置 HTTP 服务 + AI 代理
   ├─ go.mod / go.sum
   ├─ app.rc / app.ico       # 图标与版本信息
   ├─ config.json            # 内置配置（公开版 apiKey 留空）
   ├─ web/                   # 五章 + 总学习器（go:embed）
   └─ knowledge/             # 五章知识库（go:embed）
```

## 安全提醒

- API Key 只保存在本机 `config.json`（或内置配置）里，不会上传；
- 仓库里的 `source/config.json` 请保持 `apiKey` 为空；真实 Key 只放在 **exe 同目录**的 `config.json`；
- 公开仓库**不要提交**带 Key 的 `config.json`、`webview-data/` 或个人版 exe；
- 如果 Key 曾经泄露，请到 DeepSeek 控制台吊销并重新生成。

## License

MIT © 2026 千萱 (Qianxuan0222)
