package pdfdoc

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func hasNonWhitePixels(img *image.RGBA) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 0 && (c.R < 245 || c.G < 245 || c.B < 245) {
				return true
			}
		}
	}
	return false
}

func TestEngineOpenOutlineAndRender(t *testing.T) {
	eng := NewEngine()
	defer func() {
		if err := eng.Close(); err != nil {
			t.Errorf("engine close: %v", err)
		}
	}()

	doc, err := eng.Open(filepath.Join("testdata", "sample.pdf"))
	if err != nil {
		t.Fatalf("open sample.pdf: %v", err)
	}
	defer func() {
		if err := doc.Close(); err != nil {
			t.Errorf("doc close: %v", err)
		}
	}()

	info := doc.Info()
	if info.PageCount != 2 {
		t.Fatalf("page count = %d, want 2", info.PageCount)
	}
	if info.DefaultFit != FitPage {
		t.Fatalf("default fit = %q, want %q", info.DefaultFit, FitPage)
	}
	if len(info.Pages) != 2 || info.Pages[0].Width < 590 || info.Pages[0].Height < 840 {
		t.Fatalf("unexpected page sizes: %+v", info.Pages)
	}

	// Verify nested PDF bookmarks/outline.
	if len(info.Outline) != 2 {
		t.Fatalf("outline count = %d, want 2 (%+v)", len(info.Outline), info.Outline)
	}
	if info.Outline[0].Title != "Overview" || info.Outline[0].Page != 1 {
		t.Fatalf("outline[0] = %+v, want Overview -> page 1", info.Outline[0])
	}
	if len(info.Outline[0].Children) != 1 || info.Outline[0].Children[0].Title != "Section 1.1" || info.Outline[0].Children[0].Page != 1 {
		t.Fatalf("outline[0].Children = %+v, want [Section 1.1 -> page 1]", info.Outline[0].Children)
	}
	if info.Outline[1].Title != "Chapter 2" || info.Outline[1].Page != 2 {
		t.Fatalf("outline[1] = %+v, want Chapter 2 -> page 2", info.Outline[1])
	}

	// Render page 1 and page 2 and verify non-blank distinct bitmaps.
	img1, err := doc.RenderPage(1, 96)
	if err != nil {
		t.Fatalf("render page 1: %v", err)
	}
	if img1.Bounds().Dx() <= 0 || img1.Bounds().Dy() <= 0 {
		t.Fatalf("empty image bounds: %v", img1.Bounds())
	}
	if !hasNonWhitePixels(img1) {
		t.Fatal("rendered page 1 appears completely blank")
	}
	if doc.CacheLen() != 1 {
		t.Fatalf("cache len = %d, want 1", doc.CacheLen())
	}

	// Second render at same (page, dpi) should hit LRU cache.
	img1Again, err := doc.RenderPage(1, 96)
	if err != nil {
		t.Fatalf("cached render page 1: %v", err)
	}
	if img1Again != img1 {
		t.Fatal("expected cache hit returning same *image.RGBA instance")
	}

	img2, err := doc.RenderPage(2, 96)
	if err != nil {
		t.Fatalf("render page 2: %v", err)
	}
	if !hasNonWhitePixels(img2) {
		t.Fatal("rendered page 2 appears completely blank")
	}
	if bytes.Equal(img1.Pix, img2.Pix) {
		t.Fatal("page 1 and page 2 rendered identical pixel buffers")
	}

	// Out of range page must fail cleanly.
	if _, err := doc.RenderPage(3, 96); err == nil {
		t.Fatal("expected error for out-of-range page 3")
	}

	// Concurrent renders must be race-free.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		page := (i % 2) + 1
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if _, err := doc.RenderPage(p, 72); err != nil {
				t.Errorf("concurrent render page %d: %v", p, err)
			}
		}(page)
	}
	wg.Wait()

	doc.ClearCache()
	if doc.CacheLen() != 0 {
		t.Fatalf("cache len after ClearCache = %d, want 0", doc.CacheLen())
	}
}

func TestTallSinglePageAutoFit(t *testing.T) {
	eng := NewEngine()
	defer eng.Close()

	doc, err := eng.Open(filepath.Join("testdata", "tall.pdf"))
	if err != nil {
		t.Fatalf("open tall.pdf: %v", err)
	}
	defer doc.Close()

	info := doc.Info()
	if info.PageCount != 1 {
		t.Fatalf("page count = %d, want 1", info.PageCount)
	}
	if info.DefaultFit != FitWidth {
		t.Fatalf("default fit = %q, want %q for tall single-page PDF", info.DefaultFit, FitWidth)
	}

	wPage, hPage, _ := ComputeRenderLayout(info.Pages[0], 900, 700, FitPage, 1.0, 2.0)
	wWidth, hWidth, dpiWidth := ComputeRenderLayout(info.Pages[0], 900, 700, FitWidth, 1.0, 2.0)
	if wWidth <= wPage || hWidth <= hPage {
		t.Fatalf("expected FitWidth (%fx%f) to be larger than FitPage (%fx%f)", wWidth, hWidth, wPage, hPage)
	}
	if dpiWidth < uiMinDPI || dpiWidth > uiMaxDPI {
		t.Fatalf("dpi = %d outside [%d, %d]", dpiWidth, uiMinDPI, uiMaxDPI)
	}
}

func TestClampZoom(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{0.1, 0.5},
		{0.5, 0.5},
		{1.0, 1.0},
		{1.0 + 0.1 + 0.1 + 0.1, 1.3},
		{2.5, 2.0},
		{0, 1.0},
		{-1, 1.0},
	}
	for _, tc := range cases {
		if got := ClampZoom(tc.in); got != tc.want {
			t.Errorf("ClampZoom(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestScanFolderAndFilterTree(t *testing.T) {
	root := t.TempDir()
	sampleBytes, err := os.ReadFile(filepath.Join("testdata", "sample.pdf"))
	if err != nil {
		t.Fatal(err)
	}

	// Create nested structure with empty folder, hidden folder, non-PDF, and PDFs.
	mustWrite := func(rel string, data []byte) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "empty-dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWrite(".hidden/secret.pdf", sampleBytes)
	mustWrite("notes.txt", []byte("ignore"))
	mustWrite("z-root.pdf", sampleBytes)
	mustWrite("alpha/guide.PDF", sampleBytes)
	mustWrite("alpha/nested/manual.pdf", sampleBytes)

	res, err := ScanFolder(root)
	if err != nil {
		t.Fatalf("ScanFolder: %v", err)
	}
	if len(res.Files) != 3 {
		t.Fatalf("got %d files (%+v), want 3", len(res.Files), res.Files)
	}
	// Folders sort before files, depth-first order: alpha/nested/manual.pdf, alpha/guide.PDF, z-root.pdf
	wantRel := []string{"alpha/nested/manual.pdf", "alpha/guide.PDF", "z-root.pdf"}
	for i, want := range wantRel {
		if res.Files[i].RelPath != want {
			t.Errorf("Files[%d].RelPath = %q, want %q", i, res.Files[i].RelPath, want)
		}
	}

	filtered := FilterTree(res.Tree, "manual")
	flat := FlattenFiles(filtered)
	if len(flat) != 1 || flat[0].Name != "manual.pdf" {
		t.Fatalf("FilterTree(manual) = %+v, want [manual.pdf]", flat)
	}
}

func TestStateStorePersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "state.json")
	store := NewStateStore(path)

	// Initial load on missing file returns empty valid state.
	st, err := store.Load()
	if err != nil {
		t.Fatalf("initial load: %v", err)
	}
	if len(st.Files) != 0 {
		t.Fatalf("expected empty files map, got %+v", st.Files)
	}

	dark := true
	now := time.Now().UTC().Truncate(time.Second)
	err = store.Update(func(s *AppState) {
		s.LastFolder = "/docs/books"
		s.LastFile = "/docs/books/sample.pdf"
		s.DarkMode = &dark
		s.Language = "zh"
		s.Files["/docs/books/sample.pdf"] = ReadingProgress{
			Page:      2,
			Zoom:      1.3,
			FitMode:   FitWidth,
			UpdatedAt: now,
		}
	})
	if err != nil {
		t.Fatalf("update state: %v", err)
	}

	loaded, err := store.Load()
	if err != nil {
		t.Fatalf("reload state: %v", err)
	}
	if loaded.LastFolder != "/docs/books" || loaded.LastFile != "/docs/books/sample.pdf" {
		t.Fatalf("loaded paths mismatch: %+v", loaded)
	}
	if loaded.DarkMode == nil || !*loaded.DarkMode {
		t.Fatalf("expected DarkMode=true, got %+v", loaded.DarkMode)
	}
	if loaded.Language != "zh" {
		t.Fatalf("expected Language=zh, got %q", loaded.Language)
	}
	p, ok := loaded.Files["/docs/books/sample.pdf"]
	if !ok || p.Page != 2 || p.Zoom != 1.3 || p.FitMode != FitWidth {
		t.Fatalf("loaded progress mismatch: %+v (ok=%v)", p, ok)
	}
}
