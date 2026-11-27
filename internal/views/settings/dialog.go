package settings

import (
	"fmt"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/account"
	"github.com/larkite/larkite/internal/views/settings/appearance"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/credentials"
	"github.com/larkite/larkite/internal/views/settings/developer"
	"github.com/larkite/larkite/internal/views/settings/network"
	"github.com/larkite/larkite/internal/views/settings/powersaving"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Dialog renders the Telegram-style layered Settings modal dialog.
func Dialog(cx *core.Scope, app *state.AppState) core.Node {
	router := NewRouter(cx)

	closeDialog := func() {
		app.ShowSettings.Set(false)
	}

	return ui.Dialog{
		Open: app.ShowSettings.Get,
		OnOpenChange: func(open bool, _ base.Reason) {
			app.ShowSettings.Set(open)
		},
		OnClose: func() {
			router.Reset()
		},
		Bare:   true,
		Label:  "设置",
		TestID: "settings-dialog",
		Style: core.Style{
			Width:           core.Pt(420),
			MaxWidth:        core.Pct(92),
			Height:          core.Pt(560),
			MaxHeight:       core.Pct(85),
			CornerRadius:    12,
			Borders:         core.All(1),
			BackdropFilters: []core.Filter{core.Blur(24)},
			GlassEffect:     core.GlassRegular,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background:  ui.Alpha(app.Theme.Surface(), 0.78),
				BorderColor: app.Theme.Border(),
			}
		},
		Children: []core.Node{
			// Sticky Header Bar
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(12, 16),
					Borders:        core.Edges{Bottom: 1},
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background:  ui.Alpha(app.Theme.Surface(), 0.65),
						BorderColor: app.Theme.Line(),
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							core.Show{
								When: router.CanGoBack,
								Then: func(cx *core.Scope) core.Node {
									return ui.IconButton{
										Icon:    lucide.ArrowLeft,
										Label:   "返回",
										Variant: ui.IconButtonGhost,
										Size:    28,
										TestID:  "btn-settings-back",
										OnPress: router.Pop,
									}
								},
							},
							core.Text{
								ContentFunc: func() string { return router.Current().Title },
								TestID:      "settings-dialog-title",
								Style:       core.Style{FontSize: 16, FontWeight: core.FontWeightSemibold},
								StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
						},
					},
					ui.IconButton{
						Icon:    lucide.X,
						Label:   "关闭",
						Variant: ui.IconButtonGhost,
						Size:    28,
						TestID:  "btn-settings-close",
						OnPress: closeDialog,
					},
				},
			},

			// Layered Scrollable Body
			ui.ScrollView{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1},
				Children: []core.Node{
					core.Show{
						When: func() bool { return router.Current().Page == pageRoot },
						Then: func(cx *core.Scope) core.Node {
							return rootMenu(cx, app, router, closeDialog)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageAccount },
						Then: func(cx *core.Scope) core.Node {
							return account.Page(cx, app, closeDialog)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageAppearance },
						Then: func(cx *core.Scope) core.Node {
							return appearance.Page(cx, app, func() {
								router.Push(pageWallpaperGallery, "选择背景", "")
							})
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageWallpaperGallery },
						Then: func(cx *core.Scope) core.Node {
							return appearance.GalleryPage(cx, app, router.Pop)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pagePowerSaving },
						Then: func(cx *core.Scope) core.Node {
							return powersaving.Page(cx, app)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageNetwork },
						Then: func(cx *core.Scope) core.Node {
							return network.Page(cx, app)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageCredentials },
						Then: func(cx *core.Scope) core.Node {
							return credentials.ListPage(
								cx,
								app,
								func() { router.Push(pageCredentialEdit, "新增应用凭证", "") },
								func(c models.AppCredential) { router.Push(pageCredentialEdit, "编辑应用凭证", c.ID) },
								func(credID string) { router.Push(pageCredentialDelete, "无法直接删除已绑定的凭证", credID) },
							)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageCredentialEdit },
						Then: func(cx *core.Scope) core.Node {
							return credentials.EditPage(cx, app, router.Current().Param, router.Pop)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageCredentialDelete },
						Then: func(cx *core.Scope) core.Node {
							return credentials.DeleteConfirmPage(cx, app, router.Current().Param, router.Pop)
						},
					},
					core.Show{
						When: func() bool { return router.Current().Page == pageDeveloper },
						Then: func(cx *core.Scope) core.Node {
							return developer.Page(cx, app)
						},
					},
				},
			},
		},
	}
}

func rootMenu(cx *core.Scope, app *state.AppState, router *Router, onClose func()) core.Node {
	userName := func() string {
		if sess := app.Session.Get(); sess != nil && sess.User != nil {
			return sess.User.DisplayName()
		}
		if app.IsLoggedIn() {
			return "飞书用户"
		}
		return "未登录飞书账号"
	}

	userSub := func() string {
		if sess := app.Session.Get(); sess != nil && sess.AccessToken != "" {
			return sess.TokenType.DisplayName()
		}
		return "点击管理账号或登录凭证"
	}

	userAvatar := func() string {
		if sess := app.Session.Get(); sess != nil && sess.User != nil {
			return sess.User.BestAvatarURL()
		}
		return ""
	}

	profileHovered := core.NewSignal(cx, false)

	return core.View{
		Children: []core.Node{
			// Telegram-style Profile Header Card
			core.View{
				Role: core.RoleButton,
				OnMouseEnter: func(core.MouseEvent) {
					profileHovered.Set(true)
				},
				OnMouseLeave: func(core.MouseEvent) {
					profileHovered.Set(false)
				},
				OnPress: func(core.PressEvent) {
					router.Push(pageAccount, "账号与多账号", "")
				},
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(16, 18),
					Gap:            14,
				},
				StyleFunc: func() core.Style {
					if profileHovered.Get() {
						return core.Style{Background: app.Theme.Hover()}
					}
					return core.Style{}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 14, FlexShrink: 1},
						Children: []core.Node{
							ui.Avatar{
								Name:  userName(),
								Image: components.AvatarSource(userAvatar()),
								Size:  54,
							},
							core.View{
								Style: core.Style{Gap: 3, FlexShrink: 1},
								Children: []core.Node{
									core.Text{
										ContentFunc: userName,
										MaxLines:    1,
										Style:       core.Style{FontSize: 16, FontWeight: core.FontWeightSemibold},
										StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
									},
									core.Text{
										ContentFunc: userSub,
										MaxLines:    1,
										Style:       core.Style{FontSize: 12},
										StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Muted()} },
									},
								},
							},
						},
					},
					core.Icon{
						SVG:       lucide.ChevronRight(),
						Style:     core.Style{FontSize: 16},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
					},
				},
			},

			components.SectionDivider(app),

			// Layered Category Navigation
			core.View{
				Style: core.Style{Padding: core.Symmetric(4, 0)},
				Children: []core.Node{
					components.NavRow(cx, app, lucide.Users, "账号与多账号", func() string {
						n := len(app.Accounts.Get())
						if n == 0 {
							return "未登录"
						}
						return fmt.Sprintf("%d 个账号", n)
					}, "nav-settings-account", func() {
						router.Push(pageAccount, "账号与多账号", "")
					}),
					components.NavRow(cx, app, lucide.Palette, "外观主题", func() string {
						return appearance.Label(app.ThemeMode.Get())
					}, "nav-settings-appearance", func() {
						router.Push(pageAppearance, "外观主题", "")
					}),
					components.NavRow(cx, app, lucide.BatteryCharging, "电池与动画", func() string {
						return powersaving.Summary(app.PowerSavingConfig.Get())
					}, "nav-settings-power-saving", func() {
						router.Push(pagePowerSaving, "电池与动画", "")
					}),
					components.NavRow(cx, app, lucide.Globe, "网络与代理", func() string {
						return network.Label(app.NetworkConfig.Get().ProxyMode)
					}, "nav-settings-network", func() {
						router.Push(pageNetwork, "网络与代理", "")
					}),
					components.NavRow(cx, app, lucide.KeyRound, "应用凭证", func() string {
						return credentials.Summary(app.Credentials.Get())
					}, "nav-settings-credentials", func() {
						router.Push(pageCredentials, "应用凭证", "")
					}),
					components.NavRow(cx, app, lucide.Terminal, "开发者模式", func() string {
						return developer.Summary(app.DeveloperConfig.Get())
					}, "nav-settings-developer", func() {
						router.Push(pageDeveloper, "开发者模式", "")
					}),
				},
			},

			components.SectionDivider(app),

			// Quick Dark Mode Switch (like Telegram's quick toggle)
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(11, 18),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 14},
						Children: []core.Node{
							core.Icon{
								SVG:       lucide.Moon(),
								Style:     core.Style{FontSize: 18},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							core.Text{
								Content:   "深色模式",
								Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
						},
					},
					ui.Switch{
						Checked: app.IsDark,
						Size:    ui.SizeSmall,
						Variant: ui.SwitchSystem,
						Label:   "深色模式",
						OnChange: func(on bool) {
							if on {
								app.ApplyTheme(services.ThemeDark)
							} else {
								app.ApplyTheme(services.ThemeLight)
							}
						},
					},
				},
			},

			// Logout Action when logged in
			core.Show{
				When: app.IsLoggedIn,
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Children: []core.Node{
							components.SectionDivider(app),
							core.View{
								Style: core.Style{Padding: core.Symmetric(4, 0)},
								Children: []core.Node{
									components.ActionRow(cx, app, lucide.LogOut, "退出当前账号", app.Theme.Danger, "btn-settings-logout", func() {
										onClose()
										app.LogoutCurrentAccount()
									}),
								},
							},
						},
					}
				},
			},
		},
	}
}
