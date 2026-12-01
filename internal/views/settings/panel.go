package settings

import (
	"runtime"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	viewcomp "github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings/account"
	"github.com/larkite/larkite/internal/views/settings/appearance"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/credentials"
	"github.com/larkite/larkite/internal/views/settings/datastorage"
	"github.com/larkite/larkite/internal/views/settings/developer"
	"github.com/larkite/larkite/internal/views/settings/general"
	"github.com/larkite/larkite/internal/views/settings/network"
	"github.com/larkite/larkite/internal/views/settings/notifications"
	"github.com/larkite/larkite/internal/views/settings/polling"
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
					When: router.CanShowBack,
					Then: func(cx *core.Scope) core.Node {
						return viewcomp.FloatingIconButton{
							Theme:    app.Theme,
							Glass:    app.LiquidGlassEnabled,
							Material: app.SurfaceMaterial,
							Icon:     assets.ChevronLeft,
							Label:    "返回",
							TestID:   "btn-settings-back",
							OnPress:  router.GoBack,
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
		Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
		Children: []core.Node{
			// Sticky Header Bar
			core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					bg := app.Theme.Surface()
					if app.SurfaceMaterial() != models.MaterialSolid {
						bg = app.Theme.GlassHeader()
					}
					topPad := core.Points(0)
					if router.IsCompact() && runtime.GOOS == "darwin" {
						topPad = max(0, ui.ShellHeaderHeight(cx)-8)
					}
					return core.Style{
						Background: bg,
						Padding:    core.Edges{Top: topPad},
						FlexShrink: core.NoShrink,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifySpaceBetween,
							Height:         core.Pt(56),
							Padding:        core.Symmetric(8, 16),
							Position:       core.Relative,
						},
						Children: headerChildren,
					},
				},
			},

			// Scrollable Settings Body
			ui.ScrollView{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Width:     core.Pct(100),
							MaxWidth:  core.Pt(680),
							AlignSelf: core.AlignCenter,
						},
						Children: []core.Node{
							core.Show{
								When: func() bool { return router.Current().Page == pageAccountHub },
								Then: func(cx *core.Scope) core.Node {
									return account.HubPage(cx, app, func() {
										router.Push(pageAccount, "账号管理", "")
									}, func() {
										router.Push(pageCredentials, "应用凭证", "")
									})
								},
							},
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
									}, func() {
										router.Push(pageNetwork, "网络与代理", "")
									}, func() {
										router.Push(pagePolling, "消息轮询与同步", "")
									}, func() {
										router.Push(pagePrivacy, "隐私模式", "")
									})
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageNotifications },
								Then: func(cx *core.Scope) core.Node {
									return notifications.Page(cx, app)
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageDataStorage },
								Then: func(cx *core.Scope) core.Node {
									return datastorage.Page(cx, app, func() {
										router.Push(pagePolling, "消息轮询与同步", "")
									})
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pagePolling },
								Then: func(cx *core.Scope) core.Node {
									return polling.Page(cx, app)
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageAppearance },
								Then: func(cx *core.Scope) core.Node {
									return appearance.Page(cx, app, func() {
										router.Push(pageAppearanceLayout, "布局", "")
									}, func() {
										router.Push(pageChatWallpaper, "聊天背景", "")
									})
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageAppearanceLayout },
								Then: func(cx *core.Scope) core.Node {
									return appearance.LayoutPage(cx, app)
								},
							},
							core.Show{
								When: func() bool { return router.Current().Page == pageChatWallpaper },
								Then: func(cx *core.Scope) core.Node {
									return appearance.WallpaperPage(cx, app, func() {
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
								When: func() bool { return router.Current().Page == pagePrivacy },
								Then: func(cx *core.Scope) core.Node {
									return general.PrivacyPage(cx, app)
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
			return app.MaskPrivacyName(sess.User.DisplayName())
		}
		if app.IsLoggedIn() {
			return app.MaskPrivacyName("飞书用户")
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
			Role:   core.RoleButton,
			TestID: "btn-settings-profile-card",
			OnMouseEnter: func(core.MouseEvent) {
				profileHovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				profileHovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				router.Select(pageAccount, "账号管理", "")
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(14, 14),
				Gap:            12,
			},
			StyleFunc: func() core.Style {
				bg := core.Transparent
				if profileHovered.Get() {
					bg = app.Theme.Hover()
				}
				if app.SidebarCollapsed.Get() {
					return core.Style{
						JustifyContent: core.JustifyCenter,
						Padding:        core.Symmetric(12, 0),
						Background:     bg,
					}
				}
				return core.Style{Background: bg}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, FlexShrink: core.Shrink(1)},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							return ui.Avatar{
								Name:  app.MaskPrivacyAvatarName(userName()),
								Image: app.PrivacyAvatarSource(userAvatar()),
								Size:  48,
								Style: core.Style{Overflow: core.Hidden},
							}
						}),
						core.Show{
							When: func() bool { return !app.SidebarCollapsed.Get() },
							Then: func(cx *core.Scope) core.Node {
								return core.View{
									Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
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
								}
							},
						},
					},
				},
				core.Show{
					When: func() bool { return !app.SidebarCollapsed.Get() },
					Then: func(cx *core.Scope) core.Node {
						return core.Icon{
							SVG:       lucide.ChevronRight(),
							Style:     core.Style{FontSize: 16},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
						}
					},
				},
			},
		},

		// Layered Category Navigation
		core.View{
			Style: core.Style{Padding: core.Symmetric(6, 0), Gap: 2},
			Children: []core.Node{
				components.SidebarNavRow(cx, app, assets.UsersFilled, "账号", nil, "nav-settings-account", func() bool {
					return !router.IsCompact() && router.IsCategory(pageAccountHub)
				}, func() {
					router.Select(pageAccountHub, "账号", "")
				}),
				components.SidebarNavRow(cx, app, assets.Gear, "通用设置", nil, "nav-settings-general", func() bool {
					return !router.IsCompact() && router.IsCategory(pageGeneral)
				}, func() {
					router.Select(pageGeneral, "通用设置", "")
				}),
				components.SidebarNavRow(cx, app, assets.Paintbrush, "外观主题", nil, "nav-settings-appearance", func() bool {
					return !router.IsCompact() && router.IsCategory(pageAppearance)
				}, func() {
					router.Select(pageAppearance, "外观主题", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Bell, "通知与声音", nil, "nav-settings-notifications", func() bool {
					return !router.IsCompact() && router.IsCategory(pageNotifications)
				}, func() {
					router.Select(pageNotifications, "通知与声音", "")
				}),
				components.SidebarNavRow(cx, app, lucide.Database, "数据管理", nil, "nav-settings-data-storage", func() bool {
					return !router.IsCompact() && router.IsCategory(pageDataStorage)
				}, func() {
					router.Select(pageDataStorage, "数据管理", "")
				}),
				components.SidebarNavRow(cx, app, assets.Code, "开发者模式", nil, "nav-settings-developer", func() bool {
					return !router.IsCompact() && router.IsCategory(pageDeveloper)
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

	return core.View{
		Children: children,
	}
}
