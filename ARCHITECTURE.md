# Architecture

PDF Previewer is a native cross-platform desktop application built in pure Go on the NSGo v0.7.0 ecosystem (`nsgo` + `nsgo-ui`) and `go-pdfium/webassembly` (wazero, zero CGO).

## Layers

```text
main.go                     CLI entry (-info, -render, -version) + nsgo.Run desktop bootstrap
├── internal/uiapp/         Reactive NSGo + nsgo-ui desktop interface
│   ├── app.go              Root shell, agent.Bridge + MCP registration, shortcuts, desktop menus, Toaster
│   ├── controller.go       Signal graph, async open/render generation guards, state persistence
│   ├── sidebar.go          Collapsible sidebar, pkg/tabs (Files / Outline), file filter, recursive trees
│   ├── toolbar.go          Navigation, page jump, zoom slider/controls, fit mode, language, dark mode
│   ├── viewport.go         Scrollable high-DPI canvas (core.ImageSource{Pixels, Frozen, Version, Size})
│   └── i18n.go             Bilingual EN / ZH string catalog
├── internal/pdfdoc/        Pure-Go PDF engine & workspace services (zero CGO)
│   ├── engine.go           Lazy wazero PDFium WASM pool, Document lifecycle, outline extraction, RenderPage
│   ├── cache.go            Bounded LRU bitmap cache (entries + byte budget)
│   ├── fit.go              Auto-fit heuristic (FitPage vs FitWidth), zoom clamping, DPI computation
│   ├── tree.go             Recursive folder scanner (os & fs.FS) and case-insensitive tree filter
│   └── state.go            Atomic JSON state store (~/.pdf-previewer/state.json)
├── cmd/genicon/            Programmatic 1024x1024 app icon generator from assets/logo.svg
├── website/                Zero-dependency static product site (index.html, privacy.html, styles.css, assets/)
└── .github/workflows/      ci.yml, release.yml, and pages.yml (GitHub Pages deployment)
```

## Concurrency & Threading Model

- **NSGo Engine Goroutine**: Owns all `core.Signal` reads/writes, layout, focus, and `agent.Bridge` actions. Never performs blocking disk or WASM I/O.
- **Background Workers**: Folder scans, PDF document opens, PDFium page rasterizations, and atomic state writes run off the engine goroutine and deliver results back via `Scope.Post`.
- **Stale-Work Cancellation**: Monotonic `openGen` and `renderGen` counters discard out-of-order completions when users switch files, turn pages, or scrub zoom rapidly.
- **WASM Memory Safety**: `Document.RenderPage` copies PDFium's WASM pixel buffer into a standalone Go `*image.RGBA` before calling `Cleanup()`, so cached bitmaps remain valid and immutable (`core.ImageSource{Frozen: true}`).
- **Memory Pressure**: `Scope.OnMemoryPressure` clears the active document's LRU page cache immediately when the OS signals low memory.

## Auto-Fit & Rendering Policy

- Single-page documents with width/height ratio `< 0.5` default to `FitWidth`; standard multi-page documents default to `FitPage`.
- Zoom multiplier is clamped to `[0.5, 2.0]` (50%–200%) in 10% steps.
- Target DPI scales with logical page size and display `PixelRatio`, snapped to 12 DPI increments within `[72, 288]` to balance Retina sharpness and cache reuse.
- Turning to page `N` quietly warms page `N+1` in the document's LRU cache.

## Agent-Ready Surface

`agent.New` and `bridge.RegisterMCP` expose every interactive control under named `agent.Section` scopes (`Sidebar`, `Toolbar`, `Viewport`) with verified WAI-ARIA patterns (`PatternTabs`, `PatternSwitch`) and `contract.CheckAgentReady` coverage.

## Development, Testing & Packaging

Requires Go `1.27.5+` with `GOWORK=off`:

```sh
# Hot-reload native desktop development
GOWORK=off go tool nsgo dev

# Unit, CLI, and headless NSGo / nsgo-ui contract verification
GOWORK=off go test -race ./...
GOWORK=off go tool nsgo check
GOWORK=off go tool nsgo test ./...

# Build a single desktop bundle (example: macOS arm64)
GOWORK=off go tool nsgo build -target macos_arm64 -skip-installers macos

# Build cross-platform release artifacts defined in nsgo.yaml
GOWORK=off go tool nsgo build -release
```
