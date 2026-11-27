package developer

import (
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Summary returns a short status text for the Developer Mode row in Settings.
func Summary(cfg models.DeveloperConfig) string {
	if cfg.CopyRawMessageEnabled {
		return "已开启"
	}
	return "已关闭"
}

// Page renders the Developer Mode settings subpage.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "调试与开发选项",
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
						lucide.Braces,
						"右键复制原始消息内容",
						"在消息右键菜单中显示「复制原始内容」，用于获取完整消息 JSON 以扩展样式",
						"switch-dev-copy-raw-message",
						false,
						func() bool { return app.DeveloperConfig.Get().CopyRawMessageEnabled },
						func(v bool) {
							cfg := app.DeveloperConfig.Get()
							cfg.CopyRawMessageEnabled = v
							app.UpdateDeveloperConfig(cfg)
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
