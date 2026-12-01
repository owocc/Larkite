package developer

import (
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Summary returns a short status text for the Developer Mode row in Settings.
func Summary(cfg models.DeveloperConfig) string {
	if cfg.Enabled || cfg.CopyRawMessageEnabled {
		return "已开启"
	}
	return "已关闭"
}

// Page renders the Developer Mode settings subpage.
func Page(cx *core.Scope, app *state.AppState, onOpenConsole ...func()) core.Node {
	var openConsole func()
	if len(onOpenConsole) > 0 {
		openConsole = onOpenConsole[0]
	}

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
					CornerRadius: 16,
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background: app.Theme.Inset(),
					}
				},
				Children: []core.Node{
					toggleRow(
						app,
						lucide.Code,
						"开启开发者模式",
						"启用开发者模式后，可在会话详情等页面使用「复制原始 JSON」等调试功能",
						"switch-dev-mode-enabled",
						true,
						nil,
						func() bool { return app.DeveloperConfig.Get().Enabled },
						func(v bool) {
							cfg := app.DeveloperConfig.Get()
							cfg.Enabled = v
							app.UpdateDeveloperConfig(cfg)
						},
					),
					toggleRow(
						app,
						lucide.Braces,
						"右键复制原始消息内容",
						"在消息右键菜单中显示「复制原始内容」，用于获取完整消息 JSON 以扩展样式",
						"switch-dev-copy-raw-message",
						false,
						nil,
						func() bool { return app.DeveloperConfig.Get().CopyRawMessageEnabled },
						func(v bool) {
							cfg := app.DeveloperConfig.Get()
							cfg.CopyRawMessageEnabled = v
							app.UpdateDeveloperConfig(cfg)
						},
					),
				},
			},
			core.Text{
				Content:   "日志控制",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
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
					toggleRow(
						app,
						lucide.Globe,
						"输出网络日志",
						"需先开启开发者模式，开启后在控制台输出 HTTP 请求与响应日志",
						"switch-dev-network-log",
						true,
						func() bool { return !app.DeveloperModeEnabled() },
						func() bool { return app.NetworkLogEnabled() },
						func(v bool) {
							cfg := app.DeveloperConfig.Get()
							if !cfg.Enabled {
								return
							}
							cfg.NetworkLogEnabled = v
							app.UpdateDeveloperConfig(cfg)
						},
					),
					toggleRow(
						app,
						lucide.ScrollText,
						"输出操作日志",
						"需先开启开发者模式，开启后在控制台输出状态与用户操作日志",
						"switch-dev-action-log",
						false,
						func() bool { return !app.DeveloperModeEnabled() },
						func() bool { return app.ActionLogEnabled() },
						func(v bool) {
							cfg := app.DeveloperConfig.Get()
							if !cfg.Enabled {
								return
							}
							cfg.ActionLogEnabled = v
							app.UpdateDeveloperConfig(cfg)
						},
					),
				},
			},
			core.Text{
				Content:   "开发者工具",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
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
					components.NavRow(cx, app, lucide.Terminal, "OpenAPI 调试台", func() string {
						return "接口测试"
					}, "nav-dev-openapi", openConsole),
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
	disabled func() bool,
	checked func() bool,
	onChange func(bool),
) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(12, 16),
			Gap:            12,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Icon{
						SVG:       icon(),
						Style:     core.Style{FontSize: 18},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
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
				},
			},
			ui.Switch{
				Disabled: disabled,
				Checked:  checked,
				OnChange: onChange,
				Variant:  components.SwitchVariant(app),
				Label:    title,
				TestID:   testID,
			},
		},
	}
}
