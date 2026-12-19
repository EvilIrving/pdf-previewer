package uiapp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/contract"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
	"github.com/EvilIrving/pdf-previewer/internal/uiapp"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func startTestApp(t *testing.T, eng *pdfdoc.Engine, storePath string) (*nsgotest.App, *agent.Bridge) {
	t.Helper()
	var bridge *agent.Bridge
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		bridge = agent.New(cx, agent.Options{})
		return uiapp.NewRoot(uiapp.Options{
			Engine:          eng,
			StateStore:      pdfdoc.NewStateStore(storePath),
			SkipAutoRestore: true,
		})(cx)
	}, contract.Desktop, nsgotest.Size(1280, 800))
	return app, bridge
}

func viewText(v *nsgotest.View) string {
	if v == nil {
		return ""
	}
	if v.Text != "" {
		return v.Text
	}
	for _, ch := range v.Children {
		if s := viewText(ch); s != "" {
			return s
		}
	}
	return ""
}

func TestUIContractsAndAgentReadiness(t *testing.T) {
	eng := pdfdoc.NewEngine()
	defer eng.Close()

	statePath := filepath.Join(t.TempDir(), "state.json")
	app, bridge := startTestApp(t, eng, statePath)

	// WAI-ARIA Tabs pattern (Files / Outline sidebar tabs) + RTL mirroring.
	tabOpts := contract.PatternOptions{Items: []string{"id:tab-files", "id:tab-outline"}}
	contract.CheckPattern(t, app, contract.PatternTabs, tabOpts)
	contract.CheckRTL(t, app, tabOpts)
	app.Press("id:tab-files")

	// WAI-ARIA Switch pattern (Dark mode switch).
	contract.CheckPattern(t, app, contract.PatternSwitch, contract.PatternOptions{Selector: "id:dark-mode"})

	// Verify agent-readiness: required labels, component kinds/actions, and inactive tab reveal.
	contract.CheckAgentReady(t, app, bridge, contract.AgentReadyOptions{
		RequiredLabels: []string{
			"Sidebar > Open Folder",
			"Sidebar > Open PDF",
			"Sidebar > Navigation",
			"Sidebar > Filter files",
			"Toolbar > Toggle sidebar",
			"Toolbar > Zoom",
			"Toolbar > Fit mode",
			"Toolbar > Language",
			"Toolbar > Dark mode",
		},
		Components: []contract.ComponentCheck{
			{Ref: "Sidebar > Navigation", Kind: "tabs", Actions: []string{"setValue"}, Items: []string{"files", "outline"}},
			{Ref: "Sidebar > Filter files", Kind: "input", Actions: []string{"setValue", "clear", "submit"}},
			{Ref: "Toolbar > Zoom", Kind: "slider", Actions: []string{"setValue", "increment", "decrement"}},
			{Ref: "Toolbar > Dark mode", Kind: "switch", Actions: []string{"setChecked", "toggle"}},
		},
	})

	// Verify agent.Bridge can switch sidebar tab, toggle dark mode, and adjust zoom slider.
	var res agent.ActResult
	app.Post(func() {
		res = bridge.Act(context.Background(), []agent.Step{
			{Ref: "Sidebar > Navigation", Action: "setValue", Args: []any{"outline"}},
			{Ref: "Toolbar > Dark mode", Action: "setChecked", Args: []any{true}},
			{Ref: "Toolbar > Zoom", Action: "setValue", Args: []any{150}},
		})
	})
	app.Settle()
	if !res.OK {
		t.Fatalf("agent.Bridge Act failed: %+v", res)
	}
	if got := app.Find("id:zoom-label").Text; got != "150%" {
		t.Fatalf("zoom-label after agent setValue = %q, want 150%%", got)
	}
	if !app.Find("id:dark-mode").Props.Checked {
		t.Fatal("expected dark-mode switch to be checked after agent step")
	}
}

func TestPDFWorkflowAndShortcuts(t *testing.T) {
	eng := pdfdoc.NewEngine()
	defer eng.Close()

	// Prepare a temporary folder containing both sample.pdf (2 pages, bookmarks) and tall.pdf (1 tall page).
	workDir := t.TempDir()
	sampleSrc, err := os.ReadFile(filepath.Join("..", "pdfdoc", "testdata", "sample.pdf"))
	if err != nil {
		t.Fatalf("read sample.pdf: %v", err)
	}
	tallSrc, err := os.ReadFile(filepath.Join("..", "pdfdoc", "testdata", "tall.pdf"))
	if err != nil {
		t.Fatalf("read tall.pdf: %v", err)
	}
	samplePath := filepath.Join(workDir, "01-sample.pdf")
	tallPath := filepath.Join(workDir, "02-tall.pdf")
	if err := os.WriteFile(samplePath, sampleSrc, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tallPath, tallSrc, 0o644); err != nil {
		t.Fatal(err)
	}

	statePath := filepath.Join(t.TempDir(), "state.json")
	app, _ := startTestApp(t, eng, statePath)

	// Wire headless directory picker to return our temp PDF folder.
	app.PickDirectories = func(nsgotest.DirectoryPick) []core.Directory {
		return []core.Directory{{Name: filepath.Base(workDir), Path: workDir}}
	}

	// Open folder via button and wait for 01-sample.pdf to render pixels.
	app.Press("id:open-folder")
	app.WaitUntil(20*time.Second, func() bool {
		if !app.Exists("id:pdf-page-image") || app.Find("id:doc-title").Text != "01-sample.pdf" {
			return false
		}
		return app.Find("id:pdf-page-image").Image.Source.Pixels != nil
	})

	if got := app.Find("id:page-total").Text; got != "/ 2" {
		t.Fatalf("page-total = %q, want / 2", got)
	}
	if got := viewText(app.Find("id:fit-mode")); got != "Fit Page" {
		t.Fatalf("default fit mode for standard multi-page PDF = %q, want Fit Page", got)
	}

	// Switch to Outline tab and click "Chapter 2" bookmark -> jumps to page 2!
	app.Press("id:tab-outline")
	app.WaitFor("id:outline-item-2-Chapter 2", 2*time.Second)
	app.Press("id:outline-item-2-Chapter 2")
	app.Settle()
	if got := app.Find("id:page-jump").Text; got != "2" {
		t.Fatalf("page-jump after clicking Chapter 2 outline = %q, want 2", got)
	}

	// Keyboard zoom shortcuts: + increases 100% -> 110%, - returns 110% -> 100%.
	app.Key("+")
	app.Settle()
	if got := app.Find("id:zoom-label").Text; got != "110%" {
		t.Fatalf("zoom after '+' = %q, want 110%%", got)
	}
	app.Key("-")
	app.Settle()
	if got := app.Find("id:zoom-label").Text; got != "100%" {
		t.Fatalf("zoom after '-' = %q, want 100%%", got)
	}

	// Alt+Right switches to 02-tall.pdf which auto-detects Fit Width!
	app.Key("alt+right")
	app.WaitUntil(10*time.Second, func() bool {
		return app.Find("id:doc-title").Text == "02-tall.pdf"
	})
	if got := viewText(app.Find("id:fit-mode")); got != "Fit Width" {
		t.Fatalf("default fit mode for tall single-page PDF = %q, want Fit Width", got)
	}

	// Alt+Left returns to 01-sample.pdf and restores saved page 2!
	app.Key("alt+left")
	app.WaitUntil(10*time.Second, func() bool {
		return app.Find("id:doc-title").Text == "01-sample.pdf" && app.Find("id:page-jump").Text == "2"
	})

	// Toggle language EN -> ZH and verify localized UI text.
	app.Press("id:lang-toggle")
	app.Settle()
	if got := viewText(app.Find("id:open-folder")); got != "打开文件夹" {
		t.Fatalf("open-folder label in ZH = %q, want 打开文件夹", got)
	}
}
