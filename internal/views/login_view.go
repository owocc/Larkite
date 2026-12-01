package views

import (
	"fmt"
	"log"
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type loginMode string

const (
	loginModeOAuth  loginMode = "oauth"
	loginModeTenant loginMode = "tenant"
	loginModeDirect loginMode = "direct"
)

// LoginView renders the cross-platform multi-mode Feishu authentication screen.
func LoginView(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	cfg := app.Config.Get()
	initialCredID := ""
	if defCred, ok := app.DefaultCredential(); ok {
		cfg = defCred.ToAppConfig()
		initialCredID = defCred.ID
	}

	mode := core.NewSignal(cx, loginModeOAuth)
	selectedCredID := core.NewSignal(cx, initialCredID)
	brand := core.NewSignal(cx, cfg.EffectiveBrand())
	appID := core.NewSignal(cx, cfg.AppID)
	appSecret := core.NewSignal(cx, cfg.AppSecret)
	redirectURI := core.NewSignal(cx, cfg.RedirectURI)
	scopePreset := core.NewSignal(cx, "all")
	manualCode := core.NewSignal(cx, "")
	directToken := core.NewSignal(cx, "")
	directType := core.NewSignal(cx, models.TokenTypeUserAccess)
	directBrand := core.NewSignal(cx, cfg.EffectiveBrand())

	selectCredential := func(credID string) {
		selectedCredID.Set(credID)
		if credID == "__custom__" || credID == "" {
			brand.Set(models.BrandFeishu)
			appID.Set("")
			appSecret.Set("")
			redirectURI.Set("http://127.0.0.1:8989/callback")
			return
		}
		if c, ok := app.FindCredential(credID); ok {
			brand.Set(c.EffectiveBrand())
			appID.Set(c.AppID)
			appSecret.Set(c.AppSecret)
			if c.RedirectURI != "" {
				redirectURI.Set(c.RedirectURI)
			} else {
				redirectURI.Set("http://127.0.0.1:8989/callback")
			}
		}
	}

	activeCredID := func() string {
		id := selectedCredID.Get()
		if id == "__custom__" {
			return ""
		}
		return id
	}

	isManualCredential := func() bool {
		if len(app.Credentials.Get()) == 0 {
			return true
		}
		id := selectedCredID.Get()
		return id == "" || id == "__custom__"
	}

	credentialPicker := func() core.Node {
		return core.Show{
			When: func() bool { return len(app.Credentials.Get()) > 0 },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Gap: 6},
					Children: []core.Node{
						core.Text{Content: "选择应用凭证", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
						ui.Select[string]{
							Value:    selectedCredID.Get,
							OnChange: selectCredential,
							OptionsFunc: func() []ui.Option[string] {
								creds := app.Credentials.Get()
								opts := make([]ui.Option[string], 0, len(creds)+1)
								for _, c := range creds {
									label := fmt.Sprintf("[%s] %s", c.EffectiveBrand().DisplayName(), c.DisplayName())
									if c.IsDefault {
										label += " (默认)"
									}
									opts = append(opts, ui.Option[string]{Value: c.ID, Label: label})
								}
								opts = append(opts, ui.Option[string]{Value: "__custom__", Label: "手动输入新凭证"})
								return opts
							},
						},
					},
				}
			},
		}
	}

	buildCfg := func() models.AppConfig {
		scopes := models.DefaultScopesString()
		if scopePreset.Get() == "essential" {
			scopes = models.EssentialScopesString()
		}
		return models.AppConfig{
			Brand:       brand.Get(),
			AppID:       strings.TrimSpace(appID.Get()),
			AppSecret:   strings.TrimSpace(appSecret.Get()),
			RedirectURI: strings.TrimSpace(redirectURI.Get()),
			Scopes:      scopes,
			Port:        8989,
		}
	}

	brandPicker := func(target *core.Signal[models.LarkBrand]) core.Node {
		return core.View{
			Style: core.Style{Gap: 6},
			Children: []core.Node{
				core.Text{Content: "所属应用", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
				components.SegmentedTabs[models.LarkBrand]{
					Size:     ui.SizeSmall,
					Value:    target.Get,
					OnChange: target.Set,
					Options: []ui.Option[models.LarkBrand]{
						{Value: models.BrandFeishu, Label: "飞书"},
						{Value: models.BrandLark, Label: "Lark 海外版"},
					},
				},
			},
		}
	}

	manualCredentialFields := func() core.Node {
		return core.Show{
			When: isManualCredential,
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Gap: 12},
					Children: []core.Node{
						brandPicker(brand),
						labeledField(cx, "App ID", "cli_xxxxxxxxxx", false, false, appID),
						labeledField(cx, "App Secret", "应用密钥", true, false, appSecret),
					},
				}
			},
		}
	}

	credentialTransferBar := func() core.Node {
		return components.CredentialTransferBar(cx, components.CredentialTransferProps{
			Payload: func() models.SetupSharePayload {
				return models.SetupSharePayload{
					Brand:       brand.Get(),
					AppID:       appID.Get(),
					AppSecret:   appSecret.Get(),
					RedirectURI: redirectURI.Get(),
				}
			},
			OnImport: func(p models.SetupSharePayload) {
				selectedCredID.Set("__custom__")
				brand.Set(p.Brand)
				appID.Set(p.AppID)
				appSecret.Set(p.AppSecret)
				if p.RedirectURI != "" {
					redirectURI.Set(p.RedirectURI)
				}
			},
			OnNotify: func(title, message string, kind ui.ToastType) {
				app.Notify(title, message, kind)
			},
		})
	}

	settingsRouter := settings.NewRouter(cx)
	windowWidth := core.NewSignal(cx, core.Points(900))
	isCompact := func() bool { return isCompactWidth(windowWidth.Get()) }

	return core.View{
		Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
		StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Background()} },
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 && b.Size.Width != windowWidth.Get() {
				windowWidth.Set(b.Size.Width)
			}
		},
		Children: []core.Node{
			core.Stack{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.Screen{
						TestID:       "login-root-screen",
						HeaderHidden: true,
						StyleFunc:    func() core.Style { return core.Style{Background: app.Theme.Background()} },
						Children: []core.Node{
							ui.ScrollView{
								Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
								ContentStyle: core.Style{
									Padding:    core.Symmetric(32, 24),
									PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea},
									AlignItems: core.AlignCenter,
									Gap:        20,
								},
								Children: []core.Node{
									// Brand Header
									core.View{
										Style: core.Style{AlignItems: core.AlignCenter, Gap: 8, MaxWidth: core.Pt(460), Width: core.Pct(100)},
										Children: []core.Node{
											core.View{
												Style: core.Style{Direction: core.Row, Width: core.Pct(100), JustifyContent: core.JustifyEnd},
												Children: []core.Node{
													ui.Button{
														Text:    "网络与设置",
														Variant: ui.ButtonGhost,
														Size:    ui.SizeSmall,
														Icon:    lucide.Settings,
														TestID:  "btn-open-settings",
														OnPress: func() {
															log.Printf("[Larkite] LoginView settings button pressed")
															app.ShowSettings.Set(true)
														},
													},
												},
											},
											core.View{
												Style: core.Style{
													Width: core.Pt(52), Height: core.Pt(52), CornerRadius: 14,
													Background: app.Theme.Brand(),
													AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
												},
												Children: []core.Node{
													core.Icon{SVG: lucide.MessageSquare(), Style: core.Style{FontSize: 26, Color: app.Theme.OnBrand()}},
												},
											},
											core.Text{Content: "Larkite", Style: core.Style{FontSize: 26, FontWeight: core.FontWeightBold}},
											core.Text{
												Content: "跨平台极简飞书客户端 · 支持 OAuth / 自建应用 / Direct Token",
												Style:   core.Style{FontSize: 13, Color: colors.Muted(), TextAlign: core.TextAlignCenter},
											},
										},
									},

									// Main Auth Card
									core.View{
										Style: core.Style{
											MaxWidth: core.Pt(460), Width: core.Pct(100),
											BorderWidth: 1, CornerRadius: 14, Padding: core.All(20), Gap: 16,
										},
										StyleFunc: func() core.Style {
											return core.Style{Background: app.Theme.Surface(), BorderColor: app.Theme.Border()}
										},
										Children: []core.Node{
											components.SegmentedTabs[loginMode]{
												Value: mode.Get,
												OnChange: func(v loginMode) {
													app.AuthError.Set("")
													mode.Set(v)
												},
												Options: []ui.Option[loginMode]{
													{Value: loginModeOAuth, Label: "OAuth 授权"},
													{Value: loginModeTenant, Label: "自建应用"},
													{Value: loginModeDirect, Label: "Direct Token"},
												},
											},

											core.Show{
												When: func() bool { return mode.Get() != loginModeDirect },
												Then: func(cx *core.Scope) core.Node {
													return credentialTransferBar()
												},
											},

											// Mode-specific form
											core.Show{
												When: func() bool { return mode.Get() == loginModeOAuth },
												Then: func(cx *core.Scope) core.Node {
													return core.View{
														Style: core.Style{Gap: 12},
														Children: []core.Node{
															credentialPicker(),
															manualCredentialFields(),
															labeledField(cx, "Redirect URI", "http://127.0.0.1:8989/callback", false, true, redirectURI),
															core.View{
																Style: core.Style{Gap: 6},
																Children: []core.Node{
																	core.Text{Content: "权限范围 (Scopes)", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
																	components.SegmentedTabs[string]{
																		Size:     ui.SizeSmall,
																		Value:    scopePreset.Get,
																		OnChange: scopePreset.Set,
																		Options: []ui.Option[string]{
																			{Value: "all", Label: "推荐全能"},
																			{Value: "essential", Label: "纯 IM 极简"},
																		},
																	},
																},
															},
															core.View{
																Style: core.Style{Direction: core.Row, Gap: 8, Margin: core.Edges{Top: 4}},
																Children: []core.Node{
																	ui.Button{
																		Text:      "网页授权登录",
																		Variant:   ui.ButtonPrimary,
																		Flex:      1,
																		Busy:      app.IsAuthenticating.Get,
																		BusyLabel: "等待授权...",
																		TestID:    "btn-oauth-login",
																		OnPress: func() {
																			app.StartOAuthLoginWithCredential(buildCfg(), activeCredID())
																		},
																	},
																	ui.Button{
																		Text:     "设备码登录",
																		Variant:  ui.ButtonSecondary,
																		Disabled: app.IsAuthenticating.Get,
																		TestID:   "btn-device-login",
																		OnPress: func() {
																			app.StartDeviceFlowLoginWithCredential(buildCfg(), activeCredID())
																		},
																	},
																	core.Show{
																		When: app.IsAuthenticating.Get,
																		Then: func(cx *core.Scope) core.Node {
																			return ui.Button{
																				Text:    "取消",
																				Variant: ui.ButtonGhost,
																				OnPress: app.CancelOAuthLogin,
																			}
																		},
																	},
																},
															},
															// Manual callback fallback
															core.View{
																Style: core.Style{Gap: 6, Padding: core.Edges{Top: 8}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
																Children: []core.Node{
																	core.Text{Content: "手动粘贴回调 URL 或授权码 (可选)", Style: core.Style{FontSize: 11, Color: colors.Muted()}},
																	core.View{
																		Style: core.Style{Direction: core.Row, Gap: 8},
																		Children: []core.Node{
																			ui.Input{
																				Value:       manualCode.Get,
																				OnChange:    manualCode.Set,
																				Placeholder: "http://127.0.0.1:8989/callback?code=...",
																				Style:       core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
																			},
																			ui.Button{
																				Text:    "提交",
																				Variant: ui.ButtonSecondary,
																				OnPress: func() {
																					app.HandleAuthCodeWithCredential(manualCode.Get(), buildCfg(), activeCredID())
																				},
																			},
																		},
																	},
																},
															},
														},
													}
												},
											},

											core.Show{
												When: func() bool { return mode.Get() == loginModeTenant },
												Then: func(cx *core.Scope) core.Node {
													return core.View{
														Style: core.Style{Gap: 12},
														Children: []core.Node{
															credentialPicker(),
															manualCredentialFields(),
															ui.Button{
																Text:      "以自建应用身份连接",
																Variant:   ui.ButtonPrimary,
																Busy:      app.IsAuthenticating.Get,
																BusyLabel: "连接中...",
																Style:     core.Style{Width: core.Pct(100), Margin: core.Edges{Top: 4}},
																TestID:    "btn-tenant-login",
																OnPress: func() {
																	app.LoginWithAppCredentialsWithBrand(appID.Get(), appSecret.Get(), activeCredID(), brand.Get())
																},
															},
														},
													}
												},
											},

											core.Show{
												When: func() bool { return mode.Get() == loginModeDirect },
												Then: func(cx *core.Scope) core.Node {
													return core.View{
														Style: core.Style{Gap: 12},
														Children: []core.Node{
															brandPicker(directBrand),
															components.SegmentedTabs[models.TokenType]{
																Size:     ui.SizeSmall,
																Value:    directType.Get,
																OnChange: directType.Set,
																Options: []ui.Option[models.TokenType]{
																	{Value: models.TokenTypeUserAccess, Label: "User Token"},
																	{Value: models.TokenTypeTenantAccess, Label: "Tenant Token"},
																},
															},
															labeledField(cx, "Access Token", "u-xxxx / t-xxxx", true, false, directToken),
															ui.Button{
																Text:      "验证并登录",
																Variant:   ui.ButtonPrimary,
																Busy:      app.IsAuthenticating.Get,
																BusyLabel: "验证中...",
																Style:     core.Style{Width: core.Pct(100), Margin: core.Edges{Top: 4}},
																TestID:    "btn-direct-login",
																OnPress: func() {
																	app.LoginWithDirectTokenWithBrand(directToken.Get(), directType.Get(), directBrand.Get())
																},
															},
														},
													}
												},
											},

											// Status & Error Feedback
											core.Show{
												When: func() bool { return app.AuthStatusMessage.Get() != "" },
												Then: func(cx *core.Scope) core.Node {
													return core.Text{
														ContentFunc: app.AuthStatusMessage.Get,
														Style:       core.Style{FontSize: 12, Color: colors.Info()},
													}
												},
											},
											core.Show{
												When: func() bool { return app.AuthError.Get() != "" },
												Then: func(cx *core.Scope) core.Node {
													return core.View{
														Style: core.Style{
															Background: colors.Inset(), BorderColor: colors.Danger(), BorderWidth: 1,
															CornerRadius: 8, Padding: core.All(10),
														},
														Children: []core.Node{
															core.Text{
																ContentFunc: app.AuthError.Get,
																Style:       core.Style{FontSize: 12, Color: colors.Danger()},
															},
														},
													}
												},
											},
										},
									},

									// Saved Accounts Switcher
									core.Show{
										When: func() bool { return len(app.Accounts.Get()) > 0 },
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												Style: core.Style{MaxWidth: core.Pt(460), Width: core.Pct(100), Gap: 8},
												Children: []core.Node{
													core.View{
														Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
														Children: []core.Node{
															core.Text{Content: "已保存的账号", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
															core.Show{
																When: app.IsAddingAccount.Get,
																Then: func(cx *core.Scope) core.Node {
																	return ui.Button{
																		Text:    "返回当前会话",
																		Variant: ui.ButtonGhost,
																		Size:    ui.SizeSmall,
																		OnPress: func() { app.IsAddingAccount.Set(false) },
																	}
																},
															},
														},
													},
													core.Each(app.Accounts.Get, func(a models.AccountSession) string { return a.ID },
														func(cx *core.Scope, item func() models.AccountSession, _ func() int) core.Node {
															acc := item()
															return core.Dynamic(func(cx *core.Scope) core.Node {
																return ui.Button{
																	Variant: ui.ButtonSecondary,
																	Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
																	Text:    app.MaskPrivacyName(acc.DisplayName()) + " · " + acc.TokenType.DisplayName(),
																	OnPress: func() { app.SwitchAccount(item().ID) },
																}
															})
														},
													),
												},
											}
										},
									},
								},
							},
						},
					},
					core.Show{
						When: app.ShowSettings.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Screen{
								TestID:          "login-settings-screen",
								HeaderHidden:    true,
								StyleFunc:       func() core.Style { return core.Style{Background: app.Theme.Surface()} },
								NoPopOnBackFunc: settingsRouter.CanGoBack,
								NoPopOnSwipeFunc: func() bool {
									return (cx.Env().OS() == core.OSAndroid && !app.PredictiveBackEnabled()) || settingsRouter.CanGoBack()
								},
								OnBackPress: func() {
									if settingsRouter.CanGoBack() {
										cx.Post(settingsRouter.Pop)
									}
								},
								OnDismiss: func() {
									app.ShowSettings.Set(false)
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Direction:  core.Row,
											FlexGrow:   1,
											FlexShrink: core.Shrink(1),
											MinHeight:  core.Pt(0),
											PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea},
										},
										Children: []core.Node{
											core.View{
												Style: core.Style{
													Borders: core.Edges{Right: 1},
												},
												StyleFunc: func() core.Style {
													w := core.Points(280)
													if isCompact() {
														w = 160
													}
													return core.Style{
														Width:       core.Pt(w),
														Background:  app.Theme.Surface(),
														BorderColor: app.Theme.Line(),
													}
												},
												Children: []core.Node{
													core.View{
														Style: core.Style{
															Direction:  core.Row,
															AlignItems: core.AlignCenter,
															Height:     core.Pt(48),
															Padding:    core.Symmetric(0, 12),
														},
														Children: []core.Node{
															ui.Button{
																Text:    "返回登录",
																Icon:    lucide.ChevronLeft,
																Variant: ui.ButtonGhost,
																Size:    ui.SizeSmall,
																TestID:  "btn-settings-close",
																OnPress: func() { app.ShowSettings.Set(false) },
															},
														},
													},
													ui.ScrollView{
														Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
														Children: []core.Node{
															settings.Menu(cx, app, settingsRouter, func() { app.ShowSettings.Set(false) }),
														},
													},
												},
											},
											core.View{
												Style:     core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
												StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Surface()} },
												Children: []core.Node{
													settings.ContentPanel(cx, app, settingsRouter, func() { app.ShowSettings.Set(false) }),
												},
											},
										},
									},
								},
							}
						},
					},
				},
			},
		},
	}
}

func labeledField(cx *core.Scope, label, placeholder string, masked, readonly bool, sig *core.Signal[string]) core.Node {
	colors := ui.ColorsOf(cx)
	inputStyle := core.Style{Width: core.Pct(100)}
	if readonly {
		inputStyle.Color = colors.Muted()
	}
	return core.View{
		Style: core.Style{Gap: 4},
		Children: []core.Node{
			core.Text{Content: label, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
			ui.Input{
				Value:       sig.Get,
				OnChange:    sig.Set,
				Placeholder: placeholder,
				Masked:      masked,
				Readonly:    readonly,
				Style:       inputStyle,
			},
		},
	}
}
