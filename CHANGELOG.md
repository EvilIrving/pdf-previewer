# Changelog

All notable changes to PDF Previewer are documented in this file.

## [2.0.0] - 2026-12-19

### Added
- Native cross-platform desktop application built with Go 1.27.5, NSGo v0.7.0, and `nsgo-ui` for macOS, Windows, and Linux (arm64 and x64).
- Pure-Go PDF rendering engine (`internal/pdfdoc`) powered by `go-pdfium/webassembly` (wazero, zero CGO) with real PDFium rasterization, nested PDF outline/bookmark extraction, and bounded LRU bitmap caching.
- Native desktop UI with collapsible sidebar (`Files` and `Outline` tabs via `pkg/tabs`), file filter search, high-DPI page viewport, page jump input, zoom slider (50%–200%), auto-fit mode (`Fit Page` for standard multi-page PDFs, `Fit Width` for tall single-page PDFs), dark mode toggle, toast notifications, and bilingual English / Simplified Chinese interface.
- Native OS file/folder pickers, application menu bar, OS file-open associations, and keyboard shortcuts (`+`/`-`, `Cmd/Ctrl+0`, `Cmd/Ctrl+O`, `Cmd/Ctrl+Shift+O`, `Alt+Left`/`Alt+Right`, `Left`/`Right`/`PageUp`/`PageDown`).
- Atomic reading progress and workspace state persistence in `~/.pdf-previewer/state.json`.
- Scriptable CLI inspection and rasterization flags (`-info`, `-info -json`, `-render -page -dpi -out`, `-version`).
- Agent-ready `nsgo-ui` `agent.Bridge` + MCP registration (`ui_snapshot`, `ui_query`, `ui_act`) verified with WAI-ARIA and agent-readiness contract tests.
- Programmatic 1024x1024 app icon (`assets/logo.svg` + `cmd/genicon` -> `assets/Icon.png`), official static product website (`website/`), and GitHub Actions CI, Release, and GitHub Pages workflows.
