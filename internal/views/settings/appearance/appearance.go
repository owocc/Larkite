package appearance

import (
	"fmt"
	"math"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views/components"
	settingscomp "github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type themeOption struct {
	mode  services.ThemeMode
	title string
}

var themeOptions = []themeOption{
	{mode: services.ThemeSystem, title: "跟随系统"},
	{mode: services.ThemeLight, title: "浅色模式"},
	{mode: services.ThemeDark, title: "深色模式"},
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
func Page(cx *core.Scope, app *state.AppState, onOpenGallery func(), onOpenLayout ...func()) core.Node {
	var openLayout func()
	if len(onOpenLayout) > 0 {
		openLayout = onOpenLayout[0]
	}
	isAndroid := cx.Env().OS() == core.OSAndroid
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 20},
		Children: []core.Node{
			// Color Theme + Live Preview + Presets + Accent Colors
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					sectionTitle(app, "主题与配色"),
					core.View{
						Style: core.Style{
							CornerRadius: 16,
							Overflow:     core.Hidden,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background: app.Theme.Inset(),
							}
						},
						Children: []core.Node{
							themePreviewBanner(cx, app),
							themePresetStrip(cx, app),
							listDivider(app),
							accentColorStrip(cx, app),
						},
					},
					appearanceModeSegmented(cx, app),
					materialSelectRow(cx, app),
				},
			},

			// Chat & Layout Section (Bubble Mode, Avatar, Inset)
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					sectionTitle(app, "对话与布局"),
					core.View{
						Style: core.Style{
							Padding:      core.Symmetric(4, 14),
							CornerRadius: 16,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background: app.Theme.Inset(),
							}
						},
						Children: []core.Node{
							switchSettingRow(
								app,
								"气泡模式 (Bubble Mode)",
								"开启时以气泡框显示且自己消息靠右，关闭后以简洁行式靠左渲染",
								app.BubbleMode,
								"switch-chat-bubble-mode",
								app.SetBubbleMode,
							),
							listDivider(app),
							navSettingRow(
								cx,
								app,
								"布局",
								"配置侧边栏、中心区域与更多面板的三栏卡片样式",
								func() string { return LayoutSummary(app) },
								"nav-appearance-layout",
								openLayout,
							),
							listDivider(app),
							switchSettingRow(
								app,
								"侧边栏标签文字",
								"在底部导航栏图标下方显示文字标签（宽度小于 200 时自动隐藏）",
								func() bool { return app.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid) },
								"switch-sidebar-tab-labels",
								app.SetSidebarTabLabels,
							),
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
							sectionTitle(app, "聊天背景"),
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
							Padding:      core.All(14),
							CornerRadius: 16,
							Gap:          14,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background: app.Theme.Inset(),
							}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Gap:        14,
								},
								Children: []core.Node{
									// Thumbnail Preview
									core.View{
										Style: core.Style{
											Width:          core.Pt(72),
											Height:         core.Pt(96),
											CornerRadius:   8,
											Overflow:       core.Hidden,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											FlexShrink:     core.NoShrink,
										},
										StyleFunc: func() core.Style {
											return core.Style{
												Background: app.Theme.Background(),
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
										Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 6},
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
							listDivider(app),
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
									Gap:            12,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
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
										Variant: settingscomp.SwitchVariant(app),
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

func sectionTitle(app *state.AppState, title string) core.Node {
	return core.Text{
		Content:   title,
		Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
		StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
	}
}

func listDivider(app *state.AppState) core.Node {
	return core.View{
		Style: core.Style{Height: core.Pt(1), Width: core.Pct(100)},
		StyleFunc: func() core.Style {
			return core.Style{Background: app.Theme.Line()}
		},
	}
}

func navSettingRow(
	cx *core.Scope,
	app *state.AppState,
	title string,
	desc string,
	valueFunc func() string,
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
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(10, 0),
			CornerRadius:   8,
			Gap:            12,
		},
		StyleFunc: func() core.Style {
			if hovered.Get() {
				return core.Style{Background: app.Theme.Hover()}
			}
			return core.Style{}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Text{
						Content:   title,
						Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					core.Text{
						Content:   desc,
						Style:     core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink},
				Children: []core.Node{
					core.Text{
						ContentFunc: valueFunc,
						MaxLines:    1,
						Style:       core.Style{FontSize: 12},
						StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.Icon{
						SVG:       lucide.ChevronRight(),
						Style:     core.Style{FontSize: 15},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
				},
			},
		},
	}
}

func switchSettingRow(
	app *state.AppState,
	title string,
	desc string,
	checked func() bool,
	testID string,
	onChange func(bool),
) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(10, 0),
			Gap:            12,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Text{
						Content:   title,
						Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					core.Text{
						Content:   desc,
						Style:     core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
				},
			},
			ui.Switch{
				Checked:  checked,
				Size:     ui.SizeSmall,
				Variant:  settingscomp.SwitchVariant(app),
				Label:    title,
				TestID:   testID,
				OnChange: onChange,
			},
		},
	}
}

// themePreviewBanner renders a live Telegram-style chat preview reflecting the
// active theme preset, accent color, Bubble Mode alignment, avatar setting, and wallpaper.
func themePreviewBanner(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		TestID: "appearance-theme-preview",
		Style: core.Style{
			Position:       core.Relative,
			MinHeight:      core.Pt(188),
			Overflow:       core.Hidden,
			Padding:        core.Symmetric(14, 16),
			JustifyContent: core.JustifyCenter,
			Gap:            8,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background: app.Theme.Background(),
			}
		},
		Children: []core.Node{
			// Active wallpaper layer behind sample bubbles
			core.View{
				Style: core.Style{
					Position:      core.Absolute,
					Top:           core.Pt(0),
					Right:         core.Pt(0),
					Bottom:        core.Pt(0),
					Left:          core.Pt(0),
					PointerEvents: core.PointerEventsNone,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						if wp := app.ActiveWallpaper(); wp != nil {
							return RenderWallpaperLayer(cx, app, *wp, false)
						}
						return nil
					}),
				},
			},
			// Sample messages
			previewMessageRow(cx, app, true, "我", "", "", "早上好！👋", "1:18 PM", "preview-bubble-out-1"),
			previewMessageRow(cx, app, false, "owocc", "我", "早上好！👋", "现在东京几点了？", "1:20 PM", "preview-bubble-in-1"),
			previewMessageRow(cx, app, true, "我", "", "", "东京现在也是早上 😎", "1:22 PM", "preview-bubble-out-2"),
		},
	}
}

func previewMessageRow(
	cx *core.Scope,
	app *state.AppState,
	isSelf bool,
	senderName string,
	replySender string,
	replyText string,
	bodyText string,
	timeText string,
	testID string,
) core.Node {
	initials := "O"
	if isSelf {
		initials = "我"
	}
	return components.MessageRow(cx, components.MessageRowProps{
		Theme:         app.Theme,
		BubbleMode:    app.BubbleMode,
		IsSelf:        isSelf,
		SenderName:    senderName,
		TimeText:      timeText,
		ReplySender:   replySender,
		ReplyText:     replyText,
		ContentTestID: testID,
		AvatarSize:    22,
		BubbleMaxPct:  84,
		BubblePadV:    7,
		BubblePadH:    11,
		RowGap:        6,
		RenderAvatar: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{
					Width:          core.Pt(22),
					Height:         core.Pt(22),
					CornerRadius:   11,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					FlexShrink:     core.NoShrink,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: ui.Alpha(app.Theme.Accent(), 0.22)}
				},
				Children: []core.Node{
					core.Text{
						Content:   initials,
						Style:     core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
					},
				},
			}
		},
		RenderBody: func(cx *core.Scope, textCol func() core.Color, _ func() bool) core.Node {
			return core.Text{
				Content:   bodyText,
				Style:     core.Style{FontSize: 12.5},
				StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
			}
		},
	})
}

func themePresetStrip(cx *core.Scope, app *state.AppState) core.Node {
	presets := theme.BuiltinPresets()
	cards := make([]core.Node, 0, len(presets))
	for _, preset := range presets {
		cards = append(cards, themePresetCard(cx, app, preset))
	}
	return ui.ScrollView{
		Horizontal:   true,
		EdgeColor:    func() core.Color { return app.Theme.Inset() },
		Style:        core.Style{Height: core.Pt(92), FlexShrink: core.NoShrink},
		ContentStyle: core.Style{Direction: core.Row, AlignItems: core.AlignStart, Gap: 10, Padding: core.Symmetric(12, 14)},
		Children:     cards,
	}
}

func themePresetCard(cx *core.Scope, app *state.AppState, preset theme.Preset) core.Node {
	hovered := core.NewSignal(cx, false)
	isSelected := func() bool { return app.ThemePreset.Get() == preset.ID }

	paletteForPreset := func() core.Palette {
		if preset.ID == theme.PresetDefault && app.IsDark() {
			return preset.Theme.Dark
		}
		if preset.IsDark {
			return preset.Theme.Dark
		}
		return preset.Theme.Light
	}

	accentForPreset := func(pal core.Palette) core.Color {
		if hex := app.AccentColor.Get(); hex != "" {
			if c, ok := theme.ParseHexColor(hex); ok {
				return c
			}
		}
		return pal.Accent
	}

	return core.View{
		Role:   core.RoleButton,
		TestID: "btn-theme-preset-" + preset.ID,
		Label:  preset.Name,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			app.ApplyThemePreset(preset.ID)
		},
		Style: core.Style{
			AlignItems: core.AlignCenter,
			Gap:        5,
			Width:      core.Pt(80),
			FlexShrink: core.NoShrink,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(78),
					Height:         core.Pt(50),
					CornerRadius:   10,
					Padding:        core.All(7),
					Gap:            4,
					JustifyContent: core.JustifyCenter,
				},
				StyleFunc: func() core.Style {
					pal := paletteForPreset()
					border := pal.Border
					bw := core.Points(1)
					if isSelected() {
						border = app.Theme.Accent()
						bw = 2
					} else if hovered.Get() {
						border = app.Theme.Muted()
					}
					return core.Style{
						Background:  pal.Background,
						Borders:     core.All(bw),
						BorderColor: border,
					}
				},
				Children: []core.Node{
					// Mini incoming bubble
					core.View{
						Style: core.Style{
							Width:        core.Pct(64),
							Height:       core.Pt(12),
							CornerRadius: 6,
							AlignSelf:    core.AlignStart,
						},
						StyleFunc: func() core.Style {
							pal := paletteForPreset()
							return core.Style{
								Background:  pal.Surface,
								Borders:     core.All(0.75),
								BorderColor: pal.Border,
							}
						},
					},
					// Mini outgoing bubble
					core.View{
						Style: core.Style{
							Width:        core.Pct(68),
							Height:       core.Pt(12),
							CornerRadius: 6,
							AlignSelf:    core.AlignEnd,
						},
						StyleFunc: func() core.Style {
							pal := paletteForPreset()
							return core.Style{
								Background: accentForPreset(pal),
							}
						},
					},
				},
			},
			core.Text{
				Content:  preset.Name,
				MaxLines: 1,
				Style:    core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, TextAlign: core.TextAlignCenter},
				StyleFunc: func() core.Style {
					if isSelected() {
						return core.Style{Color: app.Theme.Accent(), FontWeight: core.FontWeightSemibold}
					}
					return core.Style{Color: app.Theme.Text()}
				},
			},
		},
	}
}

func accentColorStrip(cx *core.Scope, app *state.AppState) core.Node {
	presets := theme.BuiltinAccentPresets()
	swatches := make([]core.Node, 0, len(presets)+1)
	swatches = append(swatches, accentDefaultSwatch(cx, app))
	for _, p := range presets {
		swatches = append(swatches, accentColorSwatch(cx, app, p))
	}
	return ui.ScrollView{
		Horizontal:   true,
		EdgeColor:    func() core.Color { return app.Theme.Inset() },
		Style:        core.Style{Height: core.Pt(56), FlexShrink: core.NoShrink},
		ContentStyle: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.Symmetric(12, 14)},
		Children:     swatches,
	}
}

func accentDefaultSwatch(cx *core.Scope, app *state.AppState) core.Node {
	isSelected := func() bool { return app.AccentColor.Get() == "" }
	wheelDots := []core.Color{
		core.RGB(0xFF3B30),
		core.RGB(0xFF9500),
		core.RGB(0x34C759),
		core.RGB(0x00C7BE),
		core.RGB(0x007AFF),
		core.RGB(0xAF52DE),
	}

	return core.View{
		Role:   core.RoleButton,
		TestID: "btn-accent-default",
		Label:  "跟随主题默认主色",
		OnPress: func(core.PressEvent) {
			app.ApplyAccentColor("")
		},
		Style: core.Style{
			Width:          core.Pt(32),
			Height:         core.Pt(32),
			CornerRadius:   16,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.NoShrink,
		},
		StyleFunc: func() core.Style {
			if isSelected() {
				return core.Style{
					Borders:     core.All(2),
					BorderColor: app.Theme.Accent(),
					Background:  app.Theme.Surface(),
				}
			}
			return core.Style{
				Borders:     core.All(1),
				BorderColor: app.Theme.Border(),
				Background:  app.Theme.Surface(),
			}
		},
		Children: []core.Node{
			core.Canvas{
				Style: core.Style{Width: core.Pt(24), Height: core.Pt(24), PointerEvents: core.PointerEventsNone},
				Draw: func(d *core.Drawing, size core.Size) {
					cxPt := float32(size.Width) / 2
					cyPt := float32(size.Height) / 2
					radius := float32(7.5)
					fillDot := func(x, y, r float32, col core.Color) {
						d.BeginPath()
						d.Arc(x, y, r, 0, 2*math.Pi, false)
						d.ClosePath()
						d.SetFillColor(col)
						d.Fill()
					}
					for i, col := range wheelDots {
						angle := float64(i) * (2 * math.Pi / float64(len(wheelDots)))
						x := cxPt + float32(math.Cos(angle))*radius
						y := cyPt + float32(math.Sin(angle))*radius
						fillDot(x, y, 2.3, col)
					}
					fillDot(cxPt, cyPt, 2.5, app.Theme.Accent())
				},
			},
		},
	}
}

func accentColorSwatch(cx *core.Scope, app *state.AppState, preset theme.AccentPreset) core.Node {
	hex := theme.FormatHex(preset.Color)
	isSelected := func() bool { return strings.EqualFold(app.AccentColor.Get(), hex) }

	return core.View{
		Role:   core.RoleButton,
		TestID: "btn-accent-" + preset.ID,
		Label:  preset.Name,
		OnPress: func(core.PressEvent) {
			app.ApplyAccentColor(hex)
		},
		Style: core.Style{
			Width:          core.Pt(32),
			Height:         core.Pt(32),
			CornerRadius:   16,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.NoShrink,
		},
		StyleFunc: func() core.Style {
			if isSelected() {
				return core.Style{
					Borders:     core.All(2),
					BorderColor: preset.Color,
					Background:  app.Theme.Inset(),
				}
			}
			return core.Style{}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					PointerEvents:  core.PointerEventsNone,
				},
				StyleFunc: func() core.Style {
					if isSelected() {
						return core.Style{
							Width:        core.Pt(24),
							Height:       core.Pt(24),
							CornerRadius: 12,
							Background:   preset.Color,
						}
					}
					return core.Style{
						Width:        core.Pt(28),
						Height:       core.Pt(28),
						CornerRadius: 14,
						Background:   preset.Color,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:         core.Pt(10),
							Height:        core.Pt(10),
							CornerRadius:  5,
							PointerEvents: core.PointerEventsNone,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background: ui.Mix(preset.Color, core.RGB(0xFFFFFF), 0.72),
							}
						},
					},
				},
			},
		},
	}
}

func appearanceModeSegmented(cx *core.Scope, app *state.AppState) core.Node {
	items := make([]core.Node, 0, len(themeOptions))
	for _, opt := range themeOptions {
		o := opt
		hovered := core.NewSignal(cx, false)
		isSelected := func() bool { return app.ThemeMode.Get() == o.mode }
		items = append(items, core.View{
			Role:   core.RoleButton,
			TestID: "btn-theme-mode-" + string(o.mode),
			Label:  o.title,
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
				FlexGrow:       1,
				FlexShrink:     core.Shrink(1),
				FlexBasis:      core.Pt(0),
				Padding:        core.Symmetric(7, 10),
				CornerRadius:   9,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			StyleFunc: func() core.Style {
				if isSelected() {
					return core.Style{
						Background: app.Theme.Surface(),
						Shadows: []core.BoxShadow{
							{Offset: core.Point{Y: 1}, Blur: 3, Color: app.Theme.ShadowSubtle()},
						},
					}
				}
				if hovered.Get() {
					return core.Style{Background: app.Theme.Hover()}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.Text{
					Content:  o.title,
					MaxLines: 1,
					Style:    core.Style{FontSize: 12},
					StyleFunc: func() core.Style {
						if isSelected() {
							return core.Style{Color: app.Theme.Accent(), FontWeight: core.FontWeightSemibold}
						}
						return core.Style{Color: app.Theme.Text(), FontWeight: core.FontWeightMedium}
					},
				},
			},
		})
	}
	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			Padding:      core.All(4),
			CornerRadius: 12,
			Gap:          4,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: app.Theme.Inset()}
		},
		Children: items,
	}
}

func materialLabel(m models.SurfaceMaterial) string {
	switch m {
	case models.MaterialSolid:
		return "多色"
	case models.MaterialBlur:
		return "毛玻璃"
	case models.MaterialGlass:
		return "液态玻璃"
	default:
		return "多色"
	}
}

func materialSelectOptions(isApple bool) []ui.Option[models.SurfaceMaterial] {
	mats := models.AvailableMaterials(isApple)
	opts := make([]ui.Option[models.SurfaceMaterial], 0, len(mats))
	for _, m := range mats {
		opts = append(opts, ui.Option[models.SurfaceMaterial]{
			Value:  m,
			Label:  materialLabel(m),
			TestID: "material-option-" + string(m),
		})
	}
	return opts
}

func materialSelectRow(cx *core.Scope, app *state.AppState) core.Node {
	isApple := components.IsApplePlatform(cx.Env())
	subtitle := "控制悬浮栏与标签栏材质（当前系统支持多色、毛玻璃）"
	if isApple {
		subtitle = "控制悬浮栏与标签栏材质（macOS / iOS 支持多色、液态玻璃）"
	}
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(10, 14),
			CornerRadius:   16,
			Gap:            12,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: app.Theme.Inset()}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 2},
				Children: []core.Node{
					core.Text{
						Content:   "材质",
						Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					core.Text{
						Content:   subtitle,
						Style:     core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
				},
			},
			ui.Select[models.SurfaceMaterial]{
				TestID:   "select-appearance-material",
				Style:    core.Style{Width: core.Pt(120), FlexShrink: core.NoShrink},
				Value:    func() models.SurfaceMaterial { return app.GeneralConfig.Get().EffectiveMaterial(isApple) },
				OnChange: app.SetSurfaceMaterial,
				Options:  materialSelectOptions(isApple),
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
