package views

import (
	"context"
	"fmt"
	"time"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// DebugDialog renders the built-in Feishu OpenAPI debugging console.
func DebugDialog(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	baseURL := app.Client.BaseURL()
	method := core.NewSignal(cx, "GET")
	endpoint := core.NewSignal(cx, baseURL+"/open-apis/im/v1/chats?page_size=20")
	reqBody := core.NewSignal(cx, "")
	respBody := core.NewSignal(cx, "")
	statusCode := core.NewSignal(cx, 0)
	elapsedMs := core.NewSignal(cx, 0.0)
	isRunning := core.NewSignal(cx, false)

	sendRequest := func() {
		sess := app.Session.Get()
		if sess == nil || sess.AccessToken == "" {
			respBody.Set("错误: 当前未登录或缺少 Access Token")
			return
		}
		m := method.Get()
		u := endpoint.Get()
		b := reqBody.Get()
		token := sess.AccessToken
		isRunning.Set(true)

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			res, err := app.Client.ExecuteRawRequest(ctx, token, m, u, b)
			app.RootScope.Post(func() {
				isRunning.Set(false)
				if err != nil {
					respBody.Set("请求失败: " + err.Error())
					return
				}
				statusCode.Set(res.StatusCode)
				elapsedMs.Set(res.ElapsedMs)
				respBody.Set(res.Body)
			})
		}()
	}

	return ui.Dialog{
		Open:         app.ShowDebug.Get,
		OnOpenChange: func(open bool, _ base.Reason) { app.ShowDebug.Set(open) },
		Title:        "Feishu OpenAPI 调试台",
		Description:  "使用当前登录 Token 直接测试飞书 OpenAPI 接口",
		Style:        core.Style{Width: core.Pt(680), MaxWidth: core.Pct(95)},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 12},
				Children: []core.Node{
					// Presets
					core.View{
						Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, AlignItems: core.AlignCenter},
						Children: []core.Node{
							core.Text{Content: "快捷模板:", Style: core.Style{FontSize: 12, Color: colors.Muted()}},
							ui.Button{Text: "群列表", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() {
								method.Set("GET")
								endpoint.Set(app.Client.BaseURL() + "/open-apis/im/v1/chats?page_size=20")
							}},
							ui.Button{Text: "用户信息", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() {
								method.Set("GET")
								endpoint.Set(app.Client.BaseURL() + "/open-apis/authen/v1/user_info")
							}},
							ui.Button{Text: "企业信息", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() {
								method.Set("GET")
								endpoint.Set(app.Client.BaseURL() + "/open-apis/tenant/v2/tenant/query")
							}},
						},
					},

					// Method + URL + Send
					core.View{
						Style: core.Style{Direction: core.Row, Gap: 8, AlignItems: core.AlignCenter},
						Children: []core.Node{
							ui.Select[string]{
								Value:    method.Get,
								OnChange: method.Set,
								Style:    core.Style{Width: core.Pt(92)},
								Options: []ui.Option[string]{
									{Value: "GET", Label: "GET"},
									{Value: "POST", Label: "POST"},
									{Value: "DELETE", Label: "DELETE"},
								},
							},
							ui.Input{
								Value:       endpoint.Get,
								OnChange:    endpoint.Set,
								Placeholder: baseURL + "/open-apis/...",
								Style:       core.Style{FlexGrow: 1, FlexShrink: 1},
							},
							ui.Button{
								Text:      "发送",
								Variant:   ui.ButtonPrimary,
								Busy:      isRunning.Get,
								BusyLabel: "请求中",
								OnPress:   sendRequest,
							},
						},
					},

					// Status bar
					core.Show{
						When: func() bool { return statusCode.Get() > 0 },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{Direction: core.Row, Gap: 12, AlignItems: core.AlignCenter},
								Children: []core.Node{
									ui.Badge{
										TextFunc: func() string { return fmt.Sprintf("HTTP %d", statusCode.Get()) },
										VariantFunc: func() ui.BadgeVariant {
											if statusCode.Get() >= 200 && statusCode.Get() < 300 {
												return ui.BadgeSuccess
											}
											return ui.BadgeDanger
										},
									},
									core.Text{
										ContentFunc: func() string { return fmt.Sprintf("耗时 %.1f ms", elapsedMs.Get()) },
										Style:       core.Style{FontSize: 12, Color: colors.Muted()},
									},
								},
							}
						},
					},

					// Response body
					ui.ScrollView{
						Style: core.Style{
							Height: core.Pt(280), Background: colors.Inset(),
							BorderColor: colors.Border(), BorderWidth: 1, CornerRadius: 8,
						},
						ContentStyle: core.Style{Padding: core.All(12)},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									if respBody.Get() == "" {
										return "点击「发送」查看飞书 OpenAPI 响应..."
									}
									return respBody.Get()
								},
								Selectable: core.SelectableOn,
								Style:      core.Style{FontSize: 12, Color: colors.Text()},
							},
						},
					},
				},
			},
		},
		Footer: []core.Node{
			ui.Button{
				Text:    "复制响应",
				Variant: ui.ButtonSecondary,
				OnPress: func() {
					if respBody.Get() != "" {
						cx.SetClipboard(respBody.Get())
						app.Notify("已复制", "响应 JSON 已复制到剪贴板", ui.ToastSuccess)
					}
				},
			},
			ui.Button{
				Text:    "关闭",
				Variant: ui.ButtonPrimary,
				OnPress: func() { app.ShowDebug.Set(false) },
			},
		},
	}
}
