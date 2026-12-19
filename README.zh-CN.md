<p align="center">
  <img src="assets/banner.png" alt="PDF Previewer" width="100%">
</p>

# PDF Previewer

[English](README.md) · [官方网站](https://evilirving.github.io/pdf-previewer/) · [下载](https://github.com/EvilIrving/pdf-previewer/releases/latest) · [架构说明](ARCHITECTURE.md)

一款安静、轻快的本地离线 PDF 阅读器，支持 macOS、Windows 与 Linux。打开整个文件夹即可在侧栏折叠浏览全部 PDF、查看真实章节目录，并自动记住上次读到的文件夹、文件、页码与缩放比例。所有文件与阅读记录只保留在本机，不需要服务器，也不需要账号。

## 下载安装

前往 [GitHub Releases](https://github.com/EvilIrving/pdf-previewer/releases/latest) 获取 macOS（Apple Silicon 与 Intel）、Windows（x64 与 ARM64）以及 Linux（x64 与 ARM64）的最新桌面安装包。

## 功能特点

- **文件夹目录树与即时过滤**：打开整个目录自动列出所有 PDF，支持折叠子文件夹并按文件名即时过滤。
- **真实 PDF 章节目录**：自动读取文档内嵌书签大纲，在侧栏点击章节标题即可跳转到对应页码。
- **即开即看的清晰页面**：翻到哪页就按屏幕分辨率清晰显示哪页，同时在后台准备好下一页，打开大文件也不会卡顿。
- **自适应缩放与 50%–200% 调节**：普通多页文档自动适应页面，单页长图 PDF 自动适应宽度，并支持在 50% 到 200% 之间自由缩放。
- **自动记住阅读进度**：在本地保存上次打开的文件夹、当前文件、页码、缩放比例以及界面语言与深浅色偏好，下次打开直接接着读。
- **简洁的桌面操作**：提供深色模式、简体中文与英文切换、系统菜单栏以及完整的键盘快捷键。
- **命令行工具**：支持在终端查看 PDF 页数与章节大纲（`-info`），或将指定页导出为 PNG 图片（`-render`）。

## 快捷键

| 快捷键 | 功能 |
| --- | --- |
| `Cmd+O` / `Ctrl+O` | 打开文件夹 |
| `Cmd+Shift+O` / `Ctrl+Shift+O` | 打开 PDF 文件 |
| `+` / `=` | 放大（+10%） |
| `-` | 缩小（-10%） |
| `Cmd+0` / `Ctrl+0` | 重置缩放至 100% |
| `Alt+←` / `Alt+→` | 切换上一个 / 下一个 PDF 文件 |
| `←` / `→` 或 `PageUp` / `PageDown` | 上一页 / 下一页 |

## 命令行用法

```sh
# 启动桌面窗口并直接打开指定文件夹或 PDF
GOWORK=off go run . /path/to/books

# 查看 PDF 页数、页面尺寸与章节目录
GOWORK=off go run . -info /path/to/book.pdf
GOWORK=off go run . -info /path/to/book.pdf -json

# 将指定页导出为 PNG 图片
GOWORK=off go run . -render /path/to/book.pdf -page 1 -dpi 144 -out page1.png
```

## 从源码运行

需要 Go 1.27.5 或更高版本。

```sh
GOWORK=off go run .
GOWORK=off go test ./...
```

跨平台打包流程、完整验证命令与内部架构请查看 [ARCHITECTURE.md](ARCHITECTURE.md) 与 [AGENTS.md](AGENTS.md)。

## 开源协议

MIT — 详见 [LICENSE](LICENSE)。
