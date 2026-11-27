package views

import (
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// SettingsDialog renders the cross-platform settings modal for appearance, credentials, and accounts.
func SettingsDialog(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.Config.Get()
	draftAppID := core.NewSignal(cx, cfg.AppID)
	draftSecret := core.NewSignal(cx, cfg.AppSecret)
	draftRedirect := core.NewSignal(cx, cfg.RedirectURI)

	return ui.Dialog{
		Open:         app.ShowSettings.Get,
		OnOpenChange: func(open bool, _ base.Reason) { app.ShowSettings.Set(open) },
		Title:        "设置与凭证管理",
		Description:  "配置外观主题、飞书应用凭证以及多账号会话",
		Style:        core.Style{Width: core.Pt(520), MaxWidth: core.Pct(95)},
		Children: []core.Node{
			core.View{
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

					// Credentials
					core.View{
						Style: core.Style{Gap: 8, Padding: core.Edges{Top: 8}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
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
					core.View{
						Style: core.Style{Gap: 8, Padding: core.Edges{Top: 8}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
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
											app.ShowSettings.Set(false)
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
															app.ShowSettings.Set(false)
														},
													}
												},
											},
										},
									}
								},
							),
						},
					},
				},
			},
		},
		Footer: []core.Node{
			ui.Button{
				Text:    "退出当前账号",
				Variant: ui.ButtonDanger,
				OnPress: func() {
					app.ShowSettings.Set(false)
					app.LogoutCurrentAccount()
				},
			},
			ui.Button{
				Text:    "完成",
				Variant: ui.ButtonPrimary,
				OnPress: func() { app.ShowSettings.Set(false) },
			},
		},
	}
}
