package views

import (
	"log"
	"strconv"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"
)

// OpenSettingsWindow opens Settings in an independent native OS window.
// If the window is already open (matched by Key), it focuses the existing window.
func OpenSettingsWindow(app *state.AppState) *desktop.Window {
	log.Printf("[Larkite] OpenSettingsWindow called: RootScope=%p", app.RootScope)
	win := desktop.OpenWindow(app.RootScope, desktop.WindowOptions{
		Title:  "Larkite 设置",
		Width:  560,
		Height: 660,
		Key:    "larkite-settings",
		Constraints: desktop.WindowConstraints{
			MinWidth:  460,
			MinHeight: 500,
		},
	}, func(wcx *core.Scope) core.Node {
		log.Printf("[Larkite] Settings window content builder invoked: wcx=%p", wcx)
		return core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, Background: ui.ColorsOf(wcx).Background()},
			Children: []core.Node{
				ui.ScrollView{
					Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
					ContentStyle: core.Style{Padding: core.All(20), Gap: 16},
					Children: []core.Node{
						settingsBody(wcx, app, func() {
							log.Printf("[Larkite] Settings window closing via button")
							wcx.CloseWindow()
						}),
					},
				},
				ui.Toasts{Toaster: app.Toaster, Placement: ui.ToastTop},
			},
		}
	})
	if win == nil {
		log.Printf("[Larkite] OpenWindow returned nil (multi-window unsupported or scope disposed)")
		return nil
	}
	log.Printf("[Larkite] OpenWindow returned win=%p closed=%v visible=%v", win, win.Closed(), win.Visible())
	win.Show()
	win.Focus()
	return win
}

func settingsBody(cx *core.Scope, app *state.AppState, onClose func()) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.Config.Get()
	netCfg := app.NetworkConfig.Get()

	draftAppID := core.NewSignal(cx, cfg.AppID)
	draftSecret := core.NewSignal(cx, cfg.AppSecret)
	draftRedirect := core.NewSignal(cx, cfg.RedirectURI)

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
		Style: core.Style{Gap: 16},
		Children: []core.Node{
			// Theme Appearance
			core.View{
				Style: core.Style{Gap: 6},
				Children: []core.Node{
					core.Text{Content: "外观主题", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
					ui.Tabs[services.ThemeMode]{
						Variant:  ui.TabsSegmented,
						Equal:    true,
						Size:     ui.SizeSmall,
						Value:    app.ThemeMode.Get,
						OnChange: app.ApplyTheme,
						Options: []ui.Option[services.ThemeMode]{
							{Value: services.ThemeSystem, Label: "跟随系统"},
							{Value: services.ThemeLight, Label: "浅色模式"},
							{Value: services.ThemeDark, Label: "深色模式"},
						},
					},
				},
			},

			// Network & Proxy Settings
			core.View{
				Style: core.Style{Gap: 8, Padding: core.Edges{Top: 10}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
				Children: []core.Node{
					core.Text{Content: "网络与代理设置", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
					ui.Tabs[models.ProxyMode]{
						Variant: ui.TabsSegmented,
						Equal:   true,
						Size:    ui.SizeSmall,
						Value:   proxyMode.Get,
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
							return labeledField(cx, "代理地址 (HTTP / HTTPS / SOCKS5)", "http://127.0.0.1:7890", false, customProxy)
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignEnd, Gap: 8},
						Children: []core.Node{
							core.View{
								Style: core.Style{FlexGrow: 1, FlexShrink: 1},
								Children: []core.Node{
									labeledField(cx, "请求超时 (秒)", "25", false, timeoutSec),
								},
							},
							ui.Button{
								Text:    "应用网络设置",
								Variant: ui.ButtonPrimary,
								Size:    ui.SizeSmall,
								TestID:  "btn-apply-network",
								OnPress: applyNetwork,
							},
						},
					},
					core.Show{
						When: func() bool { return netError.Get() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.Text{ContentFunc: netError.Get, Style: core.Style{FontSize: 12, Color: colors.Danger()}}
						},
					},
				},
			},

			// Credentials
			core.View{
				Style: core.Style{Gap: 8, Padding: core.Edges{Top: 10}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
				Children: []core.Node{
					core.Text{Content: "飞书应用凭证", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
					labeledField(cx, "App ID", "cli_xxxxxxxxxx", false, draftAppID),
					labeledField(cx, "App Secret", "应用密钥", true, draftSecret),
					labeledField(cx, "Redirect URI", "http://127.0.0.1:8989/callback", false, draftRedirect),
					core.View{
						Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8},
						Children: []core.Node{
							ui.Button{
								Text:    "复制回调地址",
								Variant: ui.ButtonSecondary,
								Size:    ui.SizeSmall,
								OnPress: func() {
									cx.SetClipboard(draftRedirect.Get())
									app.Notify("已复制", draftRedirect.Get(), ui.ToastSuccess)
								},
							},
							ui.Button{
								Text:    "保存凭证",
								Variant: ui.ButtonPrimary,
								Size:    ui.SizeSmall,
								OnPress: func() {
									next := app.Config.Get()
									next.AppID = strings.TrimSpace(draftAppID.Get())
									next.AppSecret = strings.TrimSpace(draftSecret.Get())
									next.RedirectURI = strings.TrimSpace(draftRedirect.Get())
									app.SaveConfig(next)
									app.Notify("已保存", "应用凭证配置已更新", ui.ToastSuccess)
								},
							},
						},
					},
				},
			},

			// Account Management
			core.Show{
				When: func() bool { return len(app.Accounts.Get()) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Gap: 8, Padding: core.Edges{Top: 10}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
								Children: []core.Node{
									core.Text{Content: "当前账号与多账号", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}},
									ui.Button{
										Text:    "添加新账号",
										Variant: ui.ButtonSecondary,
										Size:    ui.SizeSmall,
										OnPress: func() {
											onClose()
											app.IsAddingAccount.Set(true)
										},
									},
								},
							},
							core.Each(app.Accounts.Get, func(a models.AccountSession) string { return a.ID },
								func(cx *core.Scope, item func() models.AccountSession, _ func() int) core.Node {
									acc := item()
									isActive := acc.ID == app.ActiveAccountID.Get()
									return core.View{
										Style: core.Style{
											Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween,
											Padding: core.Symmetric(8, 10), CornerRadius: 8,
											Background: colors.Inset(),
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{Gap: 2},
												Children: []core.Node{
													core.Text{Content: acc.DisplayName(), Style: core.Style{FontSize: 13, FontWeight: core.FontWeightMedium}},
													core.Text{Content: acc.TokenType.DisplayName(), Style: core.Style{FontSize: 11, Color: colors.Muted()}},
												},
											},
											core.Show{
												When: func() bool { return isActive },
												Then: func(cx *core.Scope) core.Node {
													return ui.Badge{Text: "当前使用", Variant: ui.BadgeSuccess}
												},
												Else: func(cx *core.Scope) core.Node {
													return ui.Button{
														Text:    "切换",
														Variant: ui.ButtonSecondary,
														Size:    ui.SizeSmall,
														OnPress: func() {
															app.SwitchAccount(item().ID)
															onClose()
														},
													}
												},
											},
										},
									}
								},
							),
						},
					}
				},
			},

			// Window Footer Actions
			core.View{
				Style: core.Style{
					Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8,
					Padding: core.Edges{Top: 12}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line(),
				},
				Children: []core.Node{
					core.Show{
						When: app.IsLoggedIn,
						Then: func(cx *core.Scope) core.Node {
							return ui.Button{
								Text:    "退出当前账号",
								Variant: ui.ButtonDanger,
								OnPress: func() {
									onClose()
									app.LogoutCurrentAccount()
								},
							}
						},
					},
					ui.Button{
						Text:    "关闭窗口",
						Variant: ui.ButtonSecondary,
						OnPress: onClose,
					},
				},
			},
		},
	}
}
