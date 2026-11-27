package appearance

import (
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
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
func Page(cx *core.Scope, app *state.AppState) core.Node {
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

	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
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
	}
}
