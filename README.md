<p align="center">
  <img src="assets/banner.png" alt="PDF Previewer" width="100%">
</p>

# PDF Previewer

[简体中文](README.zh-CN.md) · [Website](https://evilirving.github.io/pdf-previewer/) · [Download](https://github.com/EvilIrving/pdf-previewer/releases/latest) · [Architecture](ARCHITECTURE.md)

A calm, lightweight, offline desktop PDF reader for macOS, Windows, and Linux. Open an entire folder of PDFs as a collapsible file tree, browse real chapter outlines, fit pages cleanly to your screen, and pick up right where you left off. Everything stays on your computer with no server, no account, and no uploads.

## Download

Get the latest desktop builds for macOS (Apple Silicon and Intel), Windows (x64 and ARM64), and Linux (x64 and ARM64) on [GitHub Releases](https://github.com/EvilIrving/pdf-previewer/releases/latest).

## Features

- **Folder Tree & Instant Filter**: Open a directory to browse all PDFs in a collapsible sidebar tree and narrow the list by filename as you type.
- **PDF Chapter Outlines**: Read embedded tables of contents in a dedicated sidebar tab and jump directly to any chapter or section.
- **Crisp On-Demand Pages**: Renders each page sharply at your display resolution as you read, while preparing the next page ahead so large books open quickly without stalling.
- **Auto-Fit & 50%–200% Zoom**: Fits standard multi-page documents to the page and tall single-page PDFs to width, with step controls and a slider from 50% to 200%.
- **Automatic Reading Progress**: Remembers your last folder, active document, page number, zoom level, interface language, and dark mode setting locally.
- **Clean Desktop Controls**: Dark mode, English and Simplified Chinese interface, native menus, and keyboard navigation throughout.
- **Terminal Utilities**: Inspect metadata and outlines (`-info`) or export a page as a PNG image (`-render`) from the command line.

## Keyboard Shortcuts

| Shortcut | Action |
| --- | --- |
| `Cmd+O` / `Ctrl+O` | Open folder |
| `Cmd+Shift+O` / `Ctrl+Shift+O` | Open PDF file(s) |
| `+` / `=` | Zoom in (+10%) |
| `-` | Zoom out (-10%) |
| `Cmd+0` / `Ctrl+0` | Reset zoom to 100% |
| `Alt+←` / `Alt+→` | Previous / next PDF file |
| `←` / `→` or `PageUp` / `PageDown` | Previous / next page |

## Command-Line Usage

```sh
# Open a folder or PDF directly in the desktop window
GOWORK=off go run . /path/to/books

# Print page count, dimensions, and chapter outline
GOWORK=off go run . -info /path/to/book.pdf
GOWORK=off go run . -info /path/to/book.pdf -json

# Export a specific page to PNG
GOWORK=off go run . -render /path/to/book.pdf -page 1 -dpi 144 -out page1.png
```

## Build from Source

Requires Go 1.27.5 or later.

```sh
GOWORK=off go run .
GOWORK=off go test ./...
```

For cross-platform packaging, verification commands, and system internals, see [ARCHITECTURE.md](ARCHITECTURE.md) and [AGENTS.md](AGENTS.md).

## License

MIT — see [LICENSE](LICENSE).
