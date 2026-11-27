package powersaving

import (
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Summary returns a short status text for the Power Saving row in Settings.
func Summary(cfg models.PowerSavingConfig) string {
	switch {
	case cfg.ChatAnimations && cfg.InterfaceAnimations:
		return "全部开启"
	case !cfg.ChatAnimations && !cfg.InterfaceAnimations:
		return "全部关闭"
	default:
		return "部分开启"
	}
}

// Page renders the Power Saving & Animations settings subpage.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "动画与节能选项",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.View{
				Style: core.Style{
					CornerRadius: 10,
					Borders:      core.All(1),
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  app.Theme.Inset(),
						BorderColor: app.Theme.Line(),
					}
				},
				Children: []core.Node{
					toggleRow(
						app,
						lucide.MessageSquare,
						"聊天动画",
						"控制聊天内的消息与交互过渡动画",
						"switch-power-chat-animations",
						true,
						func() bool { return app.PowerSavingConfig.Get().ChatAnimations },
						func(v bool) {
							cfg := app.PowerSavingConfig.Get()
							cfg.ChatAnimations = v
							app.UpdatePowerSavingConfig(cfg)
						},
					),
					toggleRow(
						app,
						lucide.CirclePlay,
						"界面动画",
						"控制按钮弹出、列表滚动等界面过渡动画",
						"switch-power-interface-animations",
						false,
						func() bool { return app.PowerSavingConfig.Get().InterfaceAnimations },
						func(v bool) {
							cfg := app.PowerSavingConfig.Get()
							cfg.InterfaceAnimations = v
							app.UpdatePowerSavingConfig(cfg)
						},
					),
				},
			},
		},
	}
}

func toggleRow(
	app *state.AppState,
	icon func() *core.SVG,
	title, desc, testID string,
	bottomBorder bool,
	checked func() bool,
	onChange func(bool),
) core.Node {
	var borders core.Edges
	if bottomBorder {
		borders = core.Edges{Bottom: 1}
	}
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(12, 16),
			Gap:            12,
			Borders:        borders,
		},
		StyleFunc: func() core.Style {
			return core.Style{BorderColor: app.Theme.Line()}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: 1},
				Children: []core.Node{
					core.Icon{
						SVG:       icon(),
						Style:     core.Style{FontSize: 18},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					core.View{
						Style: core.Style{Gap: 2, FlexShrink: 1},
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
				},
			},
			ui.Switch{
				Checked:  checked,
				OnChange: onChange,
				Variant:  ui.SwitchSystem,
				Label:    title,
				TestID:   testID,
			},
		},
	}
}
