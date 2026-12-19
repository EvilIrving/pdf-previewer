package uiapp

import (
	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func renderViewport(cx *core.Scope, c *Controller) core.Node {
	return agent.Section{
		Label: "Viewport",
		Children: []core.Node{
			core.Scroll{
				TestID:        "pdf-viewport",
				CenterContent: true,
				OnLayout: func(b core.Bounds) {
					c.SetViewportSize(float64(b.Size.Width), float64(b.Size.Height))
				},
				StyleFunc: func() core.Style {
					return core.Style{
						FlexGrow:   1,
						MinHeight:  core.Pt(0),
						Background: cx.Palette().Background,
						Padding:    core.All(16),
					}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						if c.loading.Get() {
							return renderViewportLoading(cx, c)
						}
						if msg := c.errMsg.Get(); msg != "" {
							return renderViewportError(cx, c, msg)
						}
						if c.docInfo.Get() == nil {
							return renderViewportEmpty(cx, c)
						}
						return renderPDFPage(cx, c)
					}),
				},
			},
		},
	}
}

func renderViewportEmpty(cx *core.Scope, c *Controller) core.Node {
	return core.View{
		TestID: "viewport-empty",
		Style: core.Style{
			FlexGrow:       1,
			MinHeight:      core.Pt(420),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            12,
			Padding:        core.All(24),
		},
		Children: []core.Node{
			ui.Icon(lucide.FileText, 56, func() core.Color { return cx.Palette().TextMuted }),
			core.Text{
				ContentFunc: func() string { return c.strings().WelcomeTitle },
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:   20,
						FontWeight: core.FontWeightSemibold,
						Color:      cx.Palette().Text,
					}
				},
			},
			core.Text{
				ContentFunc: func() string { return c.strings().WelcomeHint },
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize: 14,
						Color:    cx.Palette().TextMuted,
					}
				},
			},
			core.View{
				Style: core.Style{
					Direction: core.Row,
					Gap:       10,
					Padding:   core.Edges{Top: 8},
				},
				Children: []core.Node{
					nsgoui.Button{
						TestID:   "empty-open-folder",
						Label:    "Open Folder",
						TextFunc: func() string { return c.strings().OpenFolder },
						Icon:     lucide.FolderOpen,
						Variant:  ui.ButtonPrimary,
						OnPress:  c.PickFolder,
					},
					nsgoui.Button{
						TestID:   "empty-open-file",
						Label:    "Open PDF",
						TextFunc: func() string { return c.strings().OpenFile },
						Icon:     lucide.FileText,
						Variant:  ui.ButtonSecondary,
						OnPress:  c.PickFile,
					},
				},
			},
			core.Text{
				ContentFunc: func() string { return c.strings().ShortcutHint },
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize: 12,
						Color:    cx.Palette().TextMuted,
						Padding:  core.Edges{Top: 10},
					}
				},
			},
		},
	}
}

func renderViewportLoading(cx *core.Scope, c *Controller) core.Node {
	return core.View{
		TestID: "viewport-loading",
		Style: core.Style{
			FlexGrow:       1,
			MinHeight:      core.Pt(320),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            10,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return c.strings().Loading },
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize: 14,
						Color:    cx.Palette().TextMuted,
					}
				},
			},
		},
	}
}

func renderViewportError(cx *core.Scope, c *Controller, msg string) core.Node {
	return core.View{
		TestID: "viewport-error",
		Style: core.Style{
			FlexGrow:       1,
			MinHeight:      core.Pt(320),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            8,
			Padding:        core.All(24),
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return c.strings().LoadFailed },
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:   16,
						FontWeight: core.FontWeightSemibold,
						Color:      cx.Palette().Danger,
					}
				},
			},
			core.Text{
				Content: msg,
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize: 13,
						Color:    cx.Palette().TextMuted,
					}
				},
			},
		},
	}
}

func renderPDFPage(cx *core.Scope, c *Controller) core.Node {
	return core.View{
		TestID: "pdf-page-stage",
		Style: core.Style{
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.Edges{Top: 4, Bottom: 24},
		},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					return core.Style{
						Background:   core.RGB(0xFFFFFF),
						CornerRadius: 4,
						BorderWidth:  1,
						BorderColor:  cx.Palette().Border,
						ShadowColor:  ui.Black(0.18),
						ShadowOffset: core.Point{X: 0, Y: 4},
						ShadowRadius: 12,
					}
				},
				Children: []core.Node{
					core.Image{
						TestID:     "pdf-page-image",
						Label:      "Rendered PDF page",
						ResizeMode: core.Contain,
						SourceFunc: func() core.ImageSource {
							img := c.renderedImg.Get()
							ver := c.renderedVer.Get()
							w := c.renderedW.Get()
							h := c.renderedH.Get()
							if img == nil {
								return core.ImageSource{}
							}
							return core.ImageSource{
								Pixels:  img,
								Frozen:  true,
								Version: ver,
								Size: core.Size{
									Width:  core.Points(w),
									Height: core.Points(h),
								},
							}
						},
						StyleFunc: func() core.Style {
							w := c.renderedW.Get()
							h := c.renderedH.Get()
							if w <= 0 || h <= 0 {
								return core.Style{Width: core.Pt(420), Height: core.Pt(594)}
							}
							return core.Style{
								Width:  core.Pt(core.Points(w)),
								Height: core.Pt(core.Points(h)),
							}
						},
					},
				},
			},
		},
	}
}
