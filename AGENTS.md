# AGENTS.md

Guidance for coding agents and contributors working in `github.com/EvilIrving/pdf-previewer` (`CLAUDE.md` symlinks here).

## Stack & Toolchain

- Go `1.27.5`, pure Go (`CGO_ENABLED=0` across all desktop targets)
- UI Engine: `github.com/nsgo-dev/nsgo v0.7.0` (`tool github.com/nsgo-dev/nsgo/cmd/nsgo`)
- Headless Components & Agent Bridge: `github.com/nsgo-dev/nsgo-ui`
- PDF Renderer: `github.com/klippa-app/go-pdfium v1.22.0` (`webassembly` wazero backend, no CGO)
- Static Product Website: zero-dependency HTML/CSS in `website/`, deployed to GitHub Pages via `.github/workflows/pages.yml`
- Always prefix Go commands with `GOWORK=off`.

## Documentation Map

Every retained Markdown document in this repository is routed from here:

- `README.md` — External user-facing overview, shortcuts, CLI usage, and minimal source-run steps (English).
- `README.zh-CN.md` — External user-facing overview and usage guide (Simplified Chinese).
- `ARCHITECTURE.md` — Internal engineering architecture, concurrency model, rendering policy, agent-ready surface, and cross-platform build/packaging commands.
- `CHANGELOG.md` — Release history.
- `llms.txt` — Machine-readable index of docs and key source files.

## Layout

- `main.go` — Desktop entry (`nsgo.Run`) and CLI helper (`-info`, `-render`, `-version`).
- `internal/pdfdoc/` — PDFium WASM engine, LRU page cache, auto-fit math, recursive folder scanner, atomic `~/.pdf-previewer/state.json` store, and real PDF fixtures in `testdata/`.
- `internal/uiapp/` — NSGo desktop UI (`agent.New`, `agent.Section`, `pkg/tabs`, `pkg/nsgoui`, `pkg/toast`, `icons/lucide`, `desktop` menus & pickers, EN/ZH localization).
- `assets/logo.svg`, `assets/Icon.png`, `assets/banner.png`, `cmd/genicon/` — Brand assets and programmatic 1024x1024 icon generator (`go generate .`).
- `website/` — Official static product website (`index.html`, `privacy.html`, `styles.css`, `assets/banner.png`, `assets/icon.png`) with bilingual EN/ZH switcher and zero external CDN dependencies.
- `nsgo.yaml` — Build targets (`macos_arm64`, `macos_x64`, `windows_x64`, `windows_arm64`, `linux_x64`, `linux_arm64`) and bundle metadata.
- `.github/workflows/` — `ci.yml` (test/check/CLI verify), `release.yml` (cross-platform NSGo release builds), `pages.yml` (GitHub Pages deployment of `website/`).

## Invariants

1. **Zero CGO**: Never introduce CGO dependencies. PDF rendering stays on `go-pdfium/webassembly`.
2. **Engine Goroutine Discipline**: Never block the NSGo engine goroutine on filesystem or WASM calls; read/write signals only on the engine goroutine (`Scope.Post` from background goroutines).
3. **Copy WASM Pixels**: Always copy `RenderedImage` into a Go `*image.RGBA` before calling `res.Cleanup()`.
4. **Agent-Ready Controls**: Use `nsgoui.*` wrappers and `nsgo-ui` headless components with explicit `Label`, `TestID`, and `agent.Section` scoping. Keep closed tab panels mounted (`Lazy: false`).
5. **Atomic Persistence**: State files and CLI PNG renders write via temp file + sync + rename.
6. **Two-Perspective Documentation**: External user-facing files (`README.md`, `README.zh-CN.md`, `website/*.html`) stay free of internal implementation jargon (`NSGo`, `nsgo-ui`, `Zero-CGO`, `WASM`, `PDFium`, `LRU`, `agent.Bridge`, `MCP`), version-migration framing, and marketing buzzwords. Engineering details live in `AGENTS.md`, `ARCHITECTURE.md`, `CHANGELOG.md`, and `llms.txt`.

## Verification Gate

Run before completing any change:

```sh
GOWORK=off go test -race ./...
GOWORK=off go tool nsgo check
GOWORK=off go tool nsgo test ./...
GOWORK=off go tool nsgo build -target macos_arm64 -skip-installers macos
```
