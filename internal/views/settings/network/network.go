package network

import (
	"strconv"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	viewcomp "github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Label returns a human-readable label for the given ProxyMode.
func Label(mode models.ProxyMode) string {
	switch mode {
	case models.ProxyModeNone:
		return "关闭代理"
	case models.ProxyModeCustom:
		return "自定义代理"
	default:
		return "系统代理"
	}
}

// Page renders the Network & Proxy settings subpage.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	netCfg := app.NetworkConfig.Get()

	proxyMode := core.NewSignal(cx, netCfg.ProxyMode)
	customProxy := core.NewSignal(cx, netCfg.CustomProxyURL)
	timeoutSec := core.NewSignal(cx, strconv.Itoa(netCfg.TimeoutSeconds))
	netError := core.NewSignal(cx, "")

	applyNetwork := func() {
		tSec, err := strconv.Atoi(strings.TrimSpace(timeoutSec.Get()))
		if err != nil || tSec <= 0 {
			tSec = 25
		}
		nextNet := models.NetworkConfig{
			ProxyMode:      proxyMode.Get(),
			CustomProxyURL: strings.TrimSpace(customProxy.Get()),
			TimeoutSeconds: tSec,
		}
		if err := app.SaveNetworkConfig(nextNet); err != nil {
			netError.Set(err.Error())
			return
		}
		netError.Set("")
		app.Notify("网络设置已生效", "所有飞书请求已切换至当前代理策略", ui.ToastSuccess)
	}

	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 14},
		Children: []core.Node{
			core.Text{
				Content:   "代理策略",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			viewcomp.SegmentedTabs[models.ProxyMode]{
				Size:  ui.SizeSmall,
				Value: proxyMode.Get,
				OnChange: func(m models.ProxyMode) {
					netError.Set("")
					proxyMode.Set(m)
				},
				Options: []ui.Option[models.ProxyMode]{
					{Value: models.ProxyModeSystem, Label: "系统代理"},
					{Value: models.ProxyModeNone, Label: "关闭代理"},
					{Value: models.ProxyModeCustom, Label: "自定义代理"},
				},
			},
			core.Show{
				When: func() bool { return proxyMode.Get() == models.ProxyModeCustom },
				Then: func(cx *core.Scope) core.Node {
					return components.LabeledField(cx, app, "代理地址 (HTTP / HTTPS / SOCKS5)", "http://127.0.0.1:7890", false, customProxy)
				},
			},
			components.LabeledField(cx, app, "请求超时 (秒)", "25", false, timeoutSec),
			core.Show{
				When: func() bool { return netError.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{
						ContentFunc: netError.Get,
						Style:       core.Style{FontSize: 12},
						StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Danger()} },
					}
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Padding: core.Edges{Top: 4}},
				Children: []core.Node{
					ui.Button{
						Text:    "应用网络设置",
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						TestID:  "btn-apply-network",
						OnPress: applyNetwork,
					},
				},
			},
		},
	}
}
