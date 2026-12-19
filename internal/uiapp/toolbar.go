package uiapp

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
)

func renderToolbar(cx *core.Scope, c *Controller) core.Node {
	hasDoc := func() bool { return c.docInfo.Get() != nil }
	canPrevPage := func() bool {
		return hasDoc() && c.currentPage.Get() > 1
	}
	canNextPage := func() bool {
		info := c.docInfo.Get()
		return info != nil && c.currentPage.Get() < info.PageCount
	}
	canPrevFile := func() bool {
		sel := c.selectedPath.Get()
		sr := c.scanResult.Get()
		if sr == nil {
			return false
		}
		for i, f := range sr.Files {
			if f.Path == sel {
				return i > 0
			}
		}
		return false
	}
	canNextFile := func() bool {
		sel := c.selectedPath.Get()
		sr := c.scanResult.Get()
		if sr == nil {
			return false
		}
		for i, f := range sr.Files {
			if f.Path == sel {
				return i >= 0 && i < len(sr.Files)-1
			}
		}
		return false
	}

	return agent.Section{
		Label: "Toolbar",
		Children: []core.Node{
			core.View{
				TestID: "toolbar",
				StyleFunc: func() core.Style {
					p := cx.Palette()
					return core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding:        core.Edges{Top: 8, Bottom: 8, Left: 12, Right: 12},
						Gap:            10,
						Background:     p.Surface,
						Borders:        core.Edges{Bottom: 1},
						BorderColor:    p.Border,
					}
				},
				Children: []core.Node{
					// Left: sidebar toggle + current file name
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        8,
							FlexShrink: core.Shrink(1),
							MinWidth:   core.Pt(120),
						},
						Children: []core.Node{
							nsgoui.Button{
								TestID:  "toggle-sidebar",
								Label:   "Toggle sidebar",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								Icon: func() *core.SVG {
									if c.sidebarOpen.Get() {
										return lucide.PanelLeftClose()
									}
									return lucide.PanelLeftOpen()
								},
								OnPress: c.ToggleSidebar,
							},
							core.Text{
								TestID:   "doc-title",
								MaxLines: 1,
								ContentFunc: func() string {
									if info := c.docInfo.Get(); info != nil {
										return info.Name
									}
									return c.strings().AppTitle
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize:   13,
										FontWeight: core.FontWeightMedium,
										Color:      cx.Palette().Text,
									}
								},
							},
						},
					},

					// Center: file switch + page jump + zoom slider & fit controls
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        6,
						},
						Children: []core.Node{
							nsgoui.Button{
								TestID:   "prev-file",
								Label:    "Previous file",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ArrowLeft,
								Disabled: func() bool { return !canPrevFile() },
								OnPress:  c.PrevFile,
							},
							nsgoui.Button{
								TestID:   "next-file",
								Label:    "Next file",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ArrowRight,
								Disabled: func() bool { return !canNextFile() },
								OnPress:  c.NextFile,
							},

							toolbarDivider(cx),

							nsgoui.Button{
								TestID:   "prev-page",
								Label:    "Previous page",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ChevronLeft,
								Disabled: func() bool { return !canPrevPage() },
								OnPress:  c.PrevPage,
							},
							nsgoui.Input{
								TestID:   "page-jump",
								Label:    "Page number",
								Value:    c.pageInput.Get,
								Disabled: func() bool { return !hasDoc() },
								Style:    core.Style{Width: core.Pt(48)},
								OnChange: c.pageInput.Set,
								OnSubmit: c.SubmitPageInput,
							},
							core.Text{
								TestID: "page-total",
								ContentFunc: func() string {
									if info := c.docInfo.Get(); info != nil {
										return fmt.Sprintf(c.strings().PageOfFmt, info.PageCount)
									}
									return "/ 0"
								},
								StyleFunc: func() core.Style {
									return core.Style{
										FontSize: 12,
										Color:    cx.Palette().TextMuted,
									}
								},
							},
							nsgoui.Button{
								TestID:   "next-page",
								Label:    "Next page",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ChevronRight,
								Disabled: func() bool { return !canNextPage() },
								OnPress:  c.NextPage,
							},

							toolbarDivider(cx),

							nsgoui.Button{
								TestID:   "zoom-out",
								Label:    "Zoom out",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ZoomOut,
								Disabled: func() bool { return c.zoom.Get() <= pdfdoc.MinZoom },
								OnPress:  c.ZoomOut,
							},
							nsgoui.Slider{
								TestID: "zoom-slider",
								Label:  "Zoom",
								Min:    50,
								Max:    200,
								Step:   10,
								Value: func() float64 {
									return math.Round(c.zoom.Get() * 100)
								},
								OnChange: func(v float64) {
									c.SetZoom(v / 100.0)
								},
								ValueText: func(v float64) string {
									return fmt.Sprintf("%d%%", int(math.Round(v)))
								},
								Style: core.Style{Width: core.Pt(96)},
							},
							core.Text{
								TestID: "zoom-label",
								ContentFunc: func() string {
									return fmt.Sprintf("%d%%", int(math.Round(c.zoom.Get()*100)))
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Width:    core.Pt(40),
										FontSize: 12,
										Color:    cx.Palette().TextMuted,
									}
								},
							},
							nsgoui.Button{
								TestID:   "zoom-in",
								Label:    "Zoom in",
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								Icon:     lucide.ZoomIn,
								Disabled: func() bool { return c.zoom.Get() >= pdfdoc.MaxZoom },
								OnPress:  c.ZoomIn,
							},
							nsgoui.Button{
								TestID: "fit-mode",
								Label:  "Fit mode",
								TextFunc: func() string {
									if c.fitMode.Get() == pdfdoc.FitWidth {
										return c.strings().FitWidth
									}
									return c.strings().FitPage
								},
								Icon:    lucide.Maximize2,
								Variant: ui.ButtonOutline,
								Size:    ui.SizeSmall,
								OnPress: c.ToggleFitMode,
							},
							nsgoui.Button{
								TestID:  "reset-zoom",
								Label:   "Reset zoom",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								Icon:    lucide.RotateCcw,
								OnPress: c.ResetZoom,
							},
						},
					},

					// Right: language toggle + dark mode switch
					core.View{
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        8,
						},
						Children: []core.Node{
							nsgoui.Button{
								TestID:   "lang-toggle",
								Label:    "Language",
								TextFunc: func() string { return c.strings().LanguageBtn },
								Icon:     lucide.Languages,
								Variant:  ui.ButtonGhost,
								Size:     ui.SizeSmall,
								OnPress:  c.ToggleLanguage,
							},
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        6,
								},
								Children: []core.Node{
									ui.Icon(lucide.Moon, 14, func() core.Color { return cx.Palette().TextMuted }),
									nsgoui.Switch{
										TestID:   "dark-mode",
										Label:    "Dark mode",
										Size:     ui.SizeSmall,
										Checked:  c.darkMode.Get,
										OnChange: c.SetDarkMode,
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func toolbarDivider(cx *core.Scope) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			return core.Style{
				Width:      core.Pt(1),
				Height:     core.Pt(18),
				Background: cx.Palette().Border,
			}
		},
	}
}
