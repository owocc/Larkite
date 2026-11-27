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
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// ContentPanel renders the right-hand Settings detail panel with a sticky header
// and scrollable route body.
func ContentPanel(cx *core.Scope, app *state.AppState, router *Router, onClose func(), headerRight ...core.Node) core.Node {
	leftHeaderChildren := []core.Node{
		core.Show{
			When: router.CanGoBack,
			Then: func(cx *core.Scope) core.Node {
				return ui.IconButton{
					Icon:    lucide.ChevronLeft,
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
			Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
			StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
		},
	}

	headerChildren := []core.Node{
		core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
			Children: leftHeaderChildren,
		},
	}
	if len(headerRight) > 0 {
		headerChildren = append(headerChildren, core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
			Children: headerRight,
		})
	}

	return core.View{
		TestID: "settings-right-panel",
		Style:  core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
		Children: []core.Node{
			// Sticky Header Bar
			core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Height:         core.Pt(48),
					Padding:        core.Symmetric(0, 18),
					FlexShrink:     0,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background: app.Theme.GlassHeader(),
					}
				},
				Children: headerChildren,
			},

			// Scrollable Settings Body
			ui.ScrollView{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:     core.Pct(100),
							MaxWidth:  core.Pt(680),
							AlignSelf: core.AlignCenter,
						},
						Children: []core.Node{
							core.Show{
								When: func() bool { return router.Current().Page == pageAccount },
								Then: func(cx *core.Scope) core.Node {
									return account.Page(cx, app, onClose)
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
			},
		},
	}
}

// Menu renders the Telegram-style Settings navigation list for the left sidebar ("我的" / Settings).
func Menu(cx *core.Scope, app *state.AppState, router *Router, onClose func(), quickActions ...core.Node) core.Node {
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

	children := []core.Node{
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
				router.Select(pageAccount, "账号与多账号", "")
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(14, 14),
				Gap:            12,
			},
			StyleFunc: func() core.Style {
				if profileHovered.Get() {
					return core.Style{Background: app.Theme.Hover()}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: 1},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							return ui.Avatar{
								Name:  userName(),
								Image: components.AvatarSource(userAvatar()),
								Size:  48,
							}
						}),
						core.View{
							Style: core.Style{Gap: 2, FlexShrink: 1},
							Children: []core.Node{
								core.Text{
									ContentFunc: userName,
									MaxLines:    1,
									Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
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

		// Layered Category Navigation
		core.View{
			Style: core.Style{Padding: core.Symmetric(6, 0), Gap: 2},
			Children: []core.Node{
				components.SidebarNavRow(cx, app, lucide.Users, "账号与多账号", func() string {
					n := len(app.Accounts.Get())
					if n == 0 {
						return "未登录"
					}
					return fmt.Sprintf("%d 个账号", n)
				}, "nav-settings-account", func() bool {
					return router.IsCategory(pageAccount)
				}, func() {
					router.Select(pageAccount, "账号与多账号", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Palette, "外观主题", func() string {
					return appearance.Label(app.ThemeMode.Get())
				}, "nav-settings-appearance", func() bool {
					return router.IsCategory(pageAppearance)
				}, func() {
					router.Select(pageAppearance, "外观主题", "")
				}),
				components.SidebarNavRow(cx, app, lucide.BatteryCharging, "电池与动画", func() string {
					return powersaving.Summary(app.PowerSavingConfig.Get())
				}, "nav-settings-power-saving", func() bool {
					return router.IsCategory(pagePowerSaving)
				}, func() {
					router.Select(pagePowerSaving, "电池与动画", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Globe, "网络与代理", func() string {
					return network.Label(app.NetworkConfig.Get().ProxyMode)
				}, "nav-settings-network", func() bool {
					return router.IsCategory(pageNetwork)
				}, func() {
					router.Select(pageNetwork, "网络与代理", "")
				}),
				components.SidebarNavRow(cx, app, lucide.KeyRound, "应用凭证", func() string {
					return credentials.Summary(app.Credentials.Get())
				}, "nav-settings-credentials", func() bool {
					return router.IsCategory(pageCredentials)
				}, func() {
					router.Select(pageCredentials, "应用凭证", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Terminal, "开发者模式", func() string {
					return developer.Summary(app.DeveloperConfig.Get())
				}, "nav-settings-developer", func() bool {
					return router.IsCategory(pageDeveloper)
				}, func() {
					router.Select(pageDeveloper, "开发者模式", "")
				}),
			},
		},

		// Quick Dark Mode Switch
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
	}

	if len(quickActions) > 0 {
		children = append(children, core.View{
			Style:    core.Style{Padding: core.Symmetric(4, 0)},
			Children: quickActions,
		})
	}

	children = append(children, core.Show{
		When: app.IsLoggedIn,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{Padding: core.Symmetric(4, 0)},
				Children: []core.Node{
					components.ActionRow(cx, app, lucide.LogOut, "退出当前账号", app.Theme.Danger, "btn-settings-logout", func() {
						if onClose != nil {
							onClose()
						}
						app.LogoutCurrentAccount()
					}),
				},
			}
		},
	})

	return core.View{
		Children: children,
	}
}
