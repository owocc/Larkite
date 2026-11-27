package appearance

import (
	"fmt"
	"math"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type themeOption struct {
	mode  services.ThemeMode
	title string
	desc  string
}

var themeOptions = []themeOption{
	{mode: services.ThemeSystem, title: "跟随系统", desc: "自动匹配当前操作系统的浅色或深色外观"},
	{mode: services.ThemeLight, title: "浅色模式", desc: "始终使用明亮清爽的浅色界面"},
	{mode: services.ThemeDark, title: "深色模式", desc: "始终使用柔和护眼的深色界面"},
}

// Label returns a human-readable label for the given ThemeMode.
func Label(mode services.ThemeMode) string {
	switch mode {
	case services.ThemeLight:
		return "浅色模式"
	case services.ThemeDark:
		return "深色模式"
	default:
		return "跟随系统"
	}
}

// Page renders the Appearance & Theme settings subpage.
func Page(cx *core.Scope, app *state.AppState, onOpenGallery func()) core.Node {
	rows := make([]core.Node, 0, len(themeOptions))
	for _, opt := range themeOptions {
		o := opt
		hovered := core.NewSignal(cx, false)
		rows = append(rows, core.View{
			Role: core.RoleButton,
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				app.ApplyTheme(o.mode)
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(12, 16),
				CornerRadius:   10,
				Gap:            12,
			},
			StyleFunc: func() core.Style {
				bg := app.Theme.Inset()
				if hovered.Get() {
					bg = app.Theme.Hover()
				}
				border := app.Theme.Line()
				if app.ThemeMode.Get() == o.mode {
					border = app.Theme.Accent()
				}
				return core.Style{
					Background:  bg,
					Borders:     core.All(1),
					BorderColor: border,
				}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Gap: 2, FlexShrink: 1},
					Children: []core.Node{
						core.Text{
							Content:   o.title,
							Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
						},
						core.Text{
							Content:   o.desc,
							Style:     core.Style{FontSize: 11},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
						},
					},
				},
				core.Show{
					When: func() bool { return app.ThemeMode.Get() == o.mode },
					Then: func(cx *core.Scope) core.Node {
						return core.Icon{
							SVG:       lucide.Check(),
							Style:     core.Style{FontSize: 18},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
						}
					},
				},
			},
		})
	}

	presets := theme.BuiltinPresets()
	presetRows := make([]core.Node, 0, len(presets))
	for _, preset := range presets {
		p := preset
		hovered := core.NewSignal(cx, false)
		presetRows = append(presetRows, core.View{
			Role:   core.RoleButton,
			TestID: "btn-theme-preset-" + p.ID,
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				app.ApplyThemePreset(p.ID)
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(10, 14),
				CornerRadius:   10,
				Gap:            12,
			},
			StyleFunc: func() core.Style {
				bg := app.Theme.Inset()
				if hovered.Get() {
					bg = app.Theme.Hover()
				}
				border := app.Theme.Line()
				if app.ThemePreset.Get() == p.ID {
					border = app.Theme.Accent()
				}
				return core.Style{
					Background:  bg,
					Borders:     core.All(1),
					BorderColor: border,
				}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Gap: 2, FlexShrink: 1},
					Children: []core.Node{
						core.Text{
							Content:   p.Name,
							Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
						},
						core.Text{
							Content:   p.Description,
							Style:     core.Style{FontSize: 11},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
						},
					},
				},
				core.Show{
					When: func() bool { return app.ThemePreset.Get() == p.ID },
					Then: func(cx *core.Scope) core.Node {
						return core.Icon{
							SVG:       lucide.Check(),
							Style:     core.Style{FontSize: 18},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
						}
					},
				},
			},
		})
	}

	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 18},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.Text{
						Content:   "选择界面外观主题",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style:    core.Style{Gap: 8},
						Children: rows,
					},
				},
			},

			// Built-in & Official Telegram Theme Presets
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.Text{
						Content:   "主题配色（兼容 Telegram 官方主题）",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style:    core.Style{Gap: 8},
						Children: presetRows,
					},
				},
			},

			// Window Layout Section
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.Text{
						Content:   "窗口布局",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
							Padding:        core.All(14),
							CornerRadius:   10,
							Gap:            12,
							Borders:        core.All(1),
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Inset(),
								BorderColor: app.Theme.Line(),
							}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Gap: 2, FlexShrink: 1},
								Children: []core.Node{
									core.Text{
										Content:   "内嵌卡片布局 (Inset)",
										Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
									},
									core.Text{
										Content:   "将侧边栏显示为带圆角与边距的悬浮卡片",
										Style:     core.Style{FontSize: 11},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
									},
								},
							},
							ui.Switch{
								Checked: app.InsetLayout,
								Size:    ui.SizeSmall,
								Variant: ui.SwitchSystem,
								Label:   "内嵌卡片布局",
								TestID:  "switch-layout-inset",
								OnChange: func(on bool) {
									app.SetInsetLayout(on)
								},
							},
						},
					},
				},
			},

			// Chat Style Section
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.Text{
						Content:   "对话样式",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style: core.Style{
							Padding:      core.All(14),
							CornerRadius: 10,
							Gap:          14,
							Borders:      core.All(1),
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Inset(),
								BorderColor: app.Theme.Line(),
							}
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
										Style: core.Style{Gap: 2, FlexShrink: 1},
										Children: []core.Node{
											core.Text{
												Content:   "显示头像",
												Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												Content:   "在对话消息旁显示发送者头像",
												Style:     core.Style{FontSize: 11},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
										},
									},
									ui.Switch{
										Checked: app.ShowChatAvatar,
										Size:    ui.SizeSmall,
										Variant: ui.SwitchSystem,
										Label:   "显示头像",
										TestID:  "switch-chat-show-avatar",
										OnChange: func(on bool) {
											app.SetShowChatAvatar(on)
										},
									},
								},
							},
							core.View{
								Style: core.Style{Gap: 10},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 2},
										Children: []core.Node{
											core.Text{
												Content:   "消息对齐",
												Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												Content:   "设置自己发送的消息靠右显示，或所有消息统一靠左显示",
												Style:     core.Style{FontSize: 11},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
										},
									},
									core.View{
										Style: core.Style{Direction: core.Row, Gap: 10},
										Children: []core.Node{
											chatAlignPreviewCard(cx, app, "仅左侧显示", models.MessageAlignmentLeftOnly, true, "btn-chat-align-left-only"),
											chatAlignPreviewCard(cx, app, "左右都显示", models.MessageAlignmentLeftRight, false, "btn-chat-align-left-right"),
										},
									},
								},
							},
						},
					},
				},
			},

			// Chat Wallpaper Section
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
						Children: []core.Node{
							core.Text{
								Content:   "聊天背景",
								Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							core.Text{
								ContentFunc: app.ActiveWallpaperLabel,
								MaxLines:    1,
								Style:       core.Style{FontSize: 12},
								StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
							},
						},
					},
					core.View{
						Style: core.Style{
							Direction:    core.Row,
							AlignItems:   core.AlignCenter,
							Padding:      core.All(14),
							CornerRadius: 10,
							Gap:          14,
							Borders:      core.All(1),
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Inset(),
								BorderColor: app.Theme.Line(),
							}
						},
						Children: []core.Node{
							// Thumbnail Preview
							core.View{
								Style: core.Style{
									Width:        core.Pt(72),
									Height:       core.Pt(96),
									CornerRadius: 8,
									Borders:      core.All(1),
									Overflow:     core.Hidden,
									AlignItems:   core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									FlexShrink:   0,
								},
								StyleFunc: func() core.Style {
									return core.Style{
										Background:  app.Theme.Background(),
										BorderColor: app.Theme.Line(),
									}
								},
								Children: []core.Node{
									core.Dynamic(func(cx *core.Scope) core.Node {
										if wp := app.ActiveWallpaper(); wp != nil {
											return RenderWallpaperLayer(cx, app, *wp, true)
										}
										return core.Icon{
											SVG:       lucide.Image(),
											Style:     core.Style{FontSize: 22},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Faint()} },
										}
									}),
								},
							},
							// Actions: Choose from gallery / Choose from file / Reset
							core.View{
								Style: core.Style{FlexGrow: 1, FlexShrink: 1, Gap: 6},
								Children: []core.Node{
									wallpaperOptionRow(cx, app, lucide.Images, "从相册选择", "btn-wallpaper-gallery", func() {
										if onOpenGallery != nil {
											onOpenGallery()
										}
									}),
									wallpaperOptionRow(cx, app, lucide.FolderOpen, "从文件选择", "btn-wallpaper-file", func() {
										PickWallpaperFromFile(cx, app)
									}),
									core.Show{
										When: func() bool { return app.ActiveWallpaperID.Get() != "" },
										Then: func(cx *core.Scope) core.Node {
											return ui.Button{
												Text:    "恢复默认无背景",
												Variant: ui.ButtonGhost,
												Size:    ui.SizeSmall,
												TestID:  "btn-wallpaper-clear",
												OnPress: func() { app.SelectWallpaper("") },
											}
										},
									},
								},
							},
						},
					},
					// Opacity & Blur Controls
					core.View{
						Style: core.Style{
							Padding:      core.All(14),
							CornerRadius: 10,
							Gap:          14,
							Borders:      core.All(1),
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Inset(),
								BorderColor: app.Theme.Line(),
							}
						},
						Children: []core.Node{
							// Opacity Slider
							core.View{
								Style: core.Style{Gap: 8},
								Children: []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
										Children: []core.Node{
											core.Text{
												Content:   "背景透明度",
												Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												ContentFunc: func() string {
													pct := int(math.Round(app.WallpaperConfig.Get().Opacity * 100))
													return fmt.Sprintf("%d%%", pct)
												},
												Style:     core.Style{FontSize: 12},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
											},
										},
									},
									ui.Slider{
										Min:    5,
										Max:    100,
										Step:   1,
										Label:  "背景透明度",
										TestID: "slider-wallpaper-opacity",
										Value: func() float64 {
											return math.Round(app.WallpaperConfig.Get().Opacity * 100)
										},
										OnChange: func(v float64) {
											app.SetWallpaperOpacity(v / 100.0)
										},
									},
								},
							},
							// Blur Switch
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 2, FlexShrink: 1},
										Children: []core.Node{
											core.Text{
												Content:   "模糊效果",
												Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												Content:   "对聊天背景应用高斯模糊，使消息文字更清晰",
												Style:     core.Style{FontSize: 11},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
										},
									},
									ui.Switch{
										Checked: func() bool { return app.WallpaperConfig.Get().Blur },
										Size:    ui.SizeSmall,
										Variant: ui.SwitchSystem,
										Label:   "模糊效果",
										TestID:  "switch-wallpaper-blur",
										OnChange: func(on bool) {
											app.SetWallpaperBlur(on)
										},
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

func chatAlignPreviewCard(
	cx *core.Scope,
	app *state.AppState,
	label string,
	mode models.MessageAlignment,
	leftOnly bool,
	testID string,
) core.Node {
	hovered := core.NewSignal(cx, false)
	isActive := func() bool { return app.ChatMessageAlignment() == mode }

	previewRow := func(self bool, barWidthPct float32) core.Node {
		dot := core.View{
			Style: core.Style{Width: core.Pt(11), Height: core.Pt(11), CornerRadius: 6, FlexShrink: 0},
			StyleFunc: func() core.Style {
				return core.Style{Background: ui.Alpha(app.Theme.Muted(), 0.35)}
			},
		}
		bar := core.View{
			Style: core.Style{Width: core.Pct(barWidthPct), Height: core.Pt(14), CornerRadius: 4},
			StyleFunc: func() core.Style {
				if self {
					return core.Style{Background: ui.Alpha(app.Theme.Accent(), 0.38)}
				}
				return core.Style{Background: ui.Alpha(app.Theme.Muted(), 0.25)}
			},
		}
		justify := core.JustifyStart
		children := []core.Node{dot, bar}
		if self && !leftOnly {
			justify = core.JustifyEnd
			children = []core.Node{bar, dot}
		}
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: justify,
				Gap:            6,
			},
			Children: children,
		}
	}

	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		Label:  label,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			app.SetChatMessageAlignment(mode)
		},
		Style: core.Style{
			FlexGrow:     1,
			FlexShrink:   1,
			FlexBasis:    core.Pt(0),
			CornerRadius: 10,
			Borders:      core.All(1),
			Overflow:     core.Hidden,
		},
		StyleFunc: func() core.Style {
			bg := app.Theme.Background()
			border := app.Theme.Line()
			if isActive() {
				border = app.Theme.Accent()
			} else if hovered.Get() {
				bg = app.Theme.Hover()
			}
			return core.Style{
				Background:  bg,
				BorderColor: border,
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Padding: core.All(12), Gap: 7},
				Children: []core.Node{
					previewRow(false, 62),
					previewRow(true, 76),
					previewRow(false, 42),
				},
			},
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Padding:    core.Symmetric(8, 10),
					Borders:    core.Edges{Top: 1},
					Gap:        8,
				},
				StyleFunc: func() core.Style {
					bg := core.Color(0)
					if isActive() {
						bg = ui.Alpha(app.Theme.Accent(), 0.14)
					}
					return core.Style{
						Background:  bg,
						BorderColor: app.Theme.Line(),
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:          core.Pt(14),
							Height:         core.Pt(14),
							CornerRadius:   7,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							FlexShrink:     0,
						},
						StyleFunc: func() core.Style {
							if isActive() {
								return core.Style{Background: app.Theme.Accent()}
							}
							return core.Style{
								Borders:     core.All(1.5),
								BorderColor: app.Theme.Muted(),
							}
						},
						Children: []core.Node{
							core.Show{
								When: isActive,
								Then: func(cx *core.Scope) core.Node {
									return core.View{
										Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3},
										StyleFunc: func() core.Style {
											return core.Style{Background: app.Theme.OnAccent()}
										},
									}
								},
							},
						},
					},
					core.Text{
						Content: label,
						Style:   core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style {
							return core.Style{Color: app.Theme.Text()}
						},
					},
				},
			},
		},
	}
}

func wallpaperOptionRow(
	cx *core.Scope,
	app *state.AppState,
	icon func() *core.SVG,
	label string,
	testID string,
	onPress func(),
) core.Node {
	hovered := core.NewSignal(cx, false)
	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Padding:      core.Symmetric(8, 10),
			CornerRadius: 8,
			Gap:          10,
		},
		StyleFunc: func() core.Style {
			if hovered.Get() {
				return core.Style{Background: app.Theme.Hover()}
			}
			return core.Style{}
		},
		Children: []core.Node{
			core.Icon{
				SVG:       icon(),
				Style:     core.Style{FontSize: 16},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
			},
			core.Text{
				Content:   label,
				MaxLines:  1,
				Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
			},
		},
	}
}
