package uiapp

import (
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/toast"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Root renders the PDF Previewer desktop application with default options.
func Root(cx *core.Scope) core.Node {
	return NewRoot(Options{})(cx)
}

// NewRoot returns an NSGo root component configured with opts.
func NewRoot(opts Options) func(*core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		bridge := agent.New(cx, agent.Options{})
		_ = bridge.RegisterMCP(cx)

		toasts := toast.NewManager(cx)
		c := newController(cx, toasts, opts)

		bindShortcuts(cx, c)
		bindDesktopMenu(cx, c)
		desktop.OnOpenFiles(cx, func(paths []string) {
			if len(paths) == 1 {
				c.OpenPath(paths[0])
			} else if len(paths) > 1 {
				c.OpenFiles(paths)
			}
		})

		return core.View{
			TestID: "app-root",
			StyleFunc: func() core.Style {
				return core.Style{
					FlexGrow:   1,
					Direction:  core.Row,
					Background: cx.Palette().Background,
				}
			},
			Children: []core.Node{
				renderSidebar(cx, c),
				core.View{
					Style: core.Style{
						FlexGrow:  1,
						MinWidth:  core.Pt(0),
						Direction: core.Column,
					},
					Children: []core.Node{
						renderToolbar(cx, c),
						renderViewport(cx, c),
					},
				},
				toast.Toaster{
					Manager: toasts,
					Label:   "Notifications",
					Toast: func(cx *core.Scope, msg func() toast.Message) core.Node {
						return toast.Toast{
							View: core.View{
								StyleFunc: func() core.Style {
									p := cx.Palette()
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          10,
										Padding:      core.Edges{Top: 10, Bottom: 10, Left: 12, Right: 10},
										CornerRadius: 8,
										Background:   p.Surface,
										BorderWidth:  1,
										BorderColor:  p.Border,
										ShadowColor:  ui.Black(0.16),
										ShadowOffset: core.Point{X: 0, Y: 4},
										ShadowRadius: 10,
									}
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Column, Gap: 2, FlexGrow: 1},
										Children: []core.Node{
											toast.Title{View: core.View{StyleFunc: func() core.Style {
												return core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: cx.Palette().Text}
											}}},
											toast.Description{View: core.View{StyleFunc: func() core.Style {
												return core.Style{FontSize: 12, Color: cx.Palette().TextMuted}
											}}},
										},
									},
									toast.Close{
										View: core.View{
											Label: "Dismiss",
											Style: core.Style{Padding: core.All(4), CornerRadius: 4},
											Children: []core.Node{
												ui.Icon(lucide.X, 14, func() core.Color { return cx.Palette().TextMuted }),
											},
										},
									},
								},
							},
						}
					},
				},
			},
		}
	}
}

func bindShortcuts(cx *core.Scope, c *Controller) {
	cx.OnKey("+", c.ZoomIn)
	cx.OnKey("=", c.ZoomIn)
	cx.OnKey("-", c.ZoomOut)
	cx.OnKey("mod+0", c.ResetZoom)
	cx.OnKey("mod+o", c.PickFolder)
	cx.OnKey("mod+shift+o", c.PickFile)
	cx.OnKey("alt+left", c.PrevFile)
	cx.OnKey("alt+right", c.NextFile)
	cx.OnKey("left", c.PrevPage)
	cx.OnKey("right", c.NextPage)
	cx.OnKey("pageup", c.PrevPage)
	cx.OnKey("pagedown", c.NextPage)
}

func bindDesktopMenu(cx *core.Scope, c *Controller) {
	s := c.stringsUntracked()
	desktop.SetApplicationMenu(cx, []desktop.MenuItem{
		{
			Label: s.AppTitle,
			Items: []desktop.MenuItem{
				{Role: core.MenuQuit},
			},
		},
		{
			Label: s.MenuFile,
			Items: []desktop.MenuItem{
				{Label: s.OpenFolder, Shortcut: "mod+o", OnSelect: c.PickFolder},
				{Label: s.OpenFile, Shortcut: "mod+shift+o", OnSelect: c.PickFile},
			},
		},
		{
			Label: s.MenuView,
			Items: []desktop.MenuItem{
				{Label: s.MenuZoomIn, Shortcut: "+", OnSelect: c.ZoomIn},
				{Label: s.MenuZoomOut, Shortcut: "-", OnSelect: c.ZoomOut},
				{Label: s.ResetZoom, Shortcut: "mod+0", OnSelect: c.ResetZoom},
				{Separator: true},
				{Label: s.MenuToggleFit, OnSelect: c.ToggleFitMode},
				{Label: s.MenuToggleSide, OnSelect: c.ToggleSidebar},
				{Label: s.MenuDarkMode, OnSelect: func() { c.SetDarkMode(!c.darkMode.GetUntracked()) }},
			},
		},
		{
			Label: s.MenuNavigate,
			Items: []desktop.MenuItem{
				{Label: s.MenuPrevPage, OnSelect: c.PrevPage},
				{Label: s.MenuNextPage, OnSelect: c.NextPage},
				{Separator: true},
				{Label: s.MenuPrevFile, Shortcut: "alt+left", OnSelect: c.PrevFile},
				{Label: s.MenuNextFile, Shortcut: "alt+right", OnSelect: c.NextFile},
			},
		},
	})
}
