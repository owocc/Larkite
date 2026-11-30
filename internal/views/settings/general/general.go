package general

import (
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/network"
	"github.com/larkite/larkite/internal/views/settings/polling"
	"github.com/larkite/larkite/internal/views/settings/powersaving"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Page renders the General Settings subpage with nested routes such as Power Saving, Network, and Polling.
func Page(cx *core.Scope, app *state.AppState, onOpenPowerSaving func(), onOpenNetwork func(), onOpenPolling ...func()) core.Node {
	var openPolling func()
	if len(onOpenPolling) > 0 {
		openPolling = onOpenPolling[0]
	}
	children := []core.Node{
		core.Text{
			Content:   "电池与节能",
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
				components.NavRow(cx, app, lucide.BatteryCharging, "电池与动画", func() string {
					return powersaving.Summary(app.PowerSavingConfig.Get())
				}, "nav-settings-power-saving", onOpenPowerSaving),
			},
		},
		core.Text{
			Content:   "消息同步与轮询",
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
				components.NavRow(cx, app, lucide.RefreshCw, "消息轮询与同步", func() string {
					return polling.Summary(app.PollingConfig.Get())
				}, "nav-settings-polling", openPolling),
			},
		},
		core.Text{
			Content:   "网络与连接",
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
				components.NavRow(cx, app, lucide.Globe, "网络与代理", func() string {
					return network.Label(app.NetworkConfig.Get().ProxyMode)
				}, "nav-settings-network", onOpenNetwork),
			},
		},
	}

	if cx.Env().OS() == core.OSAndroid {
		children = append(children,
			core.Text{
				Content:   "Android 交互",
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
					components.SwitchRow(
						app,
						lucide.ArrowLeft,
						"预见式返回 (Predictive Back)",
						"开启后在二级页面支持 Android 系统侧滑预览返回上一页",
						"switch-general-predictive-back",
						app.PredictiveBackEnabled,
						app.SetPredictiveBack,
					),
				},
			},
		)
	}

	return core.View{
		TestID:   "settings-general-page",
		Style:    core.Style{Padding: core.All(18), Gap: 12},
		Children: children,
	}
}
