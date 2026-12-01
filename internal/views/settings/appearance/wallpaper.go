package appearance

import (
	"fmt"
	"math"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	settingscomp "github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// WallpaperPage renders the Chat Wallpaper configuration subpage.
func WallpaperPage(cx *core.Scope, app *state.AppState, onOpenGallery func()) core.Node {
	return core.View{
		TestID: "settings-appearance-wallpaper-page",
		Style:  core.Style{Padding: core.All(18), Gap: 20},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 10},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
						Children: []core.Node{
							sectionTitle(app, "聊天背景"),
							core.Text{
								TestID:      "wallpaper-active-label",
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
												if bg := RenderChatBackground(cx, app); bg != nil {
													return bg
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
												When: func() bool {
													cfg := app.WallpaperConfig.Get()
													return app.ActiveWallpaperID.Get() != "" || cfg.HasBaseColor() || cfg.PatternColor != ""
												},
												Then: func(cx *core.Scope) core.Node {
													return ui.Button{
														Text:    "恢复默认无背景",
														Variant: ui.ButtonGhost,
														Size:    ui.SizeSmall,
														TestID:  "btn-wallpaper-clear",
														OnPress: func() {
															app.SelectWallpaper("")
															app.ResetWallpaperColors()
														},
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
			wallpaperColorSection(cx, app),
		},
	}
}

type baseTypeOption struct {
	kind   models.WallpaperBaseType
	label  string
	testID string
}

var baseTypeOptions = []baseTypeOption{
	{kind: models.WallpaperBaseNone, label: "默认", testID: "btn-wallpaper-base-none"},
	{kind: models.WallpaperBaseSolid, label: "纯色", testID: "btn-wallpaper-base-solid"},
	{kind: models.WallpaperBaseGradient, label: "渐变", testID: "btn-wallpaper-base-gradient"},
}

type gradientPreset struct {
	id    string
	name  string
	start string
	end   string
	angle float64
}

var solidBasePresets = []string{
	"#dbeafe", "#ede9fe", "#fce7f3", "#dcfce7",
	"#fef3c7", "#1e293b", "#2e1065", "#111827",
}

var gradientBasePresets = []gradientPreset{
	{id: "sky-violet", name: "晴空紫韵", start: "#dbeafe", end: "#ede9fe", angle: 135},
	{id: "sakura-dawn", name: "樱落晨曦", start: "#fce7f3", end: "#fef3c7", angle: 135},
	{id: "mint-breeze", name: "薄荷清风", start: "#d1fae5", end: "#cffafe", angle: 135},
	{id: "sunset-glow", name: "暮色晚霞", start: "#f472b6", end: "#fb923c", angle: 135},
	{id: "deep-ocean", name: "深海极光", start: "#0f172a", end: "#1e3a8a", angle: 135},
	{id: "night-nebula", name: "暗夜星云", start: "#1e1b4b", end: "#581c87", angle: 135},
	{id: "forest-night", name: "森林夜曲", start: "#064e3b", end: "#0f172a", angle: 135},
}

var patternColorPresets = []string{
	"#ffffff", "#000000", "#3b82f6", "#10b981", "#f59e0b", "#ec4899",
}

func wallpaperColorSection(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		Style: core.Style{Gap: 10},
		Children: []core.Node{
			sectionTitle(app, "底色与图案颜色"),
			core.View{
				Style: core.Style{
					Padding:      core.All(14),
					CornerRadius: 16,
					Gap:          14,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: app.Theme.Inset()}
				},
				Children: []core.Node{
					// Base color mode selector
					core.View{
						Style: core.Style{Gap: 8},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
								Children: []core.Node{
									core.Text{
										Content:   "背景底色",
										Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
									},
									core.Text{
										TestID: "wallpaper-base-type-label",
										ContentFunc: func() string {
											switch app.WallpaperConfig.Get().BaseType {
											case models.WallpaperBaseSolid:
												return "纯色"
											case models.WallpaperBaseGradient:
												return "渐变"
											default:
												return "默认"
											}
										},
										Style:     core.Style{FontSize: 12},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
									},
								},
							},
							baseTypeSegmented(cx, app),
						},
					},

					// Solid color controls
					core.Show{
						When: func() bool {
							return app.WallpaperConfig.Get().BaseType == models.WallpaperBaseSolid
						},
						Then: func(cx *core.Scope) core.Node {
							return solidBaseControls(cx, app)
						},
					},

					// Gradient controls
					core.Show{
						When: func() bool {
							return app.WallpaperConfig.Get().BaseType == models.WallpaperBaseGradient
						},
						Then: func(cx *core.Scope) core.Node {
							return gradientBaseControls(cx, app)
						},
					},

					listDivider(app),

					// SVG pattern color controls
					patternColorControls(cx, app),
				},
			},
		},
	}
}

func baseTypeSegmented(cx *core.Scope, app *state.AppState) core.Node {
	items := make([]core.Node, 0, len(baseTypeOptions))
	for _, opt := range baseTypeOptions {
		o := opt
		hovered := core.NewSignal(cx, false)
		isSelected := func() bool { return app.WallpaperConfig.Get().BaseType == o.kind }
		items = append(items, core.View{
			Role:   core.RoleButton,
			TestID: o.testID,
			Label:  o.label,
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				app.SetWallpaperBaseType(o.kind)
			},
			Style: core.Style{
				FlexGrow:       1,
				FlexShrink:     core.Shrink(1),
				FlexBasis:      core.Pt(0),
				Padding:        core.Symmetric(6, 10),
				CornerRadius:   8,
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
					Content:  o.label,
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
			Padding:      core.All(3),
			CornerRadius: 10,
			Gap:          4,
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: app.Theme.Background()}
		},
		Children: items,
	}
}

func solidBaseControls(cx *core.Scope, app *state.AppState) core.Node {
	swatches := make([]core.Node, 0, len(solidBasePresets))
	for _, hex := range solidBasePresets {
		h := hex
		c, _ := theme.ParseHexColor(h)
		swatches = append(swatches, colorCircleSwatch(cx, app, c, "btn-solid-preset-"+strings.TrimPrefix(h, "#"), func() bool {
			return strings.EqualFold(app.WallpaperConfig.Get().BaseColor, h)
		}, func() {
			app.SetWallpaperBaseColor(h)
		}))
	}

	return core.View{
		Style: core.Style{Gap: 10},
		Children: []core.Node{
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
				Children: swatches,
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10},
				Children: []core.Node{
					core.Text{
						Content:   "自定义颜色",
						Style:     core.Style{FontSize: 12},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									if hex := app.WallpaperConfig.Get().BaseColor; hex != "" {
										return hex
									}
									return models.DefaultWallpaperBaseColor
								},
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
							ui.ColorWell{
								Label:  "自定义底色",
								TestID: "colorwell-wallpaper-base-start",
								Value: func() core.Color {
									return parseHexOrFallback(app.WallpaperConfig.Get().BaseColor, models.DefaultWallpaperBaseColor)
								},
								Picker: ui.ColorPicker{
									NoAlpha: true,
									Format:  base.ColorFormatHex,
								},
								OnChange: func(c core.Color) {
									app.SetWallpaperBaseColor(theme.FormatHex(c))
								},
							},
						},
					},
				},
			},
		},
	}
}

func gradientBaseControls(cx *core.Scope, app *state.AppState) core.Node {
	presets := make([]core.Node, 0, len(gradientBasePresets))
	for _, p := range gradientBasePresets {
		gp := p
		startCol, _ := theme.ParseHexColor(gp.start)
		endCol, _ := theme.ParseHexColor(gp.end)
		isSelected := func() bool {
			cfg := app.WallpaperConfig.Get()
			return strings.EqualFold(cfg.BaseColor, gp.start) && strings.EqualFold(cfg.BaseColorEnd, gp.end)
		}
		presets = append(presets, core.View{
			Role:   core.RoleButton,
			TestID: "btn-gradient-preset-" + gp.id,
			Label:  gp.name,
			OnPress: func(core.PressEvent) {
				app.SetWallpaperGradient(gp.start, gp.end, gp.angle)
			},
			Style: core.Style{
				Width:          core.Pt(30),
				Height:         core.Pt(30),
				CornerRadius:   15,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			StyleFunc: func() core.Style {
				if isSelected() {
					return core.Style{
						Borders:     core.All(2),
						BorderColor: app.Theme.Accent(),
					}
				}
				return core.Style{
					Borders:     core.All(1),
					BorderColor: app.Theme.Border(),
				}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Width:         core.Pt(24),
						Height:        core.Pt(24),
						CornerRadius:  12,
						PointerEvents: core.PointerEventsNone,
						Gradients: []core.Gradient{
							core.LinearGradient(float32(gp.angle), startCol, endCol),
						},
					},
				},
			},
		})
	}

	return core.View{
		Style: core.Style{Gap: 12},
		Children: []core.Node{
			// Gradient preset strip
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
				Children: presets,
			},

			// Custom gradient start & end ColorWells
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							core.Text{
								Content:   "起",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							ui.ColorWell{
								Label:  "渐变起始颜色",
								TestID: "colorwell-wallpaper-base-start",
								Value: func() core.Color {
									return parseHexOrFallback(app.WallpaperConfig.Get().BaseColor, models.DefaultWallpaperBaseColor)
								},
								Picker: ui.ColorPicker{
									NoAlpha: true,
									Format:  base.ColorFormatHex,
								},
								OnChange: func(c core.Color) {
									app.SetWallpaperBaseColor(theme.FormatHex(c))
								},
							},
							core.Text{
								Content:   "止",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							ui.ColorWell{
								Label:  "渐变结束颜色",
								TestID: "colorwell-wallpaper-base-end",
								Value: func() core.Color {
									return parseHexOrFallback(app.WallpaperConfig.Get().BaseColorEnd, models.DefaultWallpaperBaseColorEnd)
								},
								Picker: ui.ColorPicker{
									NoAlpha: true,
									Format:  base.ColorFormatHex,
								},
								OnChange: func(c core.Color) {
									app.SetWallpaperBaseColorEnd(theme.FormatHex(c))
								},
							},
						},
					},
					ui.Button{
						Text:    "交换",
						Variant: ui.ButtonGhost,
						Size:    ui.SizeSmall,
						TestID:  "btn-wallpaper-gradient-swap",
						OnPress: func() {
							cfg := app.WallpaperConfig.Get()
							start := cfg.BaseColor
							if start == "" {
								start = models.DefaultWallpaperBaseColor
							}
							end := cfg.BaseColorEnd
							if end == "" {
								end = models.DefaultWallpaperBaseColorEnd
							}
							app.SetWallpaperGradient(end, start, cfg.BaseAngle)
						},
					},
				},
			},

			// Gradient angle slider
			core.View{
				Style: core.Style{Gap: 6},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
						Children: []core.Node{
							core.Text{
								Content:   "渐变角度",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							core.Text{
								ContentFunc: func() string {
									return fmt.Sprintf("%d°", int(math.Round(app.WallpaperConfig.Get().BaseAngle)))
								},
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
							},
						},
					},
					ui.Slider{
						Min:    0,
						Max:    360,
						Step:   5,
						Label:  "渐变角度",
						TestID: "slider-wallpaper-base-angle",
						Value: func() float64 {
							return math.Round(app.WallpaperConfig.Get().BaseAngle)
						},
						OnChange: func(v float64) {
							app.SetWallpaperBaseAngle(v)
						},
					},
				},
			},
		},
	}
}

func patternColorControls(cx *core.Scope, app *state.AppState) core.Node {
	swatches := make([]core.Node, 0, len(patternColorPresets))
	for _, hex := range patternColorPresets {
		h := hex
		c, _ := theme.ParseHexColor(h)
		swatches = append(swatches, colorCircleSwatch(cx, app, c, "btn-pattern-preset-"+strings.TrimPrefix(h, "#"), func() bool {
			return strings.EqualFold(app.WallpaperConfig.Get().PatternColor, h)
		}, func() {
			app.SetWallpaperPatternColor(h)
		}))
	}

	return core.View{
		Style: core.Style{Gap: 10},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
				Children: []core.Node{
					core.View{
						Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
						Children: []core.Node{
							core.Text{
								Content:   "SVG 图案颜色",
								Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
							core.Text{
								Content:   "自定义单色 SVG 图案线条与填充颜色",
								Style:     core.Style{FontSize: 11},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
						},
					},
					core.Text{
						TestID: "wallpaper-pattern-color-label",
						ContentFunc: func() string {
							if hex := app.WallpaperConfig.Get().PatternColor; hex != "" {
								return hex
							}
							return "跟随主题"
						},
						Style:     core.Style{FontSize: 12},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, AlignItems: core.AlignCenter, Gap: 8},
				Children: append(append([]core.Node{
					ui.Button{
						Text:    "跟随主题",
						Variant: ui.ButtonGhost,
						Size:    ui.SizeSmall,
						TestID:  "btn-pattern-color-default",
						OnPress: func() {
							app.SetWallpaperPatternColor("")
						},
					},
				}, swatches...),
					ui.ColorWell{
						Label:  "自定义 SVG 图案颜色",
						TestID: "colorwell-wallpaper-pattern",
						Value: func() core.Color {
							if c, ok := theme.ParseHexColor(app.WallpaperConfig.Get().PatternColor); ok {
								return c
							}
							return app.Theme.Text()
						},
						Picker: ui.ColorPicker{
							NoAlpha: true,
							Format:  base.ColorFormatHex,
						},
						OnChange: func(c core.Color) {
							app.SetWallpaperPatternColor(theme.FormatHex(c))
						},
					},
				),
			},
		},
	}
}

func colorCircleSwatch(
	cx *core.Scope,
	app *state.AppState,
	color core.Color,
	testID string,
	isSelected func() bool,
	onPress func(),
) core.Node {
	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Width:          core.Pt(28),
			Height:         core.Pt(28),
			CornerRadius:   14,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			if isSelected() {
				return core.Style{
					Borders:     core.All(2),
					BorderColor: app.Theme.Accent(),
				}
			}
			return core.Style{
				Borders:     core.All(1),
				BorderColor: app.Theme.Border(),
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:         core.Pt(22),
					Height:        core.Pt(22),
					CornerRadius:  11,
					Background:    color,
					PointerEvents: core.PointerEventsNone,
				},
			},
		},
	}
}

func parseHexOrFallback(hex, fallback string) core.Color {
	if c, ok := theme.ParseHexColor(hex); ok {
		return c
	}
	if c, ok := theme.ParseHexColor(fallback); ok {
		return c
	}
	return core.RGB(0xDBEAFE)
}
