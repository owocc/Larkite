package account

import (
	"fmt"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/credentials"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// HubPage renders the Account category page containing Account Management and App Credentials.
func HubPage(cx *core.Scope, app *state.AppState, onOpenAccountManage func(), onOpenCredentials func()) core.Node {
	return core.View{
		TestID: "settings-account-hub-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "账号与凭证",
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
					components.NavRow(cx, app, lucide.Users, "账号管理", func() string {
						n := len(app.Accounts.Get())
						if n == 0 {
							return "未登录"
						}
						return fmt.Sprintf("%d 个账号", n)
					}, "nav-settings-account-manage", onOpenAccountManage),
					components.NavRow(cx, app, lucide.KeyRound, "应用凭证", func() string {
						return credentials.Summary(app.Credentials.Get())
					}, "nav-settings-credentials", onOpenCredentials),
				},
			},
		},
	}
}

// Page renders the Account & Multi-Account management subpage.
func Page(cx *core.Scope, app *state.AppState, onClose func()) core.Node {
	closePage := func() {
		if onClose != nil {
			onClose()
		}
	}
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 14},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
				Children: []core.Node{
					core.Text{
						Content:   "已保存的账号",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					ui.Button{
						Text:    "添加新账号",
						Icon:    lucide.Plus,
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: func() {
							closePage()
							app.IsAddingAccount.Set(true)
						},
					},
				},
			},
			core.Show{
				When: func() bool { return len(app.Accounts.Get()) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Gap: 8},
						Children: []core.Node{
							core.Each(app.Accounts.Get, func(a models.AccountSession) string { return a.ID },
								func(cx *core.Scope, item func() models.AccountSession, _ func() int) core.Node {
									acc := item()
									isActive := acc.ID == app.ActiveAccountID.Get()
									avatarURL := ""
									if acc.Session.User != nil {
										avatarURL = acc.Session.User.BestAvatarURL()
									}
									return core.View{
										Style: core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifySpaceBetween,
											Padding:        core.Symmetric(10, 12),
											CornerRadius:   16,
											Gap:            10,
										},
										StyleFunc: func() core.Style {
											return core.Style{
												Background: app.Theme.Inset(),
											}
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexShrink: core.Shrink(1)},
												Children: []core.Node{
													core.Dynamic(func(cx *core.Scope) core.Node {
														return ui.Avatar{
															Name:  app.MaskPrivacyAvatarName(acc.DisplayName()),
															Image: app.PrivacyAvatarSource(avatarURL),
															Size:  36,
															Style: core.Style{Overflow: core.Hidden},
														}
													}),
													core.View{
														Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
														Children: []core.Node{
															core.Text{
																ContentFunc: func() string { return app.MaskPrivacyName(acc.DisplayName()) },
																MaxLines:    1,
																Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
																StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
															},
															core.Text{
																Content: func() string {
																	sub := acc.TokenType.DisplayName() + " · " + acc.EffectiveBrand().DisplayName()
																	if acc.CredentialID != "" {
																		sub += " · 凭证: " + app.CredentialDisplayName(acc.CredentialID)
																	}
																	return sub
																}(),
																MaxLines:  1,
																Style:     core.Style{FontSize: 11},
																StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
															},
														},
													},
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
															closePage()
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
				Else: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Padding:      core.All(16),
							CornerRadius: 10,
							AlignItems:   core.AlignCenter,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: app.Theme.Inset()}
						},
						Children: []core.Node{
							core.Text{
								Content:   "暂无已保存的账号",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
						},
					}
				},
			},
			core.Show{
				When: app.IsLoggedIn,
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Padding:    core.Edges{Top: 12},
							AlignItems: core.AlignEnd,
						},
						Children: []core.Node{
							ui.Button{
								Text:    "退出当前账号",
								Variant: ui.ButtonDanger,
								Size:    ui.SizeSmall,
								OnPress: func() {
									closePage()
									app.LogoutCurrentAccount()
								},
							},
						},
					}
				},
			},
		},
	}
}
