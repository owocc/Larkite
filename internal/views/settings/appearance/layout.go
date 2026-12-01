package appearance

import (
	"fmt"
	"math"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// LayoutSummary returns a concise human-readable summary of the active three-column card layout options.
func LayoutSummary(app *state.AppState) string {
	sidebarCard := app.InsetLayout()
	centerCard := app.CenterInsetLayout()
	rightCard := app.RightPanelInsetLayout()

	var enabled []string
	if sidebarCard {
		enabled = append(enabled, "侧边栏")
	}
	if centerCard {
		enabled = append(enabled, "中心区域")
	}
	if rightCard {
		enabled = append(enabled, "更多面板")
	}
	switch len(enabled) {
	case 0:
		return "标准平铺"
	case 3:
		return "全三栏卡片"
	case 1:
		return enabled[0] + "卡片"
	default:
		return strings.Join(enabled, " · ")
	}
}

// LayoutPage renders the Three-Column Layout configuration subpage with a live workspace
// preview and independent card toggles for sidebar, center area, and right more panel.
func LayoutPage(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		TestID: "settings-appearance-layout-page",
		Style:  core.Style{Padding: core.All(18), Gap: 20},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
						},
						Children: []core.Node{
							sectionTitle(app, "三栏布局预览"),
							core.Text{
								TestID:      "layout-preview-mode-label",
								ContentFunc: func() string { return LayoutSummary(app) },
								MaxLines:    1,
								Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
								StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
							},
						},
					},
					layoutPreviewBanner(app),
				},
			},
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					sectionTitle(app, "三栏卡片配置"),
					core.View{
						Style: core.Style{
							Padding:      core.Symmetric(4, 14),
							CornerRadius: 16,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: app.Theme.Inset()}
						},
						Children: []core.Node{
							switchSettingRow(
								app,
								"侧边栏开启卡片",
								"将左侧会话与导航栏显示为带圆角、边距与阴影的悬浮卡片",
								app.InsetLayout,
								"switch-layout-sidebar-card",
								app.SetInsetLayout,
							),
							listDivider(app),
							switchSettingRow(
								app,
								"中心区域开启卡片",
								"将中间消息聊天或设置面板显示为独立圆角卡片",
								app.CenterInsetLayout,
								"switch-layout-center-card",
								app.SetCenterInsetLayout,
							),
							listDivider(app),
							switchSettingRow(
								app,
								"更多面板开启卡片",
								"将右侧表情包等扩展面板显示为独立圆角卡片",
								app.RightPanelInsetLayout,
								"switch-layout-right-card",
								app.SetRightPanelInsetLayout,
							),
						},
					},
				},
			},
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					sectionTitle(app, "面板外观"),
					core.View{
						Style: core.Style{
							Padding:      core.All(14),
							CornerRadius: 16,
							Gap:          8,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: app.Theme.Inset()}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
									Gap:            12,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
										Children: []core.Node{
											core.Text{
												Content:   "面板圆角",
												Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												Content:   "统一控制开启卡片模式的侧边栏、中心区域与更多面板圆角大小",
												Style:     core.Style{FontSize: 11},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
										},
									},
									core.Text{
										TestID: "layout-panel-radius-value",
										ContentFunc: func() string {
											return fmt.Sprintf("%d pt", int(math.Round(float64(app.PanelCornerRadius()))))
										},
										MaxLines:  1,
										Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
									},
								},
							},
							ui.Slider{
								Min:    float64(models.MinPanelCornerRadius),
								Max:    float64(models.MaxPanelCornerRadius),
								Step:   1,
								Label:  "面板圆角",
								TestID: "slider-layout-panel-radius",
								Value: func() float64 {
									return float64(app.PanelCornerRadius())
								},
								OnChange: func(v float64) {
									app.SetPanelCornerRadius(core.Points(v))
								},
							},
						},
					},
				},
			},
		},
	}
}

func layoutPreviewBanner(app *state.AppState) core.Node {
	previewCardRadius := func() core.Points {
		return core.Points(math.Round(float64(app.PanelCornerRadius()) * 0.65))
	}
	skeletonBar := func(width core.Points, height core.Points, colorFn func() core.Color) core.Node {
		return core.View{
			Style: core.Style{
				Width:        core.Pt(width),
				Height:       core.Pt(height),
				CornerRadius: 999,
			},
			StyleFunc: func() core.Style {
				return core.Style{Background: colorFn()}
			},
		}
	}

	previewChatRow := func(active bool, titleW, subW core.Points) core.Node {
		return core.View{
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Padding:      core.Symmetric(4, 5),
				CornerRadius: 6,
				Gap:          5,
			},
			StyleFunc: func() core.Style {
				if active {
					return core.Style{Background: ui.Alpha(app.Theme.Accent(), 0.14)}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Width: core.Pt(13), Height: core.Pt(13), CornerRadius: 999, FlexShrink: core.NoShrink},
					StyleFunc: func() core.Style {
						if active {
							return core.Style{Background: app.Theme.Accent()}
						}
						return core.Style{Background: ui.Alpha(app.Theme.Muted(), 0.35)}
					},
				},
				core.View{
					Style: core.Style{Gap: 3, FlexShrink: core.Shrink(1)},
					Children: []core.Node{
						skeletonBar(titleW, 3.5, func() core.Color { return ui.Alpha(app.Theme.Text(), 0.75) }),
						skeletonBar(subW, 2.5, func() core.Color { return ui.Alpha(app.Theme.Muted(), 0.45) }),
					},
				},
			},
		}
	}

	previewBubble := func(outgoing bool, width core.Points) core.Node {
		align := core.AlignStart
		if outgoing && app.BubbleMode() {
			align = core.AlignEnd
		}
		return core.View{
			Style: core.Style{
				AlignSelf:    align,
				Width:        core.Pt(width),
				Padding:      core.Symmetric(5, 7),
				CornerRadius: 7,
				Gap:          2.5,
			},
			StyleFunc: func() core.Style {
				if outgoing {
					return core.Style{Background: app.Theme.Accent()}
				}
				return core.Style{
					Background:  app.Theme.Inset(),
					Borders:     core.All(1),
					BorderColor: app.Theme.Line(),
				}
			},
			Children: []core.Node{
				skeletonBar(width-18, 3.5, func() core.Color {
					if outgoing {
						return ui.Alpha(app.Theme.OnBrand(), 0.85)
					}
					return ui.Alpha(app.Theme.Text(), 0.75)
				}),
				skeletonBar(width-30, 2.5, func() core.Color {
					if outgoing {
						return ui.Alpha(app.Theme.OnBrand(), 0.55)
					}
					return ui.Alpha(app.Theme.Muted(), 0.55)
				}),
			},
		}
	}

	emojiGridRow := func(accentIdx int) core.Node {
		dots := make([]core.Node, 0, 3)
		for i := 0; i < 3; i++ {
			isAccent := i == accentIdx
			dots = append(dots, core.View{
				Style: core.Style{Width: core.Pt(12), Height: core.Pt(12), CornerRadius: 4},
				StyleFunc: func() core.Style {
					if isAccent {
						return core.Style{Background: ui.Alpha(app.Theme.Accent(), 0.25)}
					}
					return core.Style{Background: app.Theme.Inset()}
				},
			})
		}
		return core.View{
			Style:    core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, Gap: 4},
			Children: dots,
		}
	}

	return core.View{
		TestID: "layout-preview-banner",
		Style: core.Style{
			CornerRadius: 16,
			Overflow:     core.Hidden,
			Borders:      core.All(1),
			Height:       core.Pt(208),
			Direction:    core.Row,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  app.Theme.Background(),
				BorderColor: app.Theme.Border(),
			}
		},
		Children: []core.Node{
			// Column 1: Miniature Sidebar
			core.View{
				TestID: "layout-preview-sidebar",
				Style: core.Style{
					Width:      core.Pt(92),
					FlexShrink: core.NoShrink,
					Overflow:   core.Hidden,
				},
				StyleFunc: func() core.Style {
					sidebarCard := app.InsetLayout()
					centerCard := app.CenterInsetLayout()
					s := core.Style{}
					if sidebarCard {
						s.Background = app.Theme.Surface()
						s.Margin = core.Edges{Top: 7, Left: 7, Bottom: 7}
						s.CornerRadius = previewCardRadius()
						s.Shadows = []core.BoxShadow{
							{Offset: core.Point{Y: 2}, Blur: 6, Color: app.Theme.ShadowSubtle()},
						}
					} else {
						s.Margin = core.Edges{}
						s.CornerRadius = 0
						if !centerCard {
							s.Borders = core.Edges{Right: 1}
							s.BorderColor = app.Theme.Line()
						}
					}
					return s
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Padding: core.Edges{Top: 7, Left: 7, Right: 7, Bottom: 3}, Gap: 5},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, Gap: 3, AlignItems: core.AlignCenter},
								Children: []core.Node{
									core.View{Style: core.Style{Width: core.Pt(4.5), Height: core.Pt(4.5), CornerRadius: 999, Background: core.RGB(0xFF5F57)}},
									core.View{Style: core.Style{Width: core.Pt(4.5), Height: core.Pt(4.5), CornerRadius: 999, Background: core.RGB(0xFEBC2E)}},
									core.View{Style: core.Style{Width: core.Pt(4.5), Height: core.Pt(4.5), CornerRadius: 999, Background: core.RGB(0x28C840)}},
								},
							},
							core.View{
								Style: core.Style{Height: core.Pt(12), CornerRadius: 999, Padding: core.Symmetric(0, 5), JustifyContent: core.JustifyCenter},
								StyleFunc: func() core.Style {
									return core.Style{Background: app.Theme.Inset()}
								},
								Children: []core.Node{
									skeletonBar(28, 2.5, func() core.Color { return ui.Alpha(app.Theme.Muted(), 0.45) }),
								},
							},
						},
					},
					core.View{
						Style: core.Style{FlexGrow: 1, Padding: core.Symmetric(2, 5), Gap: 2},
						Children: []core.Node{
							previewChatRow(true, 34, 22),
							previewChatRow(false, 28, 18),
							previewChatRow(false, 36, 24),
						},
					},
					core.View{
						Style: core.Style{
							Height:         core.Pt(18),
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceAround,
							Borders:        core.Edges{Top: 1},
							Padding:        core.Symmetric(0, 6),
						},
						StyleFunc: func() core.Style {
							return core.Style{BorderColor: app.Theme.Line()}
						},
						Children: []core.Node{
							skeletonBar(10, 3.5, app.Theme.Accent),
							skeletonBar(10, 3.5, func() core.Color { return ui.Alpha(app.Theme.Muted(), 0.4) }),
							skeletonBar(10, 3.5, func() core.Color { return ui.Alpha(app.Theme.Muted(), 0.4) }),
						},
					},
				},
			},

			// Column 2 + Column 3 container (combines into one panel when both center & right cards are enabled)
			core.View{
				TestID: "layout-preview-combined",
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					Direction:  core.Row,
					Overflow:   core.Hidden,
				},
				StyleFunc: func() core.Style {
					if app.CenterInsetLayout() && app.RightPanelInsetLayout() {
						return core.Style{
							Margin:       core.Edges{Top: 7, Right: 7, Bottom: 7, Left: 7},
							CornerRadius: previewCardRadius(),
							Background:   app.Theme.Surface(),
							Shadows: []core.BoxShadow{
								{Offset: core.Point{Y: 2}, Blur: 6, Color: app.Theme.ShadowSubtle()},
							},
						}
					}
					return core.Style{
						Margin:       core.Edges{},
						CornerRadius: 0,
						Borders:      core.Edges{},
					}
				},
				Children: []core.Node{
					// Column 2: Miniature Center Area (Messages / Settings)
					core.View{
						TestID: "layout-preview-center",
						Style: core.Style{
							FlexGrow:       1,
							FlexShrink:     core.Shrink(1),
							MinWidth:       core.Pt(0),
							Overflow:       core.Hidden,
							Padding:        core.All(7),
							JustifyContent: core.JustifySpaceBetween,
						},
						StyleFunc: func() core.Style {
							centerCard := app.CenterInsetLayout()
							rightCard := app.RightPanelInsetLayout()
							if !centerCard {
								return core.Style{
									Background:   app.Theme.Background(),
									Margin:       core.Edges{},
									CornerRadius: 0,
									Borders:      core.Edges{},
								}
							}
							if rightCard {
								return core.Style{
									Background:   app.Theme.Surface(),
									Margin:       core.Edges{},
									CornerRadius: 0,
									Borders:      core.Edges{},
								}
							}
							return core.Style{
								Background:   app.Theme.Surface(),
								Margin:       core.Edges{Top: 7, Right: 7, Bottom: 7, Left: 7},
								CornerRadius: previewCardRadius(),
								Shadows: []core.BoxShadow{
									{Offset: core.Point{Y: 2}, Blur: 6, Color: app.Theme.ShadowSubtle()},
								},
							}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:    core.Row,
									AlignItems:   core.AlignCenter,
									AlignSelf:    core.AlignStart,
									Padding:      core.Symmetric(3, 7),
									CornerRadius: 999,
									Borders:      core.All(1),
									Gap:          4,
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Background:  app.Theme.Surface(),
										BorderColor: app.Theme.Line(),
									}
								},
								Children: []core.Node{
									core.View{
										Style:     core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: 999},
										StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Accent()} },
									},
									skeletonBar(32, 3.5, func() core.Color { return ui.Alpha(app.Theme.Text(), 0.75) }),
								},
							},
							core.Dynamic(func(*core.Scope) core.Node {
								return core.View{
									Style: core.Style{Gap: 5, Padding: core.Symmetric(2, 0)},
									Children: []core.Node{
										previewBubble(false, 68),
										previewBubble(true, 76),
										previewBubble(false, 56),
									},
								}
							}),
							core.View{
								Style: core.Style{
									Height:         core.Pt(18),
									CornerRadius:   999,
									Borders:        core.All(1),
									Padding:        core.Symmetric(0, 7),
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Background:  app.Theme.Surface(),
										BorderColor: app.Theme.Line(),
									}
								},
								Children: []core.Node{
									skeletonBar(42, 3.5, func() core.Color { return ui.Alpha(app.Theme.Muted(), 0.4) }),
									core.View{
										Style:     core.Style{Width: core.Pt(8), Height: core.Pt(8), CornerRadius: 999},
										StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Accent()} },
									},
								},
							},
						},
					},

					// Column 3: Miniature Right More Panel (e.g. Emoji Panel)
					core.View{
						TestID: "layout-preview-right",
						Style: core.Style{
							Width:      core.Pt(68),
							FlexShrink: core.NoShrink,
							Overflow:   core.Hidden,
						},
						StyleFunc: func() core.Style {
							centerCard := app.CenterInsetLayout()
							rightCard := app.RightPanelInsetLayout()
							s := core.Style{}
							if centerCard && rightCard {
								s.Background = app.Theme.Surface()
								s.Margin = core.Edges{}
								s.CornerRadius = 0
								s.Borders = core.Edges{Left: 1}
								s.BorderColor = app.Theme.Line()
								return s
							}
							if rightCard {
								s.Background = app.Theme.Surface()
								s.Margin = core.Edges{Top: 7, Right: 7, Bottom: 7}
								s.CornerRadius = previewCardRadius()
								s.Shadows = []core.BoxShadow{
									{Offset: core.Point{Y: 2}, Blur: 6, Color: app.Theme.ShadowSubtle()},
								}
							} else {
								s.Margin = core.Edges{}
								s.CornerRadius = 0
								if !centerCard {
									s.Borders = core.Edges{Left: 1}
									s.BorderColor = app.Theme.Line()
								}
							}
							return s
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Height:         core.Pt(22),
									Padding:        core.Symmetric(0, 7),
									JustifyContent: core.JustifyCenter,
									Borders:        core.Edges{Bottom: 1},
								},
								StyleFunc: func() core.Style {
									return core.Style{BorderColor: app.Theme.Line()}
								},
								Children: []core.Node{
									skeletonBar(24, 3.5, func() core.Color { return ui.Alpha(app.Theme.Text(), 0.7) }),
								},
							},
							core.View{
								Style: core.Style{Padding: core.All(7), Gap: 6},
								Children: []core.Node{
									emojiGridRow(0),
									emojiGridRow(-1),
									emojiGridRow(2),
									emojiGridRow(-1),
									emojiGridRow(1),
								},
							},
						},
					},
				},
			},
		},
	}
}
