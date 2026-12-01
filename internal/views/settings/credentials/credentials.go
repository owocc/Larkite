package credentials

import (
	"fmt"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	viewcomp "github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func maskAppID(appID string) string {
	id := strings.TrimSpace(appID)
	if id == "" {
		return "未配置"
	}
	if len(id) <= 8 {
		return id
	}
	return id[:6] + "..." + id[len(id)-3:]
}

// Summary returns a concise summary of configured application credentials for the root settings row.
func Summary(creds []models.AppCredential) string {
	if len(creds) == 0 {
		return "未配置"
	}
	def := creds[0]
	for _, c := range creds {
		if c.IsDefault {
			def = c
			break
		}
	}
	label := maskAppID(def.AppID)
	if len(creds) > 1 {
		return fmt.Sprintf("%s (共 %d 个)", label, len(creds))
	}
	return label
}

// ListPage renders the saved application credentials list inside the Settings router.
func ListPage(
	cx *core.Scope,
	app *state.AppState,
	onCreate func(),
	onEdit func(models.AppCredential),
	onConfirmDelete func(credID string),
) core.Node {
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 14},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
				Children: []core.Node{
					core.Text{
						Content:   "管理多个应用凭证，账号将与凭证 ID 不可变绑定",
						Style:     core.Style{FontSize: 12, FlexShrink: core.Shrink(1)},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					ui.Button{
						Text:    "新增凭证",
						Icon:    lucide.Plus,
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						TestID:  "btn-add-credential",
						OnPress: onCreate,
					},
				},
			},
			core.Show{
				When: func() bool { return len(app.Credentials.Get()) > 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Gap: 10},
						Children: []core.Node{
							core.Each(app.Credentials.Get, func(c models.AppCredential) string { return c.ID },
								func(cx *core.Scope, item func() models.AppCredential, _ func() int) core.Node {
									cred := item()
									return core.View{
										Style: core.Style{
											Padding:      core.Symmetric(12, 14),
											CornerRadius: 16,
											Gap:          8,
										},
										StyleFunc: func() core.Style {
											return core.Style{
												Background: app.Theme.Inset(),
											}
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
												Children: []core.Node{
													core.View{
														Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.Shrink(1)},
														Children: []core.Node{
															core.Text{
																Content:   cred.DisplayName(),
																MaxLines:  1,
																Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, FlexShrink: core.Shrink(1)},
																StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
															},
															func() core.Node {
																b := item().EffectiveBrand()
																variant := ui.BadgeNeutral
																if b == models.BrandLark {
																	variant = ui.BadgeWarn
																}
																return ui.Badge{Text: b.DisplayName(), Variant: variant}
															}(),
															core.Show{
																When: func() bool { return item().IsDefault },
																Then: func(cx *core.Scope) core.Node {
																	return ui.Badge{Text: "默认", Variant: ui.BadgeSuccess}
																},
															},
														},
													},
													core.Show{
														When: func() bool { return len(app.AccountsBoundToCredential(item().ID)) > 0 },
														Then: func(cx *core.Scope) core.Node {
															return ui.Badge{
																Text:    fmt.Sprintf("已绑定 %d 个账号", len(app.AccountsBoundToCredential(item().ID))),
																Variant: ui.BadgeNeutral,
															}
														},
													},
												},
											},
											core.Text{
												Content:   "App ID: " + maskAppID(cred.AppID) + " · ID: " + cred.ID,
												MaxLines:  1,
												Style:     core.Style{FontSize: 11},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
											core.View{
												Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 6, Padding: core.Edges{Top: 2}},
												Children: []core.Node{
													core.Show{
														When: func() bool { return !item().IsDefault },
														Then: func(cx *core.Scope) core.Node {
															return ui.Button{
																Text:    "设为默认",
																Variant: ui.ButtonSecondary,
																Size:    ui.SizeSmall,
																OnPress: func() {
																	app.SetDefaultCredential(item().ID)
																	app.Notify("已设为默认", item().DisplayName()+" 已设为默认应用凭证", ui.ToastSuccess)
																},
															}
														},
													},
													ui.Button{
														Text:    "编辑",
														Variant: ui.ButtonSecondary,
														Size:    ui.SizeSmall,
														OnPress: func() { onEdit(item()) },
													},
													ui.Button{
														Text:    "删除",
														Variant: ui.ButtonDanger,
														Size:    ui.SizeSmall,
														OnPress: func() {
															c := item()
															if len(app.AccountsBoundToCredential(c.ID)) > 0 {
																onConfirmDelete(c.ID)
																return
															}
															if err := app.DeleteCredential(c.ID); err != nil {
																app.Notify("无法删除", err.Error(), ui.ToastError)
																return
															}
															app.Notify("已删除", "应用凭证已移除", ui.ToastSuccess)
														},
													},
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
							Padding:      core.All(18),
							CornerRadius: 10,
							AlignItems:   core.AlignCenter,
							Gap:          6,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: app.Theme.Inset()}
						},
						Children: []core.Node{
							core.Text{
								Content:   "暂无已保存的应用凭证",
								Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
						},
					}
				},
			},
		},
	}
}

// EditPage renders the add/edit credential form without duplicating the Settings dialog header.
func EditPage(cx *core.Scope, app *state.AppState, credID string, onBack func()) core.Node {
	var initial models.AppCredential
	isNew := credID == ""
	if !isNew {
		if existing, ok := app.FindCredential(credID); ok {
			initial = existing
		}
	}
	if initial.RedirectURI == "" {
		initial.RedirectURI = "http://127.0.0.1:8989/callback"
	}
	if isNew && len(app.Credentials.Get()) == 0 {
		initial.IsDefault = true
	}

	draftName := core.NewSignal(cx, initial.Name)
	draftBrand := core.NewSignal(cx, initial.EffectiveBrand())
	draftAppID := core.NewSignal(cx, initial.AppID)
	draftSecret := core.NewSignal(cx, initial.AppSecret)
	draftRedirect := core.NewSignal(cx, initial.RedirectURI)
	draftDefault := core.NewSignal(cx, initial.IsDefault)

	save := func() {
		id := strings.TrimSpace(draftAppID.Get())
		secret := strings.TrimSpace(draftSecret.Get())
		if id == "" || secret == "" {
			app.Notify("校验失败", "App ID 与 App Secret 不能为空", ui.ToastError)
			return
		}
		name := strings.TrimSpace(draftName.Get())
		if name == "" {
			name = maskAppID(id)
		}
		redirect := strings.TrimSpace(draftRedirect.Get())
		if redirect == "" {
			redirect = "http://127.0.0.1:8989/callback"
		}
		app.SaveCredential(models.AppCredential{
			ID:          credID,
			Name:        name,
			Brand:       draftBrand.Get(),
			AppID:       id,
			AppSecret:   secret,
			RedirectURI: redirect,
			Scopes:      models.DefaultScopesString(),
			Port:        8989,
			IsDefault:   draftDefault.Get(),
		})
		app.Notify("已保存", "应用凭证配置已更新", ui.ToastSuccess)
		onBack()
	}

	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			viewcomp.CredentialTransferBar(cx, viewcomp.CredentialTransferProps{
				Payload: func() models.SetupSharePayload {
					return models.SetupSharePayload{
						Brand:       draftBrand.Get(),
						Name:        draftName.Get(),
						AppID:       draftAppID.Get(),
						AppSecret:   draftSecret.Get(),
						RedirectURI: draftRedirect.Get(),
					}
				},
				OnImport: func(p models.SetupSharePayload) {
					draftBrand.Set(p.Brand)
					if p.Name != "" {
						draftName.Set(p.Name)
					}
					draftAppID.Set(p.AppID)
					draftSecret.Set(p.AppSecret)
					if p.RedirectURI != "" {
						draftRedirect.Set(p.RedirectURI)
					}
				},
				OnNotify: func(title, message string, kind ui.ToastType) {
					app.Notify(title, message, kind)
				},
			}),
			core.View{
				Style: core.Style{Gap: 6},
				Children: []core.Node{
					core.Text{
						Content:   "所属应用",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
					viewcomp.SegmentedTabs[models.LarkBrand]{
						Size:     ui.SizeSmall,
						Value:    draftBrand.Get,
						OnChange: draftBrand.Set,
						Options: []ui.Option[models.LarkBrand]{
							{Value: models.BrandFeishu, Label: "飞书 (open.feishu.cn)"},
							{Value: models.BrandLark, Label: "Lark 海外版 (open.larksuite.com)"},
						},
					},
				},
			},
			components.LabeledField(cx, app, "凭证名称 (可选)", "例如：工作区应用", false, draftName),
			components.LabeledField(cx, app, "App ID", "cli_xxxxxxxxxx", false, draftAppID),
			components.LabeledField(cx, app, "App Secret", "应用密钥", true, draftSecret),
			components.LabeledField(cx, app, "Redirect URI", "http://127.0.0.1:8989/callback", false, draftRedirect),
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Padding: core.Edges{Top: 4}},
				Children: []core.Node{
					core.Text{
						Content:   "设为默认凭证",
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					ui.Switch{
						Checked:  draftDefault.Get,
						Size:     ui.SizeSmall,
						Variant:  components.SwitchVariant(app),
						Label:    "设为默认凭证",
						OnChange: draftDefault.Set,
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8, Padding: core.Edges{Top: 6}},
				Children: []core.Node{
					ui.Button{
						Text:    "复制回调地址",
						Variant: ui.ButtonGhost,
						Size:    ui.SizeSmall,
						OnPress: func() {
							cx.SetClipboard(draftRedirect.Get())
							app.Notify("已复制", draftRedirect.Get(), ui.ToastSuccess)
						},
					},
					ui.Button{
						Text:    "取消",
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: onBack,
					},
					ui.Button{
						Text:    "保存凭证",
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						TestID:  "btn-save-credential",
						OnPress: save,
					},
				},
			},
		},
	}
}

// DeleteConfirmPage renders the bound-accounts warning and confirmation inside the Settings router.
func DeleteConfirmPage(cx *core.Scope, app *state.AppState, credID string, onBack func()) core.Node {
	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "该应用凭证已被以下账号绑定。继续删除将会退出这些账号：",
				Style:     core.Style{FontSize: 12},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.View{
				Style: core.Style{
					Padding:      core.All(12),
					CornerRadius: 8,
					Gap:          6,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: app.Theme.Inset()}
				},
				Children: []core.Node{
					core.Each(
						func() []models.AccountSession {
							return app.AccountsBoundToCredential(credID)
						},
						func(a models.AccountSession) string { return a.ID },
						func(cx *core.Scope, item func() models.AccountSession, _ func() int) core.Node {
							acc := item()
							return core.Text{
								ContentFunc: func() string {
									return "• " + app.MaskPrivacyName(acc.DisplayName()) + " (" + acc.TokenType.DisplayName() + ")"
								},
								Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
							}
						},
					),
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8, Padding: core.Edges{Top: 6}},
				Children: []core.Node{
					ui.Button{
						Text:    "取消",
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: onBack,
					},
					ui.Button{
						Text:    "删除并退出上述账号",
						Variant: ui.ButtonDanger,
						Size:    ui.SizeSmall,
						OnPress: func() {
							app.ForceDeleteCredential(credID)
							app.Notify("已删除", "应用凭证已删除，绑定账号已退出", ui.ToastSuccess)
							onBack()
						},
					},
				},
			},
		},
	}
}
