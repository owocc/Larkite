package appearance

import (
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// PickWallpaperFromFile opens the system file picker for SVG/PNG/JPG/WEBP wallpapers.
func PickWallpaperFromFile(cx *core.Scope, app *state.AppState) {
	cx.PickFiles(core.PickFilesOptions{
		Multiple:  false,
		Title:     "选择背景图片或 SVG",
		Button:    "选择",
		Types:     []string{".svg", ".png", ".jpg", ".jpeg", ".webp"},
		TypesName: "图片与 SVG 背景",
	}, func(files []core.File, err error) {
		if err != nil {
			app.Notify("选择背景失败", err.Error(), ui.ToastError)
			return
		}
		if len(files) == 0 {
			return
		}
		if err := app.ImportWallpaperFile(files[0]); err != nil {
			app.Notify("导入背景失败", err.Error(), ui.ToastError)
			return
		}
		app.Notify("背景已更新", "已导入并应用新的聊天背景", ui.ToastSuccess)
	})
}

// RenderWallpaperLayer renders an SVG or raster wallpaper inside a parent container.
// When isPreview is false, it applies the user's configured opacity and blur settings.
func RenderWallpaperLayer(cx *core.Scope, app *state.AppState, item models.WallpaperItem, isPreview bool) core.Node {
	cfg := app.WallpaperConfig.Get()

	if item.Format == "svg" {
		svg, tinted := app.WallpaperSVG(item)
		if svg == nil {
			return nil
		}
		alpha := float32(cfg.Opacity)
		if isPreview {
			if item.IsPattern || tinted {
				alpha = 0.35
			} else {
				alpha = 0.92
			}
		} else if cfg.Blur {
			// Soften vector patterns without expensive per-frame BackdropFilters.
			alpha *= 0.6
		}
		return core.SVGView{
			SVG: svg,
			Style: core.Style{
				Width:   core.Pct(100),
				Height:  core.Pct(100),
				Opacity: core.Alpha(alpha),
			},
			StyleFunc: func() core.Style {
				if tinted {
					if !isPreview {
						if c, ok := theme.ParseHexColor(app.WallpaperConfig.Get().PatternColor); ok {
							return core.Style{Color: c}
						}
					}
					return core.Style{Color: app.Theme.Text()}
				}
				return core.Style{}
			},
		}
	}

	var data []byte
	var ok bool
	alpha := float32(cfg.Opacity)
	if isPreview {
		alpha = 1.0
		data, ok = app.WallpaperBytes(item)
	} else if cfg.Blur {
		data, ok = app.WallpaperBlurredBytes(item)
	} else {
		data, ok = app.WallpaperBytes(item)
	}
	if !ok {
		return nil
	}
	return core.Image{
		Source:     core.ImageSource{Data: data},
		ResizeMode: core.Cover,
		Style: core.Style{
			Width:   core.Pct(100),
			Height:  core.Pct(100),
			Opacity: core.Alpha(alpha),
		},
	}
}

// WallpaperBaseStyle builds the solid or linear-gradient background style from cfg.
func WallpaperBaseStyle(cfg models.WallpaperConfig) core.Style {
	switch cfg.BaseType {
	case models.WallpaperBaseSolid:
		if c, ok := theme.ParseHexColor(cfg.BaseColor); ok {
			return core.Style{Background: c}
		}
	case models.WallpaperBaseGradient:
		start, ok1 := theme.ParseHexColor(cfg.BaseColor)
		end, ok2 := theme.ParseHexColor(cfg.BaseColorEnd)
		if ok1 && ok2 {
			return core.Style{
				Gradients: []core.Gradient{
					core.LinearGradient(float32(cfg.BaseAngle), start, end),
				},
			}
		}
		if ok1 {
			return core.Style{Background: start}
		}
	}
	return core.Style{}
}

// RenderChatBackground renders the composite chat background: optional base color
// or gradient layer beneath the active wallpaper/pattern layer.
func RenderChatBackground(cx *core.Scope, app *state.AppState) core.Node {
	cfg := app.WallpaperConfig.Get()
	wp := app.ActiveWallpaper()
	if !cfg.HasBaseColor() && wp == nil {
		return nil
	}

	var children []core.Node
	if wp != nil {
		if layer := RenderWallpaperLayer(cx, app, *wp, false); layer != nil {
			children = append(children, layer)
		}
	}

	return core.View{
		TestID: "chat-background-composite",
		Style: core.Style{
			Width:    core.Pct(100),
			Height:   core.Pct(100),
			Overflow: core.Hidden,
		},
		StyleFunc: func() core.Style {
			return WallpaperBaseStyle(app.WallpaperConfig.Get())
		},
		Children: children,
	}
}

// GalleryPage renders the wallpaper gallery subpage with imported + built-in wallpapers
// and a "Choose from file" action.
func GalleryPage(cx *core.Scope, app *state.AppState, onDone func()) core.Node {
	return core.View{
		Style: core.Style{Padding: core.All(16), Gap: 14},
		Children: []core.Node{
			// Top "Choose from file" row (like Telegram's Choose a Wallpaper modal)
			wallpaperOptionRow(cx, app, lucide.ImagePlus, "从文件选择", "btn-gallery-pick-file", func() {
				PickWallpaperFromFile(cx, app)
			}),

			// 3-column wallpaper grid (imported + built-in + default none)
			core.Dynamic(func(cx *core.Scope) core.Node {
				items := app.AllWallpapers()
				cards := make([]core.Node, 0, len(items)+1)
				for _, item := range items {
					cards = append(cards, wallpaperCard(cx, app, item))
				}
				cards = append(cards, defaultNoneCard(cx, app))

				return core.View{
					Style: core.Style{
						Direction: core.Row,
						Wrap:      core.Wrap,
						Gap:       10,
					},
					Children: cards,
				}
			}),

			// Footer Close/Done button
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Padding: core.Edges{Top: 4}},
				Children: []core.Node{
					ui.Button{
						Text:    "完成",
						Variant: ui.ButtonGhost,
						Size:    ui.SizeSmall,
						TestID:  "btn-gallery-done",
						OnPress: func() {
							if onDone != nil {
								onDone()
							}
						},
					},
				},
			},
		},
	}
}

func wallpaperCard(cx *core.Scope, app *state.AppState, item models.WallpaperItem) core.Node {
	hovered := core.NewSignal(cx, false)
	isSelected := func() bool { return app.ActiveWallpaperID.Get() == item.ID }

	children := []core.Node{
		// Clickable preview area
		core.View{
			Role:   core.RoleButton,
			TestID: "wallpaper-card-" + item.ID,
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				app.SelectWallpaper(item.ID)
			},
			Style: core.Style{
				Width:        core.Pct(100),
				Height:       core.Pct(100),
				CornerRadius: 8,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				border := app.Theme.Line()
				bw := core.Points(1)
				if isSelected() {
					border = app.Theme.Accent()
					bw = 2
				} else if hovered.Get() {
					border = app.Theme.Muted()
				}
				return core.Style{
					Background:  app.Theme.Inset(),
					Borders:     core.All(bw),
					BorderColor: border,
				}
			},
			Children: []core.Node{
				RenderWallpaperLayer(cx, app, item, true),
				// Bottom label pill
				core.View{
					Style: core.Style{
						Position:   core.Absolute,
						Left:       core.Pt(0),
						Right:      core.Pt(0),
						Bottom:     core.Pt(0),
						Padding:    core.Symmetric(4, 6),
						Background: app.Theme.Overlay(),
					},
					Children: []core.Node{
						core.Text{
							Content:  item.Name,
							MaxLines: 1,
							Style:    core.Style{FontSize: 10, Color: app.Theme.OnOverlay(), TextAlign: core.TextAlignCenter},
						},
					},
				},
			},
		},
	}

	// Selected checkmark badge (top-left)
	children = append(children, core.Show{
		When: isSelected,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(6),
					Left:           core.Pt(6),
					Width:          core.Pt(20),
					Height:         core.Pt(20),
					CornerRadius:   10,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					PointerEvents:  core.PointerEventsNone,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: app.Theme.Accent()}
				},
				Children: []core.Node{
					core.Icon{
						SVG:       lucide.Check(),
						Style:     core.Style{FontSize: 12},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.OnAccent()} },
					},
				},
			}
		},
	})

	// Delete 'x' button for user-imported wallpapers (top-right, matching screenshot)
	if !item.Builtin {
		children = append(children, core.View{
			Role:   core.RoleButton,
			TestID: "btn-delete-wallpaper-" + item.ID,
			Label:  "删除背景",
			OnPress: func(core.PressEvent) {
				app.DeleteCustomWallpaper(item.ID)
			},
			Style: core.Style{
				Position:       core.Absolute,
				Top:            core.Pt(6),
				Right:          core.Pt(6),
				Width:          core.Pt(20),
				Height:         core.Pt(20),
				CornerRadius:   10,
				Background:     app.Theme.OverlayStrong(),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{
				core.Icon{
					SVG:   lucide.X(),
					Style: core.Style{FontSize: 12, Color: app.Theme.OnOverlay()},
				},
			},
		})
	}

	return core.View{
		Style: core.Style{
			Width:  core.Pt(120),
			Height: core.Pt(156),
		},
		Children: children,
	}
}

func defaultNoneCard(cx *core.Scope, app *state.AppState) core.Node {
	hovered := core.NewSignal(cx, false)
	isSelected := func() bool { return app.ActiveWallpaperID.Get() == "" }

	return core.View{
		Role:   core.RoleButton,
		TestID: "wallpaper-card-none",
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			app.SelectWallpaper("")
		},
		Style: core.Style{
			Width:          core.Pt(120),
			Height:         core.Pt(156),
			CornerRadius:   8,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            6,
		},
		StyleFunc: func() core.Style {
			border := app.Theme.Line()
			bw := core.Points(1)
			if isSelected() {
				border = app.Theme.Accent()
				bw = 2
			} else if hovered.Get() {
				border = app.Theme.Muted()
			}
			return core.Style{
				Background:  app.Theme.Inset(),
				Borders:     core.All(bw),
				BorderColor: border,
			}
		},
		Children: []core.Node{
			core.Icon{
				SVG:       lucide.Ban(),
				Style:     core.Style{FontSize: 22},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.Text{
				Content:   "默认无背景",
				Style:     core.Style{FontSize: 11, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
		},
	}
}
