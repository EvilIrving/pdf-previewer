package uiapp

import (
	"context"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo-ui/pkg/toast"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
)

// Options configures the PDF Previewer UI controller.
type Options struct {
	Engine          *pdfdoc.Engine
	StateStore      *pdfdoc.StateStore
	InitialPath     string
	SkipAutoRestore bool
}

// Controller manages reactive UI signals, background PDFium operations, and atomic state persistence.
type Controller struct {
	root       *core.Scope
	ctx        context.Context
	engine     *pdfdoc.Engine
	ownsEngine bool
	store      *pdfdoc.StateStore
	toasts     *toast.Manager

	// Reactive UI signals (engine goroutine only).
	lang         *core.Signal[string]
	darkMode     *core.Signal[bool]
	sidebarOpen  *core.Signal[bool]
	activeTab    *core.Signal[string]
	filterQuery  *core.Signal[string]
	scanResult   *core.Signal[*pdfdoc.ScanResult]
	treeVersion  *core.Signal[uint64]
	selectedPath *core.Signal[string]

	docInfo     *core.Signal[*pdfdoc.DocumentInfo]
	currentPage *core.Signal[int]
	pageInput   *core.Signal[string]
	zoom        *core.Signal[float64]
	fitMode     *core.Signal[pdfdoc.FitMode]
	loading     *core.Signal[bool]
	errMsg      *core.Signal[string]

	viewportW   *core.Signal[float64]
	viewportH   *core.Signal[float64]
	renderedImg *core.Signal[*image.RGBA]
	renderedW   *core.Signal[float64]
	renderedH   *core.Signal[float64]
	renderedVer *core.Signal[uint64]

	// Guarded document and generation tracking for async open/render cancellation.
	mu        sync.Mutex
	persistWG sync.WaitGroup
	activeDoc *pdfdoc.Document
	openGen   uint64
	renderGen uint64
	memFS     map[string][]byte // in-memory bytes for sandboxed pickers without a disk path
}

func newController(cx *core.Scope, toasts *toast.Manager, opts Options) *Controller {
	eng := opts.Engine
	ownsEngine := false
	if eng == nil {
		eng = pdfdoc.NewEngine()
		ownsEngine = true
	}

	store := opts.StateStore
	if store == nil {
		if p, err := pdfdoc.DefaultStatePath(); err == nil {
			store = pdfdoc.NewStateStore(p)
		}
	}

	var saved pdfdoc.AppState
	if store != nil {
		if st, err := store.Load(); err == nil {
			saved = st
		}
	}

	initLang := LangEN
	if saved.Language == LangZH {
		initLang = LangZH
	}
	initDark := cx.Env().Dark()
	if saved.DarkMode != nil {
		initDark = *saved.DarkMode
	}

	c := &Controller{
		root:         cx,
		ctx:          cx.Context(),
		engine:       eng,
		ownsEngine:   ownsEngine,
		store:        store,
		toasts:       toasts,
		lang:         core.NewSignal(cx, initLang),
		darkMode:     core.NewSignal(cx, initDark),
		sidebarOpen:  core.NewSignal(cx, true),
		activeTab:    core.NewSignal(cx, "files"),
		filterQuery:  core.NewSignal(cx, ""),
		scanResult:   core.NewSignal[*pdfdoc.ScanResult](cx, nil),
		treeVersion:  core.NewSignal[uint64](cx, 0),
		selectedPath: core.NewSignal(cx, ""),
		docInfo:      core.NewSignal[*pdfdoc.DocumentInfo](cx, nil),
		currentPage:  core.NewSignal(cx, 1),
		pageInput:    core.NewSignal(cx, "1"),
		zoom:         core.NewSignal(cx, pdfdoc.DefaultZoom),
		fitMode:      core.NewSignal(cx, pdfdoc.FitPage),
		loading:      core.NewSignal(cx, false),
		errMsg:       core.NewSignal(cx, ""),
		viewportW:    core.NewSignal(cx, 900.0),
		viewportH:    core.NewSignal(cx, 700.0),
		renderedImg:  core.NewSignal[*image.RGBA](cx, nil),
		renderedW:    core.NewSignal(cx, 0.0),
		renderedH:    core.NewSignal(cx, 0.0),
		renderedVer:  core.NewSignal[uint64](cx, 0),
		memFS:        make(map[string][]byte),
	}

	if saved.DarkMode != nil {
		if *saved.DarkMode {
			cx.SetAppearance(core.AppearanceDark)
		} else {
			cx.SetAppearance(core.AppearanceLight)
		}
	}

	cx.OnMemoryPressure(func(core.MemoryPressure) {
		c.mu.Lock()
		doc := c.activeDoc
		c.mu.Unlock()
		if doc != nil {
			doc.ClearCache()
		}
	})

	cx.Cleanup(func() {
		c.close()
	})

	// Initial path (CLI / launch arg) takes priority over saved workspace restore.
	if opts.InitialPath != "" {
		c.OpenPath(opts.InitialPath)
	} else if !opts.SkipAutoRestore {
		if saved.LastFolder != "" {
			if st, err := os.Stat(saved.LastFolder); err == nil && st.IsDir() {
				c.openFolderWithTarget(saved.LastFolder, saved.LastFile, false)
			}
		} else if saved.LastFile != "" {
			if st, err := os.Stat(saved.LastFile); err == nil && !st.IsDir() {
				c.OpenFiles([]string{saved.LastFile})
			}
		}
	}

	return c
}

func (c *Controller) strings() Strings {
	return StringsFor(c.lang.Get())
}

func (c *Controller) stringsUntracked() Strings {
	return StringsFor(c.lang.GetUntracked())
}

func (c *Controller) close() {
	c.persistWG.Wait()
	c.saveCurrentProgressSync()
	c.mu.Lock()
	doc := c.activeDoc
	c.activeDoc = nil
	c.mu.Unlock()
	if doc != nil {
		_ = doc.Close()
	}
	if c.ownsEngine && c.engine != nil {
		_ = c.engine.Close()
	}
}

func (c *Controller) updateStateAsync(fn func(*pdfdoc.AppState)) {
	if c.store == nil {
		return
	}
	c.persistWG.Add(1)
	go func() {
		defer c.persistWG.Done()
		_ = c.store.Update(fn)
	}()
}

func (c *Controller) notify(t toast.Type, title, desc string) {
	if c.toasts == nil {
		return
	}
	c.toasts.Add(toast.Message{
		Title:       title,
		Description: desc,
		Type:        t,
	})
}

func (c *Controller) SetDarkMode(dark bool) {
	c.darkMode.Set(dark)
	if dark {
		c.root.SetAppearance(core.AppearanceDark)
	} else {
		c.root.SetAppearance(core.AppearanceLight)
	}
	if c.store != nil {
		d := dark
		c.updateStateAsync(func(s *pdfdoc.AppState) {
			s.DarkMode = &d
		})
	}
}

func (c *Controller) ToggleLanguage() {
	next := LangZH
	if c.lang.GetUntracked() == LangZH {
		next = LangEN
	}
	c.lang.Set(next)
	c.updateStateAsync(func(s *pdfdoc.AppState) {
		s.Language = next
	})
}

func (c *Controller) ToggleSidebar() {
	c.sidebarOpen.Update(func(v bool) bool { return !v })
}

func (c *Controller) ToggleFolderNode(path string) {
	sr := c.scanResult.GetUntracked()
	if sr == nil {
		return
	}
	var walk func([]*pdfdoc.TreeNode) bool
	walk = func(list []*pdfdoc.TreeNode) bool {
		for _, n := range list {
			if n.Type == pdfdoc.NodeFolder {
				if n.Path == path {
					n.Expanded = !n.Expanded
					return true
				}
				if walk(n.Children) {
					return true
				}
			}
		}
		return false
	}
	if walk(sr.Tree) {
		c.treeVersion.Update(func(v uint64) uint64 { return v + 1 })
	}
}

// PickFolder launches the native system folder picker.
func (c *Controller) PickFolder() {
	s := c.stringsUntracked()
	c.root.PickDirectories(core.PickDirectoriesOptions{
		Title: s.OpenFolder,
	}, func(dirs []core.Directory, err error) {
		if err != nil {
			c.notify(toast.TypeError, s.ToastErrorTitle, err.Error())
			return
		}
		if len(dirs) == 0 {
			return
		}
		d := dirs[0]
		if d.Path != "" {
			c.OpenFolder(d.Path)
			return
		}
		if d.FS != nil {
			c.openDirectoryFS(d)
		}
	})
}

// PickFile launches the native system PDF file picker.
func (c *Controller) PickFile() {
	s := c.stringsUntracked()
	c.root.PickFiles(core.PickFilesOptions{
		Multiple:  true,
		Types:     []string{"application/pdf", ".pdf"},
		TypesName: "PDF",
		Title:     s.OpenFile,
	}, func(files []core.File, err error) {
		if err != nil {
			c.notify(toast.TypeError, s.ToastErrorTitle, err.Error())
			return
		}
		if len(files) == 0 {
			return
		}
		var paths []string
		for _, f := range files {
			if f.Path != "" {
				paths = append(paths, f.Path)
				continue
			}
			// Handle files without a local disk path (e.g. sandboxed/virtual pickers).
			rc, oerr := f.Open()
			if oerr != nil {
				continue
			}
			data, rerr := io.ReadAll(rc)
			_ = rc.Close()
			if rerr != nil || len(data) == 0 {
				continue
			}
			key := f.Name
			if key == "" {
				key = "document.pdf"
			}
			c.mu.Lock()
			c.memFS[key] = data
			c.mu.Unlock()
			paths = append(paths, key)
		}
		if len(paths) > 0 {
			c.OpenFiles(paths)
		}
	})
}

func (c *Controller) openDirectoryFS(dir core.Directory) {
	ctx := c.ctx
	go func() {
		res, err := pdfdoc.ScanFS(dir.FS, dir.Path)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			c.root.Post(func() {
				s := c.stringsUntracked()
				c.errMsg.Set(err.Error())
				c.notify(toast.TypeError, s.ToastErrorTitle, err.Error())
			})
			return
		}
		// Cache file bytes for virtual/sandboxed directories without disk paths.
		if dir.Path == "" {
			for _, f := range res.Files {
				if fp, oerr := dir.Open(f.RelPath); oerr == nil {
					if data, rerr := io.ReadAll(fp); rerr == nil {
						c.mu.Lock()
						c.memFS[f.Path] = data
						c.mu.Unlock()
					}
					_ = fp.Close()
				}
			}
		}
		c.root.Post(func() {
			c.applyScanResult(res, "", dir.Name, true)
		})
	}()
}

// OpenPath opens either a directory (scanning PDFs recursively) or a single PDF file.
func (c *Controller) OpenPath(path string) {
	if path == "" {
		return
	}
	st, err := os.Stat(path)
	if err != nil {
		s := c.stringsUntracked()
		c.errMsg.Set(err.Error())
		c.notify(toast.TypeError, s.ToastErrorTitle, err.Error())
		return
	}
	if st.IsDir() {
		c.OpenFolder(path)
		return
	}
	c.OpenFiles([]string{path})
}

// OpenFolder recursively scans dir for PDFs and selects the first document.
func (c *Controller) OpenFolder(dir string) {
	c.openFolderWithTarget(dir, "", true)
}

func (c *Controller) openFolderWithTarget(dir, preferFile string, showToast bool) {
	c.loading.Set(true)
	c.errMsg.Set("")
	ctx := c.ctx

	go func() {
		res, err := pdfdoc.ScanFolder(dir)
		if ctx.Err() != nil {
			return
		}
		c.root.Post(func() {
			c.loading.Set(false)
			if err != nil {
				s := c.stringsUntracked()
				c.errMsg.Set(err.Error())
				c.notify(toast.TypeError, s.ToastErrorTitle, err.Error())
				return
			}
			c.applyScanResult(res, preferFile, filepath.Base(res.RootDir), showToast)
		})
	}()
}

func (c *Controller) applyScanResult(res *pdfdoc.ScanResult, preferFile, label string, showToast bool) {
	s := c.stringsUntracked()
	c.scanResult.Set(res)
	c.filterQuery.Set("")
	c.treeVersion.Update(func(v uint64) uint64 { return v + 1 })

	if len(res.Files) == 0 {
		c.errMsg.Set(s.ToastNoPDFs)
		if showToast {
			c.notify(toast.TypeWarning, s.AppTitle, s.ToastNoPDFs)
		}
		return
	}
	c.errMsg.Set("")

	if c.store != nil && res.RootDir != "" {
		rootDir := res.RootDir
		c.updateStateAsync(func(st *pdfdoc.AppState) {
			st.LastFolder = rootDir
		})
	}

	if showToast {
		var msg string
		if c.lang.GetUntracked() == LangZH {
			msg = fmt.Sprintf(s.ToastFolderFmt, label, len(res.Files))
		} else {
			msg = fmt.Sprintf(s.ToastFolderFmt, len(res.Files), label)
		}
		c.notify(toast.TypeSuccess, s.AppTitle, msg)
	}

	target := res.Files[0].Path
	if preferFile != "" {
		for _, f := range res.Files {
			if f.Path == preferFile {
				target = f.Path
				break
			}
		}
	}
	c.SelectFile(target)
}

// OpenFiles populates the sidebar with the chosen PDF files and opens the first one.
func (c *Controller) OpenFiles(paths []string) {
	res := pdfdoc.FromFiles(paths)
	if len(res.Files) == 0 {
		s := c.stringsUntracked()
		c.errMsg.Set(s.ToastNoPDFs)
		c.notify(toast.TypeWarning, s.AppTitle, s.ToastNoPDFs)
		return
	}
	c.scanResult.Set(res)
	c.filterQuery.Set("")
	c.treeVersion.Update(func(v uint64) uint64 { return v + 1 })
	c.errMsg.Set("")
	c.SelectFile(res.Files[0].Path)
}

// SelectFile opens the PDF at path, restores saved reading progress, and renders the active page.
func (c *Controller) SelectFile(path string) {
	if path == "" {
		return
	}
	// Persist outgoing document progress before switching.
	if prev := c.selectedPath.GetUntracked(); prev != "" && prev != path {
		c.saveCurrentProgress()
	}

	c.selectedPath.Set(path)
	c.loading.Set(true)
	c.errMsg.Set("")

	c.mu.Lock()
	c.openGen++
	gen := c.openGen
	memBytes := c.memFS[path]
	c.mu.Unlock()

	ctx := c.ctx
	go func() {
		var (
			doc *pdfdoc.Document
			err error
		)
		if len(memBytes) > 0 {
			doc, err = c.engine.OpenBytes(filepath.Base(path), memBytes)
		} else {
			doc, err = c.engine.Open(path)
		}
		if ctx.Err() != nil {
			if doc != nil {
				_ = doc.Close()
			}
			return
		}

		// Load saved per-file reading progress off the UI goroutine.
		var savedProg pdfdoc.ReadingProgress
		var hasSaved bool
		if err == nil && c.store != nil {
			if st, serr := c.store.Load(); serr == nil {
				savedProg, hasSaved = st.Files[path]
			}
		}

		c.root.Post(func() {
			c.mu.Lock()
			stale := gen != c.openGen
			var oldDoc *pdfdoc.Document
			if !stale && err == nil {
				oldDoc = c.activeDoc
				c.activeDoc = doc
			}
			c.mu.Unlock()

			if stale {
				if doc != nil {
					go func() { _ = doc.Close() }()
				}
				return
			}
			if oldDoc != nil {
				go func() { _ = oldDoc.Close() }()
			}

			if err != nil {
				c.loading.Set(false)
				c.docInfo.Set(nil)
				c.renderedImg.Set(nil)
				c.errMsg.Set(err.Error())
				s := c.stringsUntracked()
				c.notify(toast.TypeError, s.LoadFailed, err.Error())
				return
			}

			info := doc.Info()
			page := 1
			zoom := pdfdoc.DefaultZoom
			fit := info.DefaultFit

			if hasSaved {
				if savedProg.Page >= 1 && savedProg.Page <= info.PageCount {
					page = savedProg.Page
				}
				if savedProg.Zoom >= pdfdoc.MinZoom && savedProg.Zoom <= pdfdoc.MaxZoom {
					zoom = pdfdoc.ClampZoom(savedProg.Zoom)
				}
				if savedProg.FitMode == pdfdoc.FitPage || savedProg.FitMode == pdfdoc.FitWidth {
					fit = savedProg.FitMode
				}
			}

			c.docInfo.Set(&info)
			c.currentPage.Set(page)
			c.pageInput.Set(strconv.Itoa(page))
			c.zoom.Set(zoom)
			c.fitMode.Set(fit)
			c.loading.Set(false)
			c.errMsg.Set("")

			s := c.stringsUntracked()
			desktop.SetTitle(c.root, fmt.Sprintf("%s — %s", info.Name, s.AppTitle))

			if hasSaved && page > 1 {
				c.notify(toast.TypeInfo, info.Name, fmt.Sprintf(s.ToastRestoredFmt, page))
			}

			if c.store != nil {
				savedPath := path
				c.updateStateAsync(func(st *pdfdoc.AppState) {
					st.LastFile = savedPath
				})
			}

			c.scheduleRender()
		})
	}()
}

// GoToPage navigates to a 1-based page number and triggers on-demand rendering.
func (c *Controller) GoToPage(page int) {
	info := c.docInfo.GetUntracked()
	if info == nil || info.PageCount == 0 {
		return
	}
	if page < 1 {
		page = 1
	}
	if page > info.PageCount {
		page = info.PageCount
	}
	c.currentPage.Set(page)
	c.pageInput.Set(strconv.Itoa(page))
	c.saveCurrentProgress()
	c.scheduleRender()
}

// SubmitPageInput parses a typed page number and navigates to it.
func (c *Controller) SubmitPageInput(text string) {
	info := c.docInfo.GetUntracked()
	if info == nil || info.PageCount == 0 {
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		c.pageInput.Set(strconv.Itoa(c.currentPage.GetUntracked()))
		return
	}
	c.GoToPage(n)
}

func (c *Controller) PrevPage() {
	if p := c.currentPage.GetUntracked(); p > 1 {
		c.GoToPage(p - 1)
	}
}

func (c *Controller) NextPage() {
	info := c.docInfo.GetUntracked()
	if info == nil {
		return
	}
	if p := c.currentPage.GetUntracked(); p < info.PageCount {
		c.GoToPage(p + 1)
	}
}

func (c *Controller) currentFilesUntracked() []pdfdoc.FileEntry {
	sr := c.scanResult.GetUntracked()
	if sr == nil {
		return nil
	}
	return sr.Files
}

func (c *Controller) currentFileIndex() int {
	sel := c.selectedPath.GetUntracked()
	list := c.currentFilesUntracked()
	for i, f := range list {
		if f.Path == sel {
			return i
		}
	}
	return -1
}

func (c *Controller) PrevFile() {
	idx := c.currentFileIndex()
	if idx > 0 {
		list := c.currentFilesUntracked()
		c.SelectFile(list[idx-1].Path)
	}
}

func (c *Controller) NextFile() {
	list := c.currentFilesUntracked()
	idx := c.currentFileIndex()
	if idx >= 0 && idx < len(list)-1 {
		c.SelectFile(list[idx+1].Path)
	}
}

func (c *Controller) SetZoom(z float64) {
	clamped := pdfdoc.ClampZoom(z)
	if clamped == c.zoom.GetUntracked() {
		return
	}
	c.zoom.Set(clamped)
	c.saveCurrentProgress()
	c.scheduleRender()
}

func (c *Controller) ZoomIn() {
	c.SetZoom(c.zoom.GetUntracked() + pdfdoc.ZoomStep)
}

func (c *Controller) ZoomOut() {
	c.SetZoom(c.zoom.GetUntracked() - pdfdoc.ZoomStep)
}

func (c *Controller) ResetZoom() {
	c.SetZoom(pdfdoc.DefaultZoom)
}

func (c *Controller) ToggleFitMode() {
	next := pdfdoc.FitWidth
	if c.fitMode.GetUntracked() == pdfdoc.FitWidth {
		next = pdfdoc.FitPage
	}
	c.fitMode.Set(next)
	c.saveCurrentProgress()
	c.scheduleRender()
}

func (c *Controller) SetViewportSize(w, h float64) {
	if w < 100 || h < 100 {
		return
	}
	prevW := c.viewportW.GetUntracked()
	prevH := c.viewportH.GetUntracked()
	if math.Abs(w-prevW) < 4 && math.Abs(h-prevH) < 4 {
		return
	}
	c.viewportW.Set(w)
	c.viewportH.Set(h)
	if c.docInfo.GetUntracked() != nil {
		c.scheduleRender()
	}
}

func (c *Controller) snapshotProgress() (string, pdfdoc.ReadingProgress, bool) {
	if c.store == nil {
		return "", pdfdoc.ReadingProgress{}, false
	}
	path := c.selectedPath.GetUntracked()
	info := c.docInfo.GetUntracked()
	if path == "" || info == nil {
		return "", pdfdoc.ReadingProgress{}, false
	}
	return path, pdfdoc.ReadingProgress{
		Page:      c.currentPage.GetUntracked(),
		Zoom:      c.zoom.GetUntracked(),
		FitMode:   c.fitMode.GetUntracked(),
		UpdatedAt: time.Now().UTC(),
	}, true
}

func (c *Controller) saveCurrentProgress() {
	path, prog, ok := c.snapshotProgress()
	if !ok {
		return
	}
	c.updateStateAsync(func(st *pdfdoc.AppState) {
		st.LastFile = path
		st.Files[path] = prog
	})
}

func (c *Controller) saveCurrentProgressSync() {
	path, prog, ok := c.snapshotProgress()
	if !ok {
		return
	}
	_ = c.store.Update(func(st *pdfdoc.AppState) {
		st.LastFile = path
		st.Files[path] = prog
	})
}

func (c *Controller) scheduleRender() {
	info := c.docInfo.GetUntracked()
	if info == nil || info.PageCount == 0 {
		return
	}
	page := c.currentPage.GetUntracked()
	if page < 1 || page > info.PageCount {
		return
	}

	pageSize := info.Pages[page-1]
	vw := c.viewportW.GetUntracked()
	vh := c.viewportH.GetUntracked()
	mode := c.fitMode.GetUntracked()
	zoom := c.zoom.GetUntracked()
	dpr := float64(c.root.Env().PixelRatio())
	if dpr < 1 {
		dpr = 1
	}

	displayW, displayH, dpi := pdfdoc.ComputeRenderLayout(pageSize, vw, vh, mode, zoom, dpr)

	c.mu.Lock()
	doc := c.activeDoc
	c.renderGen++
	gen := c.renderGen
	c.mu.Unlock()

	if doc == nil {
		return
	}

	ctx := c.ctx
	pageCount := info.PageCount
	go func() {
		img, err := doc.RenderPage(page, dpi)
		if ctx.Err() != nil {
			return
		}
		c.root.Post(func() {
			c.mu.Lock()
			stale := gen != c.renderGen
			c.mu.Unlock()
			if stale {
				return
			}
			if err != nil {
				c.errMsg.Set(err.Error())
				return
			}
			c.errMsg.Set("")
			c.renderedW.Set(displayW)
			c.renderedH.Set(displayH)
			c.renderedImg.Set(img)
			c.renderedVer.Update(func(v uint64) uint64 { return v + 1 })
		})

		// Warm the LRU cache with the next page in the background for snappy page turns.
		if err == nil && page < pageCount && ctx.Err() == nil {
			c.mu.Lock()
			stillCurrent := gen == c.renderGen && c.activeDoc == doc
			c.mu.Unlock()
			if stillCurrent {
				_, _ = doc.RenderPage(page+1, dpi)
			}
		}
	}()
}
