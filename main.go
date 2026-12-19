//go:generate go run ./cmd/genicon

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
	"github.com/EvilIrving/pdf-previewer/internal/uiapp"
)

const appVersion = "2.0.0"

func main() {
	handled, exitCode := runCLI(os.Args[1:], os.Stdout, os.Stderr)
	if handled {
		os.Exit(exitCode)
	}

	var initialPath string
	if len(os.Args) > 1 && os.Args[1] != "" && os.Args[1][0] != '-' {
		initialPath = os.Args[1]
	}

	nsgo.Run(
		uiapp.NewRoot(uiapp.Options{InitialPath: initialPath}),
		nsgo.WindowSize(1200, 800),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 800, MinHeight: 540}),
	)
}

func runCLI(args []string, stdout, stderr io.Writer) (handled bool, exitCode int) {
	if !hasCLIFlag(args) {
		return false, 0
	}

	fs := flag.NewFlagSet("pdf-previewer", flag.ContinueOnError)
	fs.SetOutput(stderr)

	infoPath := fs.String("info", "", "inspect a PDF file and print metadata and outline")
	renderPath := fs.String("render", "", "render a PDF page to a PNG image")
	pageNum := fs.Int("page", 1, "1-based page number for -render")
	dpi := fs.Int("dpi", 144, "render resolution in DPI for -render")
	outPath := fs.String("out", "", "output PNG file path for -render")
	jsonOut := fs.Bool("json", false, "output JSON for -info")
	showVersion := fs.Bool("version", false, "print PDF Previewer version")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return true, 0
		}
		return true, 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "PDF Previewer %s\n", appVersion)
		return true, 0
	}

	if *infoPath == "" && *renderPath == "" {
		return false, 0
	}

	eng := pdfdoc.NewEngine()
	defer eng.Close()

	if *infoPath != "" {
		if err := runInfo(eng, *infoPath, *jsonOut, stdout); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return true, 1
		}
		return true, 0
	}

	if err := runRender(eng, *renderPath, *pageNum, *dpi, *outPath, stdout); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return true, 1
	}
	return true, 0
}

func hasCLIFlag(args []string) bool {
	for _, a := range args {
		switch a {
		case "-info", "--info", "-render", "--render", "-version", "--version", "-h", "-help", "--help":
			return true
		}
		if len(a) > 6 && (a[:6] == "-info=" || a[:7] == "--info=") {
			return true
		}
		if len(a) > 8 && (a[:8] == "-render=" || a[:9] == "--render=") {
			return true
		}
	}
	return false
}

func runInfo(eng *pdfdoc.Engine, path string, asJSON bool, w io.Writer) error {
	doc, err := eng.Open(path)
	if err != nil {
		return err
	}
	defer doc.Close()

	info := doc.Info()
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}

	fmt.Fprintf(w, "File:        %s\n", info.Name)
	fmt.Fprintf(w, "Pages:       %d\n", info.PageCount)
	fmt.Fprintf(w, "Default Fit: %s\n", info.DefaultFit)
	if len(info.Pages) > 0 {
		fmt.Fprintf(w, "Page 1 Size: %.1f x %.1f pt\n", info.Pages[0].Width, info.Pages[0].Height)
	}
	if len(info.Outline) > 0 {
		fmt.Fprintf(w, "Outline:\n")
		printOutline(w, info.Outline, "  ")
	} else {
		fmt.Fprintf(w, "Outline:     (none)\n")
	}
	return nil
}

func printOutline(w io.Writer, items []pdfdoc.OutlineItem, prefix string) {
	for _, it := range items {
		if it.Page > 0 {
			fmt.Fprintf(w, "%s- %s (p.%d)\n", prefix, it.Title, it.Page)
		} else {
			fmt.Fprintf(w, "%s- %s\n", prefix, it.Title)
		}
		if len(it.Children) > 0 {
			printOutline(w, it.Children, prefix+"  ")
		}
	}
}

func runRender(eng *pdfdoc.Engine, pdfPath string, page, dpi int, outPath string, w io.Writer) error {
	if outPath == "" {
		return errors.New("-out is required with -render")
	}
	doc, err := eng.Open(pdfPath)
	if err != nil {
		return err
	}
	defer doc.Close()

	img, err := doc.RenderPage(page, dpi)
	if err != nil {
		return err
	}

	dir := filepath.Dir(outPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory: %w", err)
		}
	}

	tmp, err := os.CreateTemp(dir, ".render-*.png.tmp")
	if err != nil {
		return fmt.Errorf("create temp png: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := png.Encode(tmp, img); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("encode png: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close png: %w", err)
	}
	if err := os.Rename(tmpName, outPath); err != nil {
		return fmt.Errorf("write png %q: %w", outPath, err)
	}
	cleanup = false

	b := img.Bounds()
	fmt.Fprintf(w, "Rendered %s page %d at %d DPI -> %s (%dx%d)\n", filepath.Base(pdfPath), page, dpi, outPath, b.Dx(), b.Dy())
	return nil
}
