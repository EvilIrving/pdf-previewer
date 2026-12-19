package pdfdoc

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/references"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
	"github.com/klippa-app/go-pdfium/webassembly"
)

const (
	maxPDFFileBytes   = 256 * 1024 * 1024 // 256 MiB guard against accidental huge inputs
	instanceTimeout   = 30 * time.Second
	defaultCachePages = 24
	defaultCacheBytes = 128 * 1024 * 1024
)

// OutlineItem represents a bookmark entry in a PDF document's table of contents.
// Page is 1-based; 0 means the bookmark has no resolved page destination.
type OutlineItem struct {
	Title    string        `json:"title"`
	Page     int           `json:"page"`
	Children []OutlineItem `json:"children,omitempty"`
}

// DocumentInfo is an immutable snapshot of a loaded PDF document's metadata.
type DocumentInfo struct {
	Path       string        `json:"path,omitempty"`
	Name       string        `json:"name"`
	PageCount  int           `json:"pageCount"`
	Pages      []PageSize    `json:"pages"`
	Outline    []OutlineItem `json:"outline,omitempty"`
	DefaultFit FitMode       `json:"defaultFit"`
}

// Engine manages a lazily initialized pure-Go wazero PDFium WebAssembly pool.
type Engine struct {
	mu     sync.Mutex
	pool   pdfium.Pool
	closed bool
}

// NewEngine creates a lazy PDF engine. The underlying WASM runtime is compiled on first Open call.
func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) ensurePool() (pdfium.Pool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, errors.New("pdfdoc: engine is closed")
	}
	if e.pool != nil {
		return e.pool, nil
	}
	pool, err := webassembly.Init(webassembly.Config{
		Context:      context.Background(),
		MinIdle:      0,
		MaxIdle:      2,
		MaxTotal:     4,
		ReuseWorkers: true,
	})
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: initialize wasm pdfium pool: %w", err)
	}
	e.pool = pool
	return e.pool, nil
}

// Close releases the underlying PDFium WASM pool and workers.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	if e.pool == nil {
		return nil
	}
	err := e.pool.Close()
	e.pool = nil
	return err
}

// Open loads a PDF document from disk.
func (e *Engine) Open(path string) (*Document, error) {
	clean := filepath.Clean(path)
	st, err := os.Stat(clean)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: stat %q: %w", clean, err)
	}
	if st.IsDir() {
		return nil, fmt.Errorf("pdfdoc: %q is a directory", clean)
	}
	if st.Size() > maxPDFFileBytes {
		return nil, fmt.Errorf("pdfdoc: file %q exceeds %d MiB limit", filepath.Base(clean), maxPDFFileBytes/(1024*1024))
	}
	data, err := os.ReadFile(clean)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: read %q: %w", clean, err)
	}
	doc, err := e.openBytes(clean, filepath.Base(clean), data)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

// OpenBytes loads a PDF document from an in-memory byte slice.
func (e *Engine) OpenBytes(name string, data []byte) (*Document, error) {
	if len(data) == 0 {
		return nil, errors.New("pdfdoc: empty pdf data")
	}
	if len(data) > maxPDFFileBytes {
		return nil, fmt.Errorf("pdfdoc: document exceeds %d MiB limit", maxPDFFileBytes/(1024*1024))
	}
	if name == "" {
		name = "document.pdf"
	}
	return e.openBytes("", name, data)
}

func (e *Engine) openBytes(path, name string, data []byte) (*Document, error) {
	pool, err := e.ensurePool()
	if err != nil {
		return nil, err
	}
	instance, err := pool.GetInstance(instanceTimeout)
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: acquire pdfium worker: %w", err)
	}

	buf := make([]byte, len(data))
	copy(buf, data)
	openRes, err := instance.OpenDocument(&requests.OpenDocument{File: &buf})
	if err != nil {
		_ = instance.Close()
		return nil, fmt.Errorf("pdfdoc: open %q: %w", name, err)
	}

	countRes, err := instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: openRes.Document})
	if err != nil {
		_, _ = instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: openRes.Document})
		_ = instance.Close()
		return nil, fmt.Errorf("pdfdoc: get page count for %q: %w", name, err)
	}

	pages := make([]PageSize, countRes.PageCount)
	for i := 0; i < countRes.PageCount; i++ {
		sz, err := instance.GetPageSize(&requests.GetPageSize{
			Page: requests.Page{
				ByIndex: &requests.PageByIndex{
					Document: openRes.Document,
					Index:    i,
				},
			},
		})
		if err != nil {
			pages[i] = PageSize{Width: 595, Height: 842}
			continue
		}
		pages[i] = PageSize{Width: sz.Width, Height: sz.Height}
	}

	var outline []OutlineItem
	if bmRes, err := instance.GetBookmarks(&requests.GetBookmarks{Document: openRes.Document}); err == nil && bmRes != nil {
		outline = convertBookmarks(bmRes.Bookmarks, countRes.PageCount)
	}

	var first PageSize
	if len(pages) > 0 {
		first = pages[0]
	}

	return &Document{
		instance: instance,
		ref:      openRes.Document,
		info: DocumentInfo{
			Path:       path,
			Name:       name,
			PageCount:  countRes.PageCount,
			Pages:      pages,
			Outline:    outline,
			DefaultFit: DetectFitMode(countRes.PageCount, first),
		},
		cache: newPageCache(defaultCachePages, defaultCacheBytes),
	}, nil
}

func convertBookmarks(in []responses.GetBookmarksBookmark, pageCount int) []OutlineItem {
	if len(in) == 0 {
		return nil
	}
	out := make([]OutlineItem, 0, len(in))
	for _, b := range in {
		page := 0
		if b.DestInfo != nil && b.DestInfo.PageIndex >= 0 && b.DestInfo.PageIndex < pageCount {
			page = b.DestInfo.PageIndex + 1
		} else if b.ActionInfo != nil && b.ActionInfo.DestInfo != nil && b.ActionInfo.DestInfo.PageIndex >= 0 && b.ActionInfo.DestInfo.PageIndex < pageCount {
			page = b.ActionInfo.DestInfo.PageIndex + 1
		}
		item := OutlineItem{
			Title:    b.Title,
			Page:     page,
			Children: convertBookmarks(b.Children, pageCount),
		}
		out = append(out, item)
	}
	return out
}

// Document represents an open PDF backed by a dedicated PDFium worker instance and an in-memory LRU page cache.
type Document struct {
	mu       sync.Mutex
	instance pdfium.Pdfium
	ref      references.FPDF_DOCUMENT
	info     DocumentInfo
	cache    *pageCache
	closed   bool
}

// Info returns a copy of the document's metadata, page dimensions, and outline.
func (d *Document) Info() DocumentInfo {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := d.info
	cp.Pages = append([]PageSize(nil), d.info.Pages...)
	cp.Outline = cloneOutline(d.info.Outline)
	return cp
}

// PageCount returns the number of pages in the document.
func (d *Document) PageCount() int {
	return d.info.PageCount
}

// PageSize returns the dimensions in points of a 1-based page number.
func (d *Document) PageSize(page int) (PageSize, error) {
	if page < 1 || page > d.info.PageCount {
		return PageSize{}, fmt.Errorf("pdfdoc: page %d out of range [1, %d]", page, d.info.PageCount)
	}
	return d.info.Pages[page-1], nil
}

// Outline returns a copy of the document's bookmark hierarchy.
func (d *Document) Outline() []OutlineItem {
	return cloneOutline(d.info.Outline)
}

// CacheLen returns the number of rasterized pages currently cached in memory.
func (d *Document) CacheLen() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cache.Len()
}

// ClearCache evicts all cached page bitmaps to free memory.
func (d *Document) ClearCache() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cache.Clear()
}

// RenderPage renders a 1-based page at the requested DPI into a standalone *image.RGBA.
// Results are cached in an in-memory LRU cache keyed by (page, dpi).
func (d *Document) RenderPage(page int, dpi int) (*image.RGBA, error) {
	if page < 1 || page > d.info.PageCount {
		return nil, fmt.Errorf("pdfdoc: page %d out of range [1, %d]", page, d.info.PageCount)
	}
	if dpi < minRenderDPI {
		dpi = minRenderDPI
	}
	if dpi > maxRenderDPI {
		dpi = maxRenderDPI
	}

	key := cacheKey{page: page, dpi: dpi}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil, errors.New("pdfdoc: document is closed")
	}
	if cached, ok := d.cache.Get(key); ok {
		return cached, nil
	}

	res, err := d.instance.RenderPageInDPI(&requests.RenderPageInDPI{
		DPI: dpi,
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{
				Document: d.ref,
				Index:    page - 1,
			},
		},
		Document:   &d.ref,
		RenderForm: true,
	})
	if err != nil {
		return nil, fmt.Errorf("pdfdoc: render page %d at %d dpi: %w", page, dpi, err)
	}
	defer res.Cleanup()

	src := res.Result.RenderedImage
	if src == nil {
		return nil, fmt.Errorf("pdfdoc: render page %d returned empty image", page)
	}
	rgba := cloneRGBA(src)
	d.cache.Put(key, rgba)
	return rgba, nil
}

// Close closes the PDFium document handle and returns the worker to the pool.
func (d *Document) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	d.cache.Clear()
	var errs []error
	if d.instance != nil {
		if _, err := d.instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{Document: d.ref}); err != nil {
			errs = append(errs, err)
		}
		if err := d.instance.Close(); err != nil {
			errs = append(errs, err)
		}
		d.instance = nil
	}
	return errors.Join(errs...)
}

func cloneRGBA(src image.Image) *image.RGBA {
	bounds := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	if rgba, ok := src.(*image.RGBA); ok && rgba.Stride == dst.Stride && bounds.Min == (image.Point{}) {
		copy(dst.Pix, rgba.Pix)
		return dst
	}
	draw.Draw(dst, dst.Bounds(), src, bounds.Min, draw.Src)
	return dst
}

func cloneOutline(in []OutlineItem) []OutlineItem {
	if len(in) == 0 {
		return nil
	}
	out := make([]OutlineItem, len(in))
	for i, item := range in {
		out[i] = OutlineItem{
			Title:    item.Title,
			Page:     item.Page,
			Children: cloneOutline(item.Children),
		}
	}
	return out
}
