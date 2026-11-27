package settings

import (
	"runtime"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/account"
	"github.com/larkite/larkite/internal/views/settings/appearance"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/credentials"
	"github.com/larkite/larkite/internal/views/settings/developer"
	"github.com/larkite/larkite/internal/views/settings/general"
	"github.com/larkite/larkite/internal/views/settings/network"
	"github.com/larkite/larkite/internal/views/settings/powersaving"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// ContentPanel renders the right-hand Settings detail panel with a sticky header
// and scrollable route body.
func ContentPanel(cx *core.Scope, app *state.AppState, router *Router, onClose func(), headerRight ...core.Node) core.Node {
	headerChildren := []core.Node{
		core.View{
			Style: core.Style{
				Position:       core.Absolute,
				Left:           core.Pt(0),
				Right:          core.Pt(0),
				Top:            core.Pt(0),
				Bottom:         core.Pt(0),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				PointerEvents:  core.PointerEventsNone,
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return router.Current().Title },
					TestID:      "settings-dialog-title",
					Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
					StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
				},
			},
		},
		core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
			Children: []core.Node{
				core.Show{
					When: router.CanGoBack,
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							StyleFunc: func() core.Style {
								style := core.Style{
									Width:           core.Pt(40),
									Height:          core.Pt(40),
									CornerRadius:    999,
									AlignItems:      core.AlignCenter,
									JustifyContent:  core.JustifyCenter,
									BackdropFilters: []core.Filter{core.Blur(16)},
									Shadows: []core.BoxShadow{
										{Offset: core.Point{Y: 2}, Blur: 10, Color: app.Theme.ShadowSubtle()},
									},
								}
								if runtime.GOOS == "darwin" {
									style.GlassEffect = core.GlassRegular
								} else {
									style.Background = app.Theme.GlassHeader()
								}
								return style
							},
							Children: []core.Node{
								ui.Button{
									Icon:     lucide.ChevronLeft,
									IconSize: 20,
									Label:    "返回",
									Variant:  ui.ButtonGhost,
									Size:     ui.SizeSmall,
									Style:    core.Style{Width: core.Pt(40), Height: core.Pt(40), Padding: core.All(0), CornerRadius: 999},
									TestID:   "btn-settings-back",
									OnPress:  router.Pop,
								},
							},
						}
					},
				},
			},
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
					Height:         core.Pt(56),
					Padding:        core.Symmetric(8, 16),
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
								When: func() bool { return router.Current().Page == pageGeneral },
								Then: func(cx *core.Scope) core.Node {
									return general.Page(cx, app, func() {
										router.Push(pagePowerSaving, "电池与动画", "")
									})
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
									return developer.Page(cx, app, func() {
										router.Push(pageDeveloperOpenAPI, "OpenAPI 调试台", "")
									})
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageDeveloperOpenAPI },
								Then: func(cx *core.Scope) core.Node {
									return developer.OpenAPIPage(cx, app)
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
				components.SidebarNavRow(cx, app, lucide.Users, "账号与多账号", nil, "nav-settings-account", func() bool {
					return router.IsCategory(pageAccount)
				}, func() {
					router.Select(pageAccount, "账号与多账号", "")
				}),
				components.SidebarNavRow(cx, app, assets.Gear, "通用设置", nil, "nav-settings-general", func() bool {
					return router.IsCategory(pageGeneral)
				}, func() {
					router.Select(pageGeneral, "通用设置", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Palette, "外观主题", nil, "nav-settings-appearance", func() bool {
					return router.IsCategory(pageAppearance)
				}, func() {
					router.Select(pageAppearance, "外观主题", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Globe, "网络与代理", nil, "nav-settings-network", func() bool {
					return router.IsCategory(pageNetwork)
				}, func() {
					router.Select(pageNetwork, "网络与代理", "")
				}),
				components.SidebarNavRow(cx, app, lucide.KeyRound, "应用凭证", nil, "nav-settings-credentials", func() bool {
					return router.IsCategory(pageCredentials)
				}, func() {
					router.Select(pageCredentials, "应用凭证", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Terminal, "开发者模式", nil, "nav-settings-developer", func() bool {
					return router.IsCategory(pageDeveloper)
				}, func() {
					router.Select(pageDeveloper, "开发者模式", "")
				}),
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
