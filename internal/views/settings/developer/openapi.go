package developer

import (
	"context"
	"fmt"
	"time"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// OpenAPIPage renders the built-in Feishu OpenAPI debugging console inside Developer Mode.
func OpenAPIPage(cx *core.Scope, app *state.AppState) core.Node {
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

	return core.View{
		TestID: "developer-openapi-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "使用当前登录 Token 直接测试飞书 OpenAPI 接口",
				Style:     core.Style{FontSize: 12},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},

			// Presets
			core.View{
				Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, AlignItems: core.AlignCenter},
				Children: []core.Node{
					core.Text{
						Content:   "快捷模板:",
						Style:     core.Style{FontSize: 12},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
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
						Style:       core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
					},
					ui.Button{
						Text:      "发送",
						Variant:   ui.ButtonPrimary,
						Busy:      isRunning.Get,
						BusyLabel: "请求中",
						TestID:    "btn-openapi-send",
						OnPress:   sendRequest,
					},
				},
			},

			// Status bar + Copy button
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
				Children: []core.Node{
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
										Style:       core.Style{FontSize: 12},
										StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Muted()} },
									},
								},
							}
						},
					},
					ui.Button{
						Text:    "复制响应",
						Icon:    lucide.Copy,
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: func() {
							if respBody.Get() != "" {
								cx.SetClipboard(respBody.Get())
								app.Notify("已复制", "响应 JSON 已复制到剪贴板", ui.ToastSuccess)
							}
						},
					},
				},
			},

			// Response body
			core.View{
				Style: core.Style{
					Height:       core.Pt(320),
					CornerRadius: 16,
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background: app.Theme.Inset(),
					}
				},
				Children: []core.Node{
					ui.ScrollView{
						Style:        core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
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
								Style:      core.Style{FontSize: 12},
								StyleFunc:  func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
						},
					},
				},
			},
		},
	}
}
