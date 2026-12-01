package appearance

import (
	"fmt"
	"math"

	"github.com/larkite/larkite/internal/state"
	settingscomp "github.com/larkite/larkite/internal/views/settings/components"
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
												if wp := app.ActiveWallpaper(); wp != nil {
													return RenderWallpaperLayer(cx, app, *wp, false)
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
