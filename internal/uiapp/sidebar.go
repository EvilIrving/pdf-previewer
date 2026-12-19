package uiapp

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-ui/pkg/agent"
	"github.com/nsgo-dev/nsgo-ui/pkg/nsgoui"
	"github.com/nsgo-dev/nsgo-ui/pkg/primitive"
	"github.com/nsgo-dev/nsgo-ui/pkg/tabs"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"

	"github.com/EvilIrving/pdf-previewer/internal/pdfdoc"
)

func renderSidebar(cx *core.Scope, c *Controller) core.Node {
	return core.Show{
		When: c.sidebarOpen.Get,
		Then: func(cx *core.Scope) core.Node {
			return agent.Section{
				Label: "Sidebar",
				Children: []core.Node{
					core.View{
						TestID: "sidebar",
						StyleFunc: func() core.Style {
							p := cx.Palette()
							return core.Style{
								Width:       core.Pt(272),
								FlexShrink:  core.NoShrink,
								Direction:   core.Column,
								Background:  p.Surface,
								Borders:     core.Edges{Right: 1},
								BorderColor: p.Border,
							}
						},
						Children: []core.Node{
							renderSidebarActions(cx, c),
							renderSidebarTabs(cx, c),
							renderSidebarFooter(cx, c),
						},
					},
				},
			}
		},
	}
}

func renderSidebarActions(cx *core.Scope, c *Controller) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			p := cx.Palette()
			return core.Style{
				Padding:     core.All(12),
				Gap:         8,
				Direction:   core.Column,
				Borders:     core.Edges{Bottom: 1},
				BorderColor: p.Border,
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Gap:        8,
				},
				Children: []core.Node{
					ui.Icon(lucide.BookOpen, 16, func() core.Color { return cx.Palette().Accent }),
					core.Text{
						ContentFunc: func() string { return c.strings().AppTitle },
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize:   14,
								FontWeight: core.FontWeightSemibold,
								Color:      cx.Palette().Text,
							}
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					Direction: core.Row,
					Gap:       8,
				},
				Children: []core.Node{
					nsgoui.Button{
						TestID:   "open-folder",
						Label:    "Open Folder",
						TextFunc: func() string { return c.strings().OpenFolder },
						Icon:     lucide.FolderOpen,
						Variant:  ui.ButtonPrimary,
						Size:     ui.SizeSmall,
						Flex:     1,
						OnPress:  c.PickFolder,
					},
					nsgoui.Button{
						TestID:   "open-file",
						Label:    "Open PDF",
						TextFunc: func() string { return c.strings().OpenFile },
						Icon:     lucide.FileText,
						Variant:  ui.ButtonSecondary,
						Size:     ui.SizeSmall,
						Flex:     1,
						OnPress:  c.PickFile,
					},
				},
			},
		},
	}
}

func renderSidebarTabs(cx *core.Scope, c *Controller) core.Node {
	tabStyle := func(tabID string) func() core.Style {
		return func() core.Style {
			p := cx.Palette()
			active := c.activeTab.Get() == tabID
			bg := core.Transparent
			if active {
				bg = p.Background
			}
			return core.Style{
				FlexGrow:       1,
				Padding:        core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10},
				CornerRadius:   6,
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            6,
				Background:     bg,
			}
		}
	}

	tabTextColor := func(tabID string) func() core.Color {
		return func() core.Color {
			p := cx.Palette()
			if c.activeTab.Get() == tabID {
				return p.Text
			}
			return p.TextMuted
		}
	}

	return tabs.Root{
		Value: c.activeTab.Get,
		OnValueChange: func(v string, _ *primitive.Details) {
			c.activeTab.Set(v)
		},
		View: core.View{
			TestID: "sidebar-tabs",
			Label:  "Navigation",
			Style: core.Style{
				FlexGrow:  1,
				MinHeight: core.Pt(0),
				Direction: core.Column,
			},
			Children: []core.Node{
				tabs.List{
					View: core.View{
						TestID: "sidebar-tab-list",
						Label:  "Navigation",
						StyleFunc: func() core.Style {
							p := cx.Palette()
							return core.Style{
								Direction:   core.Row,
								Padding:     core.All(8),
								Gap:         4,
								Borders:     core.Edges{Bottom: 1},
								BorderColor: p.Border,
							}
						},
						Children: []core.Node{
							tabs.Tab{
								Value: "files",
								View: core.View{
									TestID:    "tab-files",
									Label:     "Files",
									StyleFunc: tabStyle("files"),
									Children: []core.Node{
										ui.Icon(lucide.Folder, 14, tabTextColor("files")),
										core.Text{
											ContentFunc: func() string { return c.strings().FilesTab },
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   12,
													FontWeight: core.FontWeightMedium,
													Color:      tabTextColor("files")(),
												}
											},
										},
									},
								},
							},
							tabs.Tab{
								Value: "outline",
								View: core.View{
									TestID:    "tab-outline",
									Label:     "Outline",
									StyleFunc: tabStyle("outline"),
									Children: []core.Node{
										ui.Icon(lucide.ListTree, 14, tabTextColor("outline")),
										core.Text{
											ContentFunc: func() string { return c.strings().OutlineTab },
											StyleFunc: func() core.Style {
												return core.Style{
													FontSize:   12,
													FontWeight: core.FontWeightMedium,
													Color:      tabTextColor("outline")(),
												}
											},
										},
									},
								},
							},
						},
					},
				},
				tabs.Panel{
					Value: "files",
					View: core.View{
						TestID: "panel-files",
						Style: core.Style{
							FlexGrow:  1,
							MinHeight: core.Pt(0),
							Direction: core.Column,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Padding: core.Edges{Top: 8, Bottom: 4, Left: 8, Right: 8},
								},
								Children: []core.Node{
									nsgoui.Input{
										TestID:          "file-filter",
										Label:           "Filter files",
										Value:           c.filterQuery.Get,
										PlaceholderFunc: func() string { return c.strings().FilterPlaceholder },
										OnChange:        c.filterQuery.Set,
									},
								},
							},
							core.Scroll{
								TestID: "file-tree-scroll",
								Style: core.Style{
									FlexGrow:  1,
									MinHeight: core.Pt(0),
									Padding:   core.All(8),
								},
								Children: []core.Node{
									core.Dynamic(func(cx *core.Scope) core.Node {
										_ = c.treeVersion.Get()
										sr := c.scanResult.Get()
										query := c.filterQuery.Get()
										if sr == nil || len(sr.Tree) == 0 {
											return renderEmptySidebarHint(cx,
												func() string { return c.strings().NoFilesTitle },
												func() string { return c.strings().NoFilesHint },
											)
										}
										filtered := pdfdoc.FilterTree(sr.Tree, query)
										if len(filtered) == 0 {
											return renderEmptySidebarHint(cx,
												func() string { return c.strings().NoMatches },
												func() string { return "" },
											)
										}
										var rows []core.Node
										appendTreeRows(cx, c, filtered, 0, &rows)
										return core.View{
											Style:    core.Style{Direction: core.Column, Gap: 2},
											Children: rows,
										}
									}),
								},
							},
						},
					},
				},
				tabs.Panel{
					Value: "outline",
					View: core.View{
						TestID: "panel-outline",
						Style: core.Style{
							FlexGrow:  1,
							MinHeight: core.Pt(0),
							Direction: core.Column,
						},
						Children: []core.Node{
							core.Scroll{
								TestID: "outline-scroll",
								Style: core.Style{
									FlexGrow:  1,
									MinHeight: core.Pt(0),
									Padding:   core.All(8),
								},
								Children: []core.Node{
									core.Dynamic(func(cx *core.Scope) core.Node {
										info := c.docInfo.Get()
										if info == nil || len(info.Outline) == 0 {
											return renderEmptySidebarHint(cx,
												func() string { return c.strings().NoOutlineTitle },
												func() string { return c.strings().NoOutlineHint },
											)
										}
										var rows []core.Node
										appendOutlineRows(cx, c, info.Outline, 0, &rows)
										return core.View{
											Style:    core.Style{Direction: core.Column, Gap: 2},
											Children: rows,
										}
									}),
								},
							},
						},
					},
				},
			},
		},
	}
}

func appendTreeRows(cx *core.Scope, c *Controller, nodes []*pdfdoc.TreeNode, depth int, out *[]core.Node) {
	indent := core.Points(depth*14 + 8)
	for _, n := range nodes {
		node := n
		if node.Type == pdfdoc.NodeFolder {
			chevron := lucide.ChevronRight
			folderIcon := lucide.Folder
			if node.Expanded {
				chevron = lucide.ChevronDown
				folderIcon = lucide.FolderOpen
			}
			*out = append(*out, core.View{
				Role:  core.RoleButton,
				Label: node.Name,
				StyleFunc: func() core.Style {
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          6,
						Padding:      core.Edges{Top: 5, Bottom: 5, Left: indent, Right: 8},
						CornerRadius: 6,
					}
				},
				OnPress: func(core.PressEvent) {
					c.ToggleFolderNode(node.Path)
				},
				Children: []core.Node{
					ui.Icon(chevron, 13, func() core.Color { return cx.Palette().TextMuted }),
					ui.Icon(folderIcon, 14, func() core.Color { return cx.Palette().Warning }),
					core.Text{
						Content:  node.Name,
						MaxLines: 1,
						StyleFunc: func() core.Style {
							return core.Style{
								FlexGrow:   1,
								FontSize:   13,
								FontWeight: core.FontWeightMedium,
								Color:      cx.Palette().Text,
							}
						},
					},
				},
			})
			if node.Expanded {
				appendTreeRows(cx, c, node.Children, depth+1, out)
			}
			continue
		}

		filePath := node.Path
		fileName := node.Name
		*out = append(*out, core.View{
			TestID: "file-item-" + fileName,
			Role:   core.RoleButton,
			Label:  fileName,
			StyleFunc: func() core.Style {
				p := cx.Palette()
				selected := c.selectedPath.Get() == filePath
				bg := core.Transparent
				if selected {
					bg = ui.Alpha(p.Accent, 0.16)
				}
				return core.Style{
					Direction:    core.Row,
					AlignItems:   core.AlignCenter,
					Gap:          6,
					Padding:      core.Edges{Top: 5, Bottom: 5, Left: indent + 6, Right: 8},
					CornerRadius: 6,
					Background:   bg,
				}
			},
			OnPress: func(core.PressEvent) {
				c.SelectFile(filePath)
			},
			Children: []core.Node{
				ui.Icon(lucide.FileText, 14, func() core.Color { return cx.Palette().Danger }),
				core.Text{
					Content:  fileName,
					MaxLines: 1,
					StyleFunc: func() core.Style {
						p := cx.Palette()
						col := p.Text
						weight := core.FontWeightNormal
						if c.selectedPath.Get() == filePath {
							col = p.Accent
							weight = core.FontWeightSemibold
						}
						return core.Style{
							FlexGrow:   1,
							FontSize:   13,
							FontWeight: weight,
							Color:      col,
						}
					},
				},
			},
		})
	}
}

func appendOutlineRows(cx *core.Scope, c *Controller, items []pdfdoc.OutlineItem, depth int, out *[]core.Node) {
	indent := core.Points(depth*14 + 8)
	for _, it := range items {
		item := it
		pageLabel := ""
		if item.Page > 0 {
			pageLabel = fmt.Sprintf(c.stringsUntracked().PageShortFmt, item.Page)
		}
		*out = append(*out, core.View{
			TestID: fmt.Sprintf("outline-item-%d-%s", item.Page, item.Title),
			Role:   core.RoleButton,
			Label:  item.Title,
			StyleFunc: func() core.Style {
				p := cx.Palette()
				active := item.Page > 0 && c.currentPage.Get() == item.Page
				bg := core.Transparent
				if active {
					bg = ui.Alpha(p.Accent, 0.14)
				}
				return core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Gap:            8,
					Padding:        core.Edges{Top: 5, Bottom: 5, Left: indent, Right: 8},
					CornerRadius:   6,
					Background:     bg,
				}
			},
			OnPress: func(core.PressEvent) {
				if item.Page > 0 {
					c.GoToPage(item.Page)
				}
			},
			Children: []core.Node{
				core.Text{
					Content:  item.Title,
					MaxLines: 1,
					StyleFunc: func() core.Style {
						p := cx.Palette()
						col := p.Text
						if item.Page > 0 && c.currentPage.Get() == item.Page {
							col = p.Accent
						}
						return core.Style{
							FlexGrow: 1,
							FontSize: 13,
							Color:    col,
						}
					},
				},
				core.Text{
					Content: pageLabel,
					StyleFunc: func() core.Style {
						return core.Style{
							FontSize: 11,
							Color:    cx.Palette().TextMuted,
						}
					},
				},
			},
		})
		if len(item.Children) > 0 {
			appendOutlineRows(cx, c, item.Children, depth+1, out)
		}
	}
}

func renderEmptySidebarHint(cx *core.Scope, titleFn, hintFn func() string) core.Node {
	return core.View{
		Style: core.Style{
			Padding:    core.Edges{Top: 28, Bottom: 24, Left: 12, Right: 12},
			AlignItems: core.AlignCenter,
			Gap:        4,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: titleFn,
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize:   13,
						FontWeight: core.FontWeightMedium,
						Color:      cx.Palette().TextMuted,
					}
				},
			},
			core.Text{
				ContentFunc: hintFn,
				StyleFunc: func() core.Style {
					return core.Style{
						FontSize: 11,
						Color:    cx.Palette().TextMuted,
					}
				},
			},
		},
	}
}

func renderSidebarFooter(cx *core.Scope, c *Controller) core.Node {
	return core.Show{
		When: func() bool {
			sr := c.scanResult.Get()
			return sr != nil && len(sr.Files) > 0
		},
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID: "sidebar-footer",
				StyleFunc: func() core.Style {
					p := cx.Palette()
					return core.Style{
						Padding:     core.Edges{Top: 8, Bottom: 8, Left: 12, Right: 12},
						Borders:     core.Edges{Top: 1},
						BorderColor: p.Border,
					}
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string {
							sr := c.scanResult.Get()
							n := 0
							if sr != nil {
								n = len(sr.Files)
							}
							return fmt.Sprintf(c.strings().FilesCountFmt, n)
						},
						StyleFunc: func() core.Style {
							return core.Style{
								FontSize: 11,
								Color:    cx.Palette().TextMuted,
							}
						},
					},
				},
			}
		},
	}
}
