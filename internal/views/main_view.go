package views

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings"
	"github.com/larkite/larkite/internal/views/settings/appearance"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type sidebarTab string

const (
	sidebarTabAll      sidebarTab = "all"
	sidebarTabContacts sidebarTab = "contacts"
	sidebarTabGroups   sidebarTab = "groups"
	sidebarTabMe       sidebarTab = "me"
)

const scrollButtonThreshold = 200

func floatingScrollButton(
	app *state.AppState,
	visible func() bool,
	animate func() bool,
	icon func() *core.SVG,
	label, testID string,
	onPress func(),
) core.Node {
	return floatingScrollButtonAt(app, visible, animate, icon, label, testID, 14, onPress)
}

func floatingScrollButtonAt(
	app *state.AppState,
	visible func() bool,
	animate func() bool,
	icon func() *core.SVG,
	label, testID string,
	bottom core.Points,
	onPress func(),
) core.Node {
	return core.Show{
		When: visible,
		Then: func(cx *core.Scope) core.Node {
			style := core.Style{
				Position: core.Absolute,
				Bottom:   core.Pt(bottom),
				Right:    core.Pt(14),
				ZIndex:   5,
			}
			if animate != nil && animate() {
				progress := core.NewAnimatedValue(cx, 0)
				run := cx.StartAnimation(
					core.Spring(progress, 1, core.SpringConfig{
						Stiffness: 340,
						Damping:   26,
						Mass:      1,
					}),
					nil,
				)
				cx.Cleanup(func() {
					if run != nil {
						run.Stop()
					}
				})
				style.Animated = &core.AnimatedStyle{
					Opacity: core.Interpolate(progress, core.Interpolation{
						Input:       []float64{0, 1},
						Output:      []float64{0, 1},
						Extrapolate: core.ExtrapolateClamp,
					}),
					TranslateY: core.Interpolate(progress, core.Interpolation{
						Input:       []float64{0, 1},
						Output:      []float64{28, 0},
						Extrapolate: core.ExtrapolateClamp,
					}),
					Scale: core.Interpolate(progress, core.Interpolation{
						Input:       []float64{0, 1},
						Output:      []float64{0.85, 1},
						Extrapolate: core.ExtrapolateClamp,
					}),
				}
			}

			tColors := theme.Of(cx)
			var glassFn func() bool
			var materialFn func() models.SurfaceMaterial
			if app != nil {
				tColors = app.Theme
				glassFn = app.LiquidGlassEnabled
				materialFn = app.SurfaceMaterial
			} else {
				glassFn = func() bool { return false }
				materialFn = func() models.SurfaceMaterial { return models.MaterialSolid }
			}
			sizes := components.SizeConfigFor(cx.Env())

			return core.View{
				Style: style,
				Children: []core.Node{
					components.FloatingIconButton{
						Theme:    tColors,
						Glass:    glassFn,
						Material: materialFn,
						Icon:     icon,
						IconSize: sizes.ToolbarButtonIconSize,
						Size:     sizes.FloatingButtonSize,
						Label:    label,
						TestID:   testID,
						PillID:   testID + "-pill",
						OnPress:  onPress,
					},
				},
			}
		},
	}
}

// compactLayoutBreakpoint mirrors Telegram macOS's singleColumnThreshold (650pt):
// below this width the workspace collapses from master-detail into a single panel.
const compactLayoutBreakpoint core.Points = 650

func isCompactWidth(w core.Points) bool {
	return w > 0 && w < compactLayoutBreakpoint
}

// MainView renders the primary master-detail Larkite workspace using ui.SidebarShell.
func MainView(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	addChatInput := core.NewSignal(cx, "")
	addChatError := core.NewSignal(cx, "")
	isOpeningChat := core.NewSignal(cx, false)
	meTabOpen := core.NewSignal(cx, false)
	meDetailOpen := core.NewSignal(cx, false)
	windowWidth := core.NewSignal(cx, core.Points(900))
	isCompact := func() bool { return isCompactWidth(windowWidth.Get()) }
	settingsRouter := settings.NewRouter(cx)
	settingsRouter.SetOnSelect(func() {
		meDetailOpen.Set(true)
	})
	settingsRouter.SetCompactBack(isCompact, func() {
		meDetailOpen.Set(false)
	})
	var chatScrollRef core.Ref
	showChatScrollTop := core.NewSignal(cx, false)
	var insertEmoji func(string)

	currentUserName := func() string {
		if sess := app.Session.Get(); sess != nil && sess.User != nil {
			return sess.User.DisplayName()
		}
		return "飞书用户"
	}
	currentUserAvatar := func() string {
		if sess := app.Session.Get(); sess != nil && sess.User != nil {
			return sess.User.BestAvatarURL()
		}
		return ""
	}
	currentUserID := func() string {
		if sess := app.Session.Get(); sess != nil && sess.User != nil {
			return sess.User.OpenID
		}
		return ""
	}

	activeSidebarTab := func() sidebarTab {
		if meTabOpen.Get() {
			return sidebarTabMe
		}
		switch app.FilterMode.Get() {
		case models.ChatFilterP2P:
			return sidebarTabContacts
		case models.ChatFilterGroup:
			return sidebarTabGroups
		default:
			return sidebarTabAll
		}
	}
	activeSidebarTitle := func() string {
		switch activeSidebarTab() {
		case sidebarTabContacts:
			return "联系人"
		case sidebarTabGroups:
			return "群聊"
		case sidebarTabMe:
			return "我的"
		default:
			return "全部"
		}
	}
	onSelectSidebarTab := func(tab sidebarTab) {
		switch tab {
		case sidebarTabMe:
			meTabOpen.Set(true)
			meDetailOpen.Set(false)
		case sidebarTabContacts:
			meTabOpen.Set(false)
			meDetailOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterP2P)
		case sidebarTabGroups:
			meTabOpen.Set(false)
			meDetailOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterGroup)
		default:
			meTabOpen.Set(false)
			meDetailOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterAll)
		}
	}

	sidebarNodes := []core.Node{
		core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), ZIndex: 1},
			Children: []core.Node{
				core.Show{
					When: func() bool { return !meTabOpen.Get() },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
							Children: []core.Node{
								// Search header (hidden in icon-only collapsed mode)
								core.Show{
									When: func() bool { return !app.SidebarCollapsed.Get() },
									Then: func(cx *core.Scope) core.Node {
										return core.View{
											Style: core.Style{
												Padding: core.Edges{Top: 2, Left: 10, Right: 10, Bottom: 8},
												Gap:     8,
											},
											Children: []core.Node{
												searchInput{
													Value:       app.SearchQuery.Get,
													OnChange:    app.SearchQuery.Set,
													Placeholder: "搜索群名称、描述或 Chat ID...",
													TestID:      "sidebar-search-input",
													Style:       core.Style{Width: core.Pct(100)},
												},
											},
										}
									},
								},
								// Chat List
								core.Show{
									When: func() bool { return app.IsLoadingChat.Get() && len(app.Chats.Get()) == 0 },
									Then: func(cx *core.Scope) core.Node {
										return core.View{
											Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 10, Padding: core.Edges{Bottom: 68}},
											Children: []core.Node{
												ui.Spinner{Label: "正在加载会话..."},
												core.Text{Content: "正在加载会话列表...", Style: core.Style{FontSize: 12, Color: colors.Muted()}},
											},
										}
									},
									Else: func(cx *core.Scope) core.Node {
										return core.Show{
											When: func() bool { return app.ChatError.Get() != "" && len(app.Chats.Get()) == 0 },
											Then: func(cx *core.Scope) core.Node {
												return core.View{
													Style: core.Style{Padding: core.All(16), Gap: 10, AlignItems: core.AlignCenter},
													Children: []core.Node{
														core.Text{ContentFunc: app.ChatError.Get, Style: core.Style{FontSize: 12, Color: colors.Danger(), TextAlign: core.TextAlignCenter}},
														ui.Button{Text: "重试", Variant: ui.ButtonSecondary, Size: ui.SizeSmall, OnPress: func() { app.LoadChats(true) }},
													},
												}
											},
											Else: func(cx *core.Scope) core.Node {
												return core.View{
													Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
													Children: []core.Node{
														ui.ScrollView{
															Ref:          &chatScrollRef,
															Style:        core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
															ContentStyle: core.Style{Gap: 2, Padding: core.Edges{Top: 4, Left: 8, Right: 8, Bottom: 68}},
															OnScroll: func(ev core.ScrollEvent) {
																if !ev.Stale {
																	showChatScrollTop.Set(ev.Offset.Y > scrollButtonThreshold)
																}
															},
															Children: []core.Node{
																core.Show{
																	When: func() bool { return len(app.FilteredChats()) == 0 },
																	Then: func(cx *core.Scope) core.Node {
																		return core.View{
																			Style: core.Style{Padding: core.All(24), AlignItems: core.AlignCenter},
																			Children: []core.Node{
																				core.Text{Content: "暂无匹配的会话", Style: core.Style{FontSize: 13, Color: colors.Muted()}},
																			},
																		}
																	},
																},
																core.Each(app.FilteredChats, func(c models.ChatItem) string { return c.ChatID },
																	func(cx *core.Scope, item func() models.ChatItem, _ func() int) core.Node {
																		return chatRow(cx, app, item, currentUserName, currentUserID, isCompact)
																	},
																),
																core.Show{
																	When: app.HasMoreChats.Get,
																	Then: func(cx *core.Scope) core.Node {
																		return ui.Button{
																			Text:    "加载更多会话",
																			Variant: ui.ButtonGhost,
																			Size:    ui.SizeSmall,
																			Busy:    app.IsLoadingChat.Get,
																			Style:   core.Style{Width: core.Pct(100), Margin: core.Edges{Top: 4}},
																			OnPress: func() { app.LoadChats(false) },
																		}
																	},
																},
															},
														},
														floatingScrollButtonAt(
															app,
															showChatScrollTop.Get,
															app.InterfaceAnimationsEnabled,
															lucide.ChevronUp,
															"滚动到顶部",
															"btn-chat-list-scroll-top",
															72,
															func() {
																chatScrollRef.ScrollTo(core.Point{X: 0, Y: 0}, app.InterfaceAnimationsEnabled())
															},
														),
													},
												}
											},
										}
									},
								},
							},
						}
					},
					Else: func(cx *core.Scope) core.Node {
						return sidebarMeView(cx, app, settingsRouter)
					},
				},
			},
		},
	}

	headerNodes := []core.Node{
		core.Show{
			When: func() bool { return app.SelectedChat.Get() != nil },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						FlexShrink: core.Shrink(1),
						MinWidth:   core.Pt(0),
						Gap:        8,
					},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							c := app.SelectedChat.Get()
							if c == nil {
								return nil
							}
							avatarSize := max(28, components.SizeConfigFor(cx.Env()).HeaderPillHeight-8)
							return ui.Avatar{
								Name:   app.MaskPrivacyAvatarName(c.DisplayName(currentUserName(), currentUserID())),
								Image:  app.PrivacyAvatarSource(c.Avatar),
								Size:   avatarSize,
								TestID: "chat-header-avatar",
								Style:  core.Style{Overflow: core.Hidden, FlexShrink: core.NoShrink},
							}
						}),
						core.View{
							Style: core.Style{
								FlexShrink: core.Shrink(1),
								MinWidth:   core.Pt(0),
								Gap:        1,
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if c := app.SelectedChat.Get(); c != nil {
											return app.MaskPrivacyName(c.DisplayName(currentUserName(), currentUserID()))
										}
										return "Larkite"
									},
									MaxLines: 1,
									Style:    core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
								},
								core.Text{
									ContentFunc: func() string {
										c := app.SelectedChat.Get()
										if c == nil {
											return ""
										}
										if total := app.ChatMemberTotal.Get(); total > 0 && !c.IsP2P() {
											return fmt.Sprintf("%d 位成员", total)
										}
										return c.ModeDescription()
									},
									MaxLines:  1,
									Style:     core.Style{FontSize: 10},
									StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
								},
							},
						},
						core.Show{
							When: func() bool {
								c := app.SelectedChat.Get()
								return c != nil && c.External
							},
							Then: func(cx *core.Scope) core.Node {
								return ui.Badge{Text: "外部", Variant: ui.BadgeWarn}
							},
						},
					},
				}
			},
			Else: func(cx *core.Scope) core.Node {
				return core.Text{Content: "Larkite", Style: core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold}}
			},
		},
	}

	moreMenuOpen := core.NewSignal(cx, false)
	toggleRightPanel := func() {
		open := !app.ShowInspector.Get()
		if !open && app.RightPanelMode.Get() == "emoji" {
			app.RightPanelMode.Set("inspector")
			app.ShowInspector.Set(true)
			return
		}
		if open {
			app.RightPanelMode.Set("inspector")
		}
		app.ShowInspector.Set(open)
	}
	openChatDetail := func() {
		if app.SelectedChat.Get() == nil {
			return
		}
		app.RightPanelMode.Set("inspector")
		app.ShowInspector.Set(true)
	}
	var moreBtnRef core.Ref
	var moreClickPos core.Point
	hasMoreClickPos := false
	showNativeMoreMenu := func() {
		items := []desktop.MenuItem{
			{
				Label:   "查看详情",
				Icon:    core.MenuIcon{SVG: assets.UserID(), Template: true},
				Checked: app.ShowInspector.Get() && app.RightPanelMode.Get() == "inspector",
				OnSelect: func() {
					toggleRightPanel()
				},
			},
		}
		if c := app.SelectedChat.Get(); c != nil {
			chatID := c.ChatID
			items = append(items, desktop.MenuItem{
				Label: "刷新消息",
				Icon:  core.MenuIcon{SVG: lucide.RefreshCw(), Template: true},
				OnSelect: func() {
					app.LoadMessages(chatID, true)
				},
			})
		}
		if hasMoreClickPos {
			at := moreClickPos
			hasMoreClickPos = false
			desktop.PopupMenu(cx, items, at, nil)
			return
		}
		moreBtnRef.Measure(func(_, page core.Bounds, ok bool) {
			at := core.Point{}
			if ok {
				at = core.Point{X: page.Origin.X, Y: page.Origin.Y + page.Size.Height + 4}
			}
			desktop.PopupMenu(cx, items, at, nil)
		})
	}
	actionsNodes := []core.Node{
		core.Show{
			When: func() bool { return app.SelectedChat.Get() != nil },
			Then: func(cx *core.Scope) core.Node {
				return components.FloatingIconButton{
					Icon:    assets.Search,
					Label:   "搜索消息",
					OnPress: func() {},
				}
			},
		},
		core.Dynamic(func(cx *core.Scope) core.Node {
			os := cx.Env().OS()
			if os == core.OSMacOS || os == core.OSWindows || os == core.OSLinux {
				return core.View{
					Ref: &moreBtnRef,
					OnMouseDown: func(ev core.MouseButtonEvent) {
						moreClickPos = ev.PagePosition
						hasMoreClickPos = true
					},
					Children: []core.Node{
						components.CircleIconButton(assets.MoreHFilled, "更多操作", "btn-chat-more-menu", 0, 0, showNativeMoreMenu),
					},
				}
			}
			return ui.Menu{
				Open:         moreMenuOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { moreMenuOpen.Set(open) },
				Placement:    core.PlaceBottom,
				Align:        core.AlignEnd,
				Label:        "更多操作",
				TestID:       "btn-chat-more-menu",
				Trigger:      components.CircleIconButton(assets.MoreHFilled, "更多操作", "", 0, 0, nil),
				Children: []core.Node{
					ui.MenuItem{
						TestID: "chat-menu-details",
						Text:   "查看详情",
						Icon:   assets.UserID,
						OnSelect: func() {
							toggleRightPanel()
						},
					},
					core.Show{
						When: func() bool { return app.SelectedChat.Get() != nil },
						Then: func(cx *core.Scope) core.Node {
							return ui.MenuItem{
								TestID: "chat-menu-refresh",
								Text:   "刷新消息",
								Icon:   lucide.RefreshCw,
								OnSelect: func() {
									if c := app.SelectedChat.Get(); c != nil {
										app.LoadMessages(c.ChatID, true)
									}
								},
							}
						},
					},
				},
			}
		}),
	}

	wallpaperNode := core.View{
		TestID: "chat-wallpaper-layer",
		Style: core.Style{
			Position:      core.Absolute,
			Top:           core.Pt(0),
			Left:          core.Pt(0),
			Right:         core.Pt(0),
			Bottom:        core.Pt(0),
			ZIndex:        1,
			Overflow:      core.Hidden,
			PointerEvents: core.PointerEventsNone,
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				wp := app.ActiveWallpaper()
				if wp == nil {
					return nil
				}
				return appearance.RenderWallpaperLayer(cx, app, *wp, false)
			}),
		},
	}

	chatBodyNode := core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
		Children: []core.Node{
			core.Show{
				When: func() bool { return app.SelectedChat.Get() == nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 10, Padding: core.All(32)},
						Children: []core.Node{
							core.Icon{
								SVG:       lucide.MessageSquare(),
								Style:     core.Style{FontSize: 40},
								StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
							},
							core.Text{
								Content:   "选择一个会话开始浏览与沟通",
								Style:     core.Style{FontSize: 15, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
							},
							core.Text{
								Content:   "支持群聊、私聊消息查看、发送、回复与撤回",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: colors.Faint()} },
							},
						},
					}
				},
				Else: func(cx *core.Scope) core.Node {
					return chatDetailContent(cx, app, currentUserID, isCompact)
				},
			},
		},
	}

	rightHeaderNodes := []core.Node{
		core.Text{
			ContentFunc: func() string {
				if app.RightPanelMode.Get() == "emoji" {
					return "表情"
				}
				return "会话详情"
			},
			Style: core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold},
		},
	}

	rightNodes := []core.Node{
		core.Dynamic(func(cx *core.Scope) core.Node {
			if app.RightPanelMode.Get() == "emoji" {
				return telegramEmojiPanel(cx, func(glyph string) {
					if insertEmoji != nil {
						insertEmoji(glyph)
					}
				})
			}
			return inspectorPanel(cx, app, currentUserName, currentUserID)
		}),
	}

	renderWorkspaceShell := func(sidebarInset, centerInset, rightPanelInset bool) core.Node {
		isCollapsed := app.SidebarCollapsed.Get
		insetMargin := core.Points(0)
		sidebarRadius := core.Points(0)
		sidebarTestID := "plain-sidebar-card"
		if sidebarInset {
			insetMargin = 8
			sidebarRadius = 14
			sidebarTestID = "inset-sidebar-card"
		}

		sidebarChildren := make([]core.Node, 0, len(sidebarNodes)+4)
		sidebarChildren = append(sidebarChildren, core.View{
			Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
			StyleFunc: func() core.Style {
				headerHeight := core.Points(44)
				if runtime.GOOS == "darwin" {
					headerHeight = max(36, ui.ShellHeaderHeight(cx)-insetMargin)
				}
				return core.Style{
					Height:         core.Pt(headerHeight),
					FlexShrink:     core.NoShrink,
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyEnd,
					Padding:        core.Edges{Left: 10, Right: 10},
				}
			},
			Children: []core.Node{
				core.Show{
					When: func() bool { return !isCollapsed() },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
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
									ContentFunc: activeSidebarTitle,
									TestID:      "sidebar-header-title",
									MaxLines:    1,
									Style:       core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold},
									StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
								},
							},
						}
					},
				},
				core.Show{
					When: func() bool { return !isCollapsed() },
					Then: func(cx *core.Scope) core.Node {
						return ui.IconButton{
							Icon:    assets.Plus,
							Label:   "新建",
							Variant: ui.IconButtonGhost,
							Size:    28,
							TestID:  "btn-sidebar-plus",
							OnPress: func() {},
						}
					},
				},
			},
		})
		sidebarChildren = append(sidebarChildren, sidebarNodes...)

		isAndroid := cx.Env().OS() == core.OSAndroid
		sizes := components.SizeConfigFor(cx.Env())
		tabsWidth := core.NewSignal(cx, core.Points(0))
		showTabLabels := func() bool {
			if !app.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid) {
				return false
			}
			if w := tabsWidth.Get(); w > 0 && w < 200 {
				return false
			}
			if !isCompact() && app.CurrentSidebarWidth() < 200 {
				return false
			}
			return true
		}
		sidebarTabLabel := func(tab sidebarTab, label string) core.Node {
			return core.Text{
				Content:  label,
				MaxLines: 1,
				Style:    core.Style{FontSize: 10, LineHeight: 12},
				StyleFunc: func() core.Style {
					if activeSidebarTab() == tab {
						return core.Style{
							Color:      app.Theme.Accent(),
							FontWeight: core.FontWeightBold,
						}
					}
					return core.Style{
						Color:      app.Theme.Text(),
						FontWeight: core.FontWeightNormal,
					}
				},
			}
		}
		sidebarTabIcon := func(tab sidebarTab, label string, svg func() *core.SVG) core.Node {
			return core.Dynamic(func(cx *core.Scope) core.Node {
				withLabel := showTabLabels()
				iconSize := core.Points(24)
				if withLabel {
					iconSize = 20
				}
				icon := ui.Icon(svg, iconSize, func() core.Color {
					if activeSidebarTab() == tab {
						return app.Theme.Accent()
					}
					return app.Theme.Text()
				})
				if !withLabel {
					return icon
				}
				return core.View{
					Style: core.Style{
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Gap:            2,
					},
					Children: []core.Node{
						icon,
						sidebarTabLabel(tab, label),
					},
				}
			})
		}

		topBlurMask := core.LinearGradient(180,
			core.RGBA(0x000000, 1),
			core.RGBA(0x000000, 0.72),
			core.RGBA(0x000000, 0),
		)
		bottomBlurMask := core.LinearGradient(180,
			core.RGBA(0x000000, 0),
			core.RGBA(0x000000, 0.72),
			core.RGBA(0x000000, 1),
		)

		sidebarChildren = append(sidebarChildren, core.Show{
			When: func() bool { return !isCollapsed() },
			Then: func(cx *core.Scope) core.Node {
				return components.BottomEdgeFade{
					Theme:  app.Theme,
					TestID: "sidebar-bottom-edge-fade",
					Height: 84,
					ZIndex: 5,
				}
			},
		})

		sidebarChildren = append(sidebarChildren, core.Show{
			When: func() bool { return !isCollapsed() },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					OnLayout: func(b core.Bounds) {
						tabsWidth.Set(b.Size.Width)
					},
					Style: core.Style{
						Position:   core.Absolute,
						Left:       core.Pt(20),
						Right:      core.Pt(20),
						Bottom:     core.Pt(16),
						ZIndex:     6,
						AlignItems: core.AlignCenter,
					},
					Children: []core.Node{
						components.SegmentedTabs[sidebarTab]{
							Theme:    app.Theme,
							Glass:    app.LiquidGlassEnabled,
							Material: app.SurfaceMaterial,
							Size:     ui.SizeSmall,
							Label:    "侧边栏导航",
							TestID:   "sidebar-bottom-tabs",
							Value:    activeSidebarTab,
							OnChange: onSelectSidebarTab,
							Style:    core.Style{Width: core.Pct(100), MaxWidth: core.Pt(500)},
							TabStyle: core.Style{
								Padding:      core.All(0),
								CornerRadius: 999,
							},
							TabStyleFunc: func() core.Style {
								h := core.Points(40)
								if showTabLabels() {
									h = 46
								}
								return core.Style{Height: core.Pt(h)}
							},
							Options: []ui.Option[sidebarTab]{
								{
									Value:   sidebarTabAll,
									Label:   "全部",
									TestID:  "sidebar-tab-all",
									Content: sidebarTabIcon(sidebarTabAll, "全部", assets.MessagesFilled),
								},
								{
									Value:   sidebarTabContacts,
									Label:   "联系人",
									TestID:  "sidebar-tab-contacts",
									Content: sidebarTabIcon(sidebarTabContacts, "联系人", assets.ContactFilled),
								},
								{
									Value:   sidebarTabGroups,
									Label:   "群聊",
									TestID:  "sidebar-tab-groups",
									Content: sidebarTabIcon(sidebarTabGroups, "群聊", assets.GroupFilled),
								},
								{
									Value:  sidebarTabMe,
									Label:  "我的",
									TestID: "sidebar-tab-me",
									Content: core.Dynamic(func(cx *core.Scope) core.Node {
										withLabel := showTabLabels()
										avatarSize := core.Points(30)
										if withLabel {
											avatarSize = 22
										}
										avatar := ui.Avatar{
											Name:  app.MaskPrivacyAvatarName(currentUserName()),
											Image: app.PrivacyAvatarSource(currentUserAvatar()),
											Size:  avatarSize,
											Style: core.Style{Overflow: core.Hidden},
										}
										if !withLabel {
											return avatar
										}
										return core.View{
											Style: core.Style{
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
												Gap:            2,
											},
											Children: []core.Node{
												avatar,
												sidebarTabLabel(sidebarTabMe, "我的"),
											},
										}
									}),
								},
							},
						},
					},
				}
			},
		})

		var dragStartWidth core.Points
		applySidebarDrag := func(offset core.Points, persist bool) {
			rawWidth := dragStartWidth + offset
			if rawWidth <= models.SidebarCollapseThreshold {
				app.SetSidebarLayout(app.SidebarWidth.Get(), true, persist)
				return
			}
			app.SetSidebarLayout(rawWidth, false, persist)
		}

		sidebarChildren = append(sidebarChildren, core.Show{
			When: func() bool { return !isCompact() },
			Then: func(cx *core.Scope) core.Node {
				return ui.ResizeHandle{
					Axis:      base.Horizontal,
					Edge:      base.HandleTrailing,
					Thickness: 8,
					Label:     "调整侧边栏宽度",
					TestID:    "sidebar-resize-handle",
					Style:     core.Style{ZIndex: 10},
					StyleFunc: func() core.Style { return core.Style{Background: core.Transparent} },
					OnDragStart: func() {
						dragStartWidth = app.CurrentSidebarWidth()
					},
					OnDragMove: func(offset core.Points) {
						applySidebarDrag(offset, false)
					},
					OnDragEnd: func(offset core.Points) {
						applySidebarDrag(offset, true)
					},
					OnDoublePress: func() {
						app.SetSidebarLayout(models.DefaultSidebarWidth, false, true)
					},
				}
			},
		})

		sidebarStyle := core.Style{
			Position:     core.Absolute,
			Top:          core.Pt(insetMargin),
			Left:         core.Pt(insetMargin),
			Bottom:       core.Pt(insetMargin),
			ZIndex:       4,
			CornerRadius: sidebarRadius,
			Overflow:     core.Hidden,
		}
		if sidebarInset {
			sidebarStyle.Shadows = []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
				{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
			}
		} else if !centerInset {
			sidebarStyle.Borders = core.Edges{Right: 1}
		}

		combinedCenterRight := centerInset && rightPanelInset
		rightPanelMargin := core.Points(0)
		rightPanelTestID := "plain-right-panel-card"
		if rightPanelInset {
			if !combinedCenterRight {
				rightPanelMargin = 8
			}
			rightPanelTestID = "inset-right-panel-card"
		}
		inspectorStyle := core.Style{
			Position: core.Absolute,
			Top:      core.Pt(rightPanelMargin),
			Right:    core.Pt(rightPanelMargin),
			Bottom:   core.Pt(rightPanelMargin),
			Width:    core.Pt(300),
			ZIndex:   3,
			Overflow: core.Hidden,
		}
		if rightPanelInset && !combinedCenterRight {
			inspectorStyle.CornerRadius = 14
			inspectorStyle.Shadows = []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
				{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
			}
		} else if !rightPanelInset && !centerInset {
			inspectorStyle.Borders = core.Edges{Left: 1}
		}

		centerMargin := core.Points(0)
		if centerInset {
			centerMargin = 8
		}
		settingsPanelStyle := core.Style{
			Position: core.Absolute,
			Top:      core.Pt(centerMargin),
			Right:    core.Pt(centerMargin),
			Bottom:   core.Pt(centerMargin),
			ZIndex:   2,
			Overflow: core.Hidden,
		}
		if centerInset {
			settingsPanelStyle.CornerRadius = 14
			settingsPanelStyle.Shadows = []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
				{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
			}
		}

		compactShowingDetail := func() bool {
			return isCompact() && (app.SelectedChat.Get() != nil || (meTabOpen.Get() && meDetailOpen.Get()))
		}
		compactShowingList := func() bool {
			return isCompact() && !compactShowingDetail()
		}
		effectiveSidebarOffset := func() core.Points {
			if isCompact() {
				return 0
			}
			return app.CurrentSidebarWidth() + insetMargin
		}
		rightPanelOffset := func() core.Points {
			if app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji" && !isCompact() {
				return 300 + rightPanelMargin
			}
			return 0
		}
		messageLayerLeftOffset := func() core.Points {
			if centerInset {
				return 0
			}
			return effectiveSidebarOffset()
		}
		messageLayerRightOffset := func() core.Points {
			if centerInset {
				return 0
			}
			return rightPanelOffset()
		}

		detailNode := core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Overflow: core.Hidden},
			Children: []core.Node{
				core.Show{
					When: func() bool { return meTabOpen.Get() && (!isCompact() || meDetailOpen.Get()) },
					Then: func(cx *core.Scope) core.Node {
						settingsTestID := "settings-center-area"
						if centerInset {
							settingsTestID = "settings-center-card"
						}
						return core.View{
							TestID: settingsTestID,
							Style:  settingsPanelStyle,
							StyleFunc: func() core.Style {
								leftOffset := effectiveSidebarOffset() + centerMargin
								style := core.Style{
									Left: core.Pt(leftOffset),
								}
								if isCompact() {
									style.Padding = core.Edges{Top: cx.Env().SafeArea().Top}
								}
								if centerInset {
									style.CornerRadius = app.PanelCornerRadius()
									style.Background = app.Theme.Surface()
								}
								return style
							},
							Children: []core.Node{
								settings.ContentPanel(cx, app, settingsRouter, nil),
							},
						}
					},
					Else: func(cx *core.Scope) core.Node {
						return core.Show{
							When: func() bool { return !compactShowingList() },
							Then: func(cx *core.Scope) core.Node {
								messageAreaTestID := "chat-message-area"
								messageAreaStyle := core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)}
								if combinedCenterRight {
									messageAreaTestID = "chat-message-card"
									messageAreaStyle = core.Style{
										Position: core.Absolute,
										Top:      core.Pt(0),
										Left:     core.Pt(0),
										Bottom:   core.Pt(0),
										Overflow: core.Hidden,
									}
								} else if centerInset {
									messageAreaTestID = "chat-message-card"
									messageAreaStyle = core.Style{
										Position:     core.Absolute,
										Top:          core.Pt(centerMargin),
										Bottom:       core.Pt(centerMargin),
										CornerRadius: 14,
										Overflow:     core.Hidden,
										Shadows: []core.BoxShadow{
											{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
											{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
										},
									}
								}
								wrapperTestID := ""
								wrapperStyle := core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)}
								if combinedCenterRight {
									wrapperTestID = "combined-center-right-card"
									wrapperStyle = core.Style{
										Position:     core.Absolute,
										Top:          core.Pt(centerMargin),
										Right:        core.Pt(centerMargin),
										Bottom:       core.Pt(centerMargin),
										CornerRadius: 14,
										Overflow:     core.Hidden,
										Shadows: []core.BoxShadow{
											{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
											{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
										},
									}
								}
								return core.View{
									TestID: wrapperTestID,
									Style:  wrapperStyle,
									StyleFunc: func() core.Style {
										if !combinedCenterRight {
											return core.Style{}
										}
										return core.Style{
											Left:         core.Pt(effectiveSidebarOffset() + centerMargin),
											CornerRadius: app.PanelCornerRadius(),
											Background:   app.Theme.Surface(),
										}
									},
									Children: []core.Node{
										// Column 2: Center message area (plain or card)
										core.View{
											TestID: messageAreaTestID,
											Style:  messageAreaStyle,
											StyleFunc: func() core.Style {
												if combinedCenterRight {
													return core.Style{
														Right:      core.Pt(rightPanelOffset()),
														Background: app.Theme.Surface(),
													}
												}
												if !centerInset {
													return core.Style{}
												}
												return core.Style{
													Left:         core.Pt(effectiveSidebarOffset() + centerMargin),
													Right:        core.Pt(rightPanelOffset() + centerMargin),
													CornerRadius: app.PanelCornerRadius(),
													Background:   app.Theme.Surface(),
												}
											},
											Children: []core.Node{
												// Layer 1: Background wallpaper
												wallpaperNode,

												// Layer 2: Message list
												core.View{
													TestID: "chat-message-layer",
													Style: core.Style{
														Direction:  core.Row,
														FlexGrow:   1,
														FlexShrink: core.Shrink(1),
														MinHeight:  core.Pt(0),
														ZIndex:     2,
													},
													StyleFunc: func() core.Style {
														return core.Style{
															Margin: core.Edges{Left: messageLayerLeftOffset(), Right: messageLayerRightOffset()},
														}
													},
											Children: []core.Node{
												core.View{
													TestID: "chat-pane",
													Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
													Children: []core.Node{
														chatBodyNode,
													},
												},
											},
										},

										// Layer 2: Full-width progressive blur overlays (blur Layer 2 messages, stay below Layer 3 header/input)
										core.Show{
											When: func() bool { return app.SelectedChat.Get() != nil },
											Then: func(cx *core.Scope) core.Node {
												return core.View{
													TestID: "chat-blur-layer",
													Style: core.Style{
														Position:      core.Absolute,
														Top:           core.Pt(0),
														Left:          core.Pt(0),
														Right:         core.Pt(0),
														Bottom:        core.Pt(0),
														ZIndex:        2,
														PointerEvents: core.PointerEventsNone,
													},
													Children: []core.Node{
														core.View{
															TestID: "chat-top-progressive-blur",
															Style: func() core.Style {
																s := core.Style{
																	Position:      core.Absolute,
																	Top:           core.Pt(0),
																	Left:          core.Pt(0),
																	Right:         core.Pt(0),
																	PointerEvents: core.PointerEventsNone,
																}
																if components.IsApplePlatform(cx.Env()) {
																	s.BackdropFilters = []core.Filter{core.Blur(8)}
																	s.Mask = &topBlurMask
																}
																return s
															}(),
															StyleFunc: func() core.Style {
																h := ui.ShellHeaderHeight(cx) + 20 + cx.Env().SafeArea().Top
																if isCompact() && runtime.GOOS == "darwin" {
																	h += ui.ShellHeaderHeight(cx) - 8
																}
																s := core.Style{Height: core.Pt(h)}
																if !components.IsApplePlatform(cx.Env()) {
																	s = s.Merge(components.ChatEdgeFadeStyle(app.Theme, true))
																}
																return s
															},
														},
														core.View{
															TestID: "chat-bottom-progressive-blur",
															Style: func() core.Style {
																s := core.Style{
																	Position:      core.Absolute,
																	Bottom:        core.Pt(0),
																	Left:          core.Pt(0),
																	Right:         core.Pt(0),
																	Height:        core.Pt(84),
																	PointerEvents: core.PointerEventsNone,
																}
																if components.IsApplePlatform(cx.Env()) {
																	s.BackdropFilters = []core.Filter{core.Blur(8)}
																	s.Mask = &bottomBlurMask
																}
																return s
															}(),
															StyleFunc: func() core.Style {
																if !components.IsApplePlatform(cx.Env()) {
																	return components.ChatEdgeFadeStyle(app.Theme, false)
																}
																return core.Style{}
															},
														},
													},
												}
											},
										},

										// Layer 3: Floating Header & Input Composer
										core.View{
											TestID: "chat-chrome-layer",
											Style: core.Style{
												Position:      core.Absolute,
												Top:           core.Pt(0),
												Bottom:        core.Pt(0),
												ZIndex:        3,
												PointerEvents: core.PointerEventsBoxNone,
											},
											StyleFunc: func() core.Style {
												return core.Style{
													Left:  core.Pt(messageLayerLeftOffset()),
													Right: core.Pt(messageLayerRightOffset()),
												}
											},
											Children: []core.Node{
												core.View{
													TestID:  "chat-header",
													Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
													Style: core.Style{
														Position:       core.Absolute,
														Left:           core.Pt(12),
														Right:          core.Pt(12),
														ZIndex:         3,
														Direction:      core.Row,
														AlignItems:     core.AlignCenter,
														JustifyContent: core.JustifySpaceBetween,
														MinHeight:      core.Pt(max(40, ui.ShellHeaderHeight(cx)-8)),
														Gap:            10,
													},
													StyleFunc: func() core.Style {
														return core.Style{Top: core.Pt(chatHeaderTop(cx, isCompact))}
													},
													Children: []core.Node{
														core.View{
															Style: core.Style{
																Direction:  core.Row,
																AlignItems: core.AlignCenter,
																FlexShrink: core.Shrink(1),
																MinWidth:   core.Pt(0),
																Gap:        8,
															},
															StyleFunc: func() core.Style {
																if isCompact() {
																	return core.Style{FlexGrow: 1}
																}
																return core.Style{}
															},
															Children: []core.Node{
																core.Show{
																	When: isCompact,
																	Then: func(cx *core.Scope) core.Node {
																		return components.FloatingIconButton{
																			Theme:    app.Theme,
																			Glass:    app.LiquidGlassEnabled,
																			Material: app.SurfaceMaterial,
																			Icon:     assets.ChevronLeft,
																			IconSize: sizes.ToolbarButtonIconSize,
																			Size:     sizes.FloatingButtonSize,
																			Label:    "返回会话列表",
																			TestID:   "btn-compact-back",
																			OnPress: func() {
																				app.ShowInspector.Set(false)
																				app.SelectedChat.Set(nil)
																			},
																		}
																	},
																},
																components.FloatingPill{
																	Theme:    app.Theme,
																	Glass:    app.LiquidGlassEnabled,
																	Material: app.SurfaceMaterial,
																	TestID:   "chat-header-title",
																	OnPress:  openChatDetail,
																	Style: core.Style{
																		Direction:  core.Row,
																		AlignItems: core.AlignCenter,
																		Padding:    core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 14},
																		FlexShrink: core.Shrink(1),
																		MinWidth:   core.Pt(0),
																		MinHeight:  core.Pt(sizes.HeaderPillHeight),
																		Gap:        8,
																	},
																	StyleFunc: func() core.Style {
																		if isCompact() {
																			return core.Style{FlexGrow: 1}
																		}
																		return core.Style{}
																	},
																	Children: headerNodes,
																},
															},
														},
														components.FloatingPill{
															Theme:    app.Theme,
															Glass:    app.LiquidGlassEnabled,
															Material: app.SurfaceMaterial,
															TestID:   "chat-header-actions",
															Desktop:  core.DesktopViewProps{WindowDrag: core.WindowDragOn},
															Style: core.Style{
																Direction:  core.Row,
																AlignItems: core.AlignCenter,
																Height:     core.Pt(sizes.HeaderPillHeight),
																FlexShrink: core.NoShrink,
															},
															Children: actionsNodes,
														},
													},
												},
												core.Show{
													When: func() bool { return app.SelectedChat.Get() != nil },
													Then: func(cx *core.Scope) core.Node {
														return telegramComposer(cx, app, func(fn func(string)) { insertEmoji = fn })
													},
												},
											},
										},

										// Layer 4: Secondary chat detail overlay page
										core.Show{
											When: func() bool {
												return app.ShowInspector.Get() && app.RightPanelMode.Get() == "inspector" && app.SelectedChat.Get() != nil
											},
											Then: func(cx *core.Scope) core.Node {
												return chatDetailOverlay(cx, app, isCompact, messageLayerLeftOffset, currentUserName, currentUserID)
											},
										},
											},
										},

										// Column 3: Right emoji / more panel
										core.Show{
											When: func() bool {
												return app.ShowInspector.Get() && app.RightPanelMode.Get() == "emoji"
											},
											Then: func(cx *core.Scope) core.Node {
												return core.View{
													TestID: rightPanelTestID,
													Style:  inspectorStyle,
													StyleFunc: func() core.Style {
														style := core.Style{}
														if rightPanelInset {
															style.Background = app.Theme.Surface()
															if combinedCenterRight {
																style.Borders = core.Edges{Left: 1}
																style.BorderColor = app.Theme.Line()
															} else {
																style.CornerRadius = app.PanelCornerRadius()
															}
														} else if !centerInset {
															style.Borders = core.Edges{Left: 1}
															style.BorderColor = app.Theme.Line()
														}
														if isCompact() {
															style.Left = core.Pt(rightPanelMargin)
															style.Width = core.Length{}
															style.ZIndex = 5
															style.Padding = core.Edges{Top: cx.Env().SafeArea().Top}
														}
														return style
													},
													Children: []core.Node{
														core.View{
															Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
															Style: core.Style{
																Direction:      core.Row,
																AlignItems:     core.AlignCenter,
																JustifyContent: core.JustifySpaceBetween,
																Height:         core.Pt(44),
																Padding:        core.Symmetric(0, 14),
																Borders:        core.Edges{Bottom: 1},
															},
															StyleFunc: func() core.Style { return core.Style{BorderColor: app.Theme.Line()} },
															Children:  rightHeaderNodes,
														},
														core.View{
															Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
															Children: rightNodes,
														},
													},
												}
											},
										},
									},
								}
							},
						}
					},
				},
			},
		}

		sidebarNode := core.View{
			TestID: sidebarTestID,
			Style:  sidebarStyle,
			StyleFunc: func() core.Style {
				style := core.Style{
					Width: core.Pt(app.CurrentSidebarWidth()),
				}
				if sidebarInset {
					style.Background = app.Theme.Surface()
					style.CornerRadius = app.PanelCornerRadius()
				} else if !centerInset {
					style.Borders = core.Edges{Right: 1}
					style.BorderColor = app.Theme.Line()
				}
				if isCompact() {
					style.Width = core.Length{}
					style.Right = core.Pt(insetMargin)
					style.Padding = core.Edges{Top: cx.Env().SafeArea().Top}
				}
				return style
			},
			Children: sidebarChildren,
		}

		return core.Show{
			When: isCompact,
			Then: func(cx *core.Scope) core.Node {
				canPopNested := func() bool {
					return app.ShowInspector.Get() || (meTabOpen.Get() && meDetailOpen.Get() && settingsRouter.CanGoBack())
				}
				return core.Stack{
					Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
					Children: []core.Node{
						core.Screen{
							TestID:       "main-sidebar-screen",
							HeaderHidden: true,
							StyleFunc:    func() core.Style { return core.Style{Background: app.Theme.Background()} },
							Children:     []core.Node{sidebarNode},
						},
						core.Show{
							When: compactShowingDetail,
							Then: func(cx *core.Scope) core.Node {
								return core.Screen{
									TestID:          "main-detail-screen",
									HeaderHidden:    true,
									StyleFunc:       func() core.Style { return core.Style{Background: app.Theme.Background()} },
									NoPopOnBackFunc: canPopNested,
									NoPopOnSwipeFunc: func() bool {
										return (cx.Env().OS() == core.OSAndroid && !app.PredictiveBackEnabled()) || canPopNested()
									},
									OnBackPress: func() {
										if app.ShowInspector.Get() {
											cx.Post(func() { app.ShowInspector.Set(false) })
											return
										}
										if meTabOpen.Get() && meDetailOpen.Get() && settingsRouter.CanGoBack() {
											cx.Post(settingsRouter.Pop)
										}
									},
									OnDismiss: func() {
										if meTabOpen.Get() && meDetailOpen.Get() {
											meDetailOpen.Set(false)
											return
										}
										app.SelectedChat.Set(nil)
									},
									Children: []core.Node{detailNode},
								}
							},
						},
					},
				}
			},
			Else: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Overflow: core.Hidden},
					StyleFunc: func() core.Style {
						if sidebarInset || centerInset || rightPanelInset {
							return core.Style{Background: app.Theme.Background()}
						}
						return core.Style{}
					},
					Children: []core.Node{
						detailNode,
						core.Show{
							When: func() bool { return !compactShowingDetail() },
							Then: func(cx *core.Scope) core.Node { return sidebarNode },
						},
					},
				}
			},
		}
	}

	if desktop.IsAvailable(cx) {
		cx.Effect(func() {
			desktop.SetTitleBar(cx, desktop.TitleBarHidden, ui.HeaderHeight)
			if app.InsetLayout() {
				desktop.SetWindowControls(cx, desktop.WindowControls{Offset: core.Point{X: 8, Y: 8}})
			} else {
				desktop.SetWindowControls(cx, desktop.WindowControls{})
			}
		})
		cx.Cleanup(func() {
			desktop.SetWindowControls(cx, desktop.WindowControls{})
		})
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 && b.Size.Width != windowWidth.Get() {
				windowWidth.Set(b.Size.Width)
			}
		},
		Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				return renderWorkspaceShell(app.InsetLayout(), app.CenterInsetLayout(), app.RightPanelInsetLayout())
			}),

			// Modals
			addChatDialog(cx, app, addChatInput, addChatError, isOpeningChat),
		},
	}
}

func sidebarMeView(
	cx *core.Scope,
	app *state.AppState,
	router *settings.Router,
) core.Node {
	topPad := core.Points(0)
	if runtime.GOOS != "darwin" {
		topPad = 10
	}
	return ui.ScrollView{
		TestID:       "sidebar-me-view",
		Style:        core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
		ContentStyle: core.Style{Padding: core.Edges{Top: topPad, Bottom: 72}},
		Children: []core.Node{
			settings.Menu(
				cx,
				app,
				router,
				nil,
			),
		},
	}
}

func avatarSource(url string) core.ImageSource {
	if url == "" {
		return core.ImageSource{}
	}
	return core.Src(url)
}

var sidebarAvatarPalette = []core.Color{
	core.RGB(0x007AFF),
	core.RGB(0x3370FF),
	core.RGB(0x4B9E48),
	core.RGB(0xE4586E),
	core.RGB(0x7B5CE6),
	core.RGB(0xEC589D),
	core.RGB(0x339C7B),
	core.RGB(0x34A2F0),
	core.RGB(0xE68A1E),
}

func sidebarAvatarSolidColor(chatID, displayName string) core.Color {
	key := chatID
	if key == "" {
		key = displayName
	}
	if key == "" {
		return sidebarAvatarPalette[0]
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(key))
	return sidebarAvatarPalette[h.Sum32()%uint32(len(sidebarAvatarPalette))]
}

func singleAvatarChar(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	r, _ := utf8.DecodeRuneInString(trimmed)
	if r == utf8.RuneError {
		return ""
	}
	if unicode.IsLetter(r) {
		r = unicode.ToUpper(r)
	}
	return string(r)
}

func sidebarChatAvatar(
	chatID string,
	displayName string,
	avatarURL func() core.ImageSource,
	size core.Points,
) core.Node {
	bg := sidebarAvatarSolidColor(chatID, displayName)
	initial := singleAvatarChar(displayName)
	fontSize := core.Points(math.Round(float64(size) * 0.40))
	if fontSize < 10 {
		fontSize = 10
	}
	onSolid := core.RGB(0xFFFFFF)

	return base.Avatar{
		TestID:          "chat-avatar-" + chatID,
		SrcFunc:         avatarURL,
		Name:            displayName,
		Label:           displayName,
		ImageResizeMode: core.Cover,
		ImageStyle:      core.Style{CornerRadius: size / 2},
		Style: core.Style{
			Width:          core.Pt(size),
			Height:         core.Pt(size),
			FlexShrink:     core.NoShrink,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			CornerRadius:   size / 2,
			Overflow:       core.Hidden,
			Background:     bg,
		},
		FallbackStyle: core.Style{
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Fallback: core.Text{
			Content: initial,
			Style: core.Style{
				FontSize:   fontSize,
				LineHeight: fontSize + 2,
				FontWeight: core.FontWeightSemibold,
				Color:      onSolid,
			},
		},
	}
}

func chatRow(
	cx *core.Scope,
	app *state.AppState,
	item func() models.ChatItem,
	currentUserName func() string,
	currentUserID func() string,
	isCompact func() bool,
) core.Node {
	colors := ui.ColorsOf(cx)
	c := item()
	hovered := core.NewSignal(cx, false)

	isSelected := func() bool {
		if isCompact != nil && isCompact() {
			return false
		}
		sel := app.SelectedChat.Get()
		return sel != nil && sel.ChatID == item().ChatID
	}

	lastMsgTime := func() string {
		if msg, ok := app.LastMessages.Get()[item().ChatID]; ok {
			return msg.FormattedTime()
		}
		return ""
	}

	preview := func() string {
		text := ""
		if msg, ok := app.LastMessages.Get()[item().ChatID]; ok {
			text = msg.ParseContent()
		} else if item().Description != "" {
			text = item().Description
		} else {
			text = item().ModeDescription()
		}
		// Keep sidebar preview strictly single-line by collapsing line breaks into spaces.
		singleLine := strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text))
		return app.MaskPrivacyMessage(singleLine)
	}

	return core.View{
		Role:   core.RoleButton,
		TestID: "chat-row-" + c.ChatID,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			v := item()
			app.SelectChat(&v)
		},
		StyleFunc: func() core.Style {
			bg := core.Transparent
			if isSelected() {
				bg = app.Theme.SidebarSelected()
			} else if hovered.Get() {
				bg = app.Theme.SidebarHover()
			}
			if app.SidebarCollapsed.Get() {
				return core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
					AlignSelf: core.AlignCenter, Width: core.Pt(54), Height: core.Pt(54),
					Padding: core.All(7), CornerRadius: 14, Background: bg,
				}
			}
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
				Width: core.Pct(100), Padding: core.Symmetric(8, 10), CornerRadius: 14, Background: bg,
			}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				return sidebarChatAvatar(
					c.ChatID,
					app.MaskPrivacyAvatarName(item().DisplayName(currentUserName(), currentUserID())),
					func() core.ImageSource { return app.PrivacyAvatarSource(item().Avatar) },
					components.SizeConfigFor(cx.Env()).SidebarChatAvatarSize,
				)
			}),
			core.Show{
				When: func() bool { return !app.SidebarCollapsed.Get() },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Overflow: core.Hidden, Gap: 3},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 6},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string {
											return app.MaskPrivacyName(item().DisplayName(currentUserName(), currentUserID()))
										},
										MaxLines:      1,
										EllipsizeMode: core.EllipsizeTail,
										StyleFunc: func() core.Style {
											weight := core.FontWeightMedium
											col := colors.Text()
											if isSelected() {
												weight = core.FontWeightSemibold
												col = app.Theme.SidebarSelectedText()
											}
											return core.Style{FontSize: 13, FontWeight: weight, Color: col, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}
										},
									},
									core.Show{
										When: func() bool { return lastMsgTime() != "" },
										Then: func(cx *core.Scope) core.Node {
											return core.Text{
												ContentFunc: lastMsgTime,
												Style:       core.Style{FontSize: 11, FlexShrink: core.NoShrink},
												StyleFunc: func() core.Style {
													if isSelected() {
														return core.Style{Color: app.Theme.SidebarSelectedMuted()}
													}
													return core.Style{Color: colors.Faint()}
												},
											}
										},
									},
								},
							},
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 6},
								Children: []core.Node{
									core.Text{
										ContentFunc:   preview,
										MaxLines:      1,
										EllipsizeMode: core.EllipsizeTail,
										Style:         core.Style{FontSize: 12, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
										StyleFunc: func() core.Style {
											if isSelected() {
												return core.Style{Color: app.Theme.SidebarSelectedMuted()}
											}
											return core.Style{Color: colors.Muted()}
										},
									},
									core.Show{
										When: func() bool { return app.UnreadCountFor(item().ChatID) > 0 },
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												TestID: "chat-unread-badge-" + item().ChatID,
												Style: core.Style{
													MinWidth:       core.Pt(18),
													Height:         core.Pt(18),
													Padding:        core.Symmetric(0, 5),
													CornerRadius:   9,
													AlignItems:     core.AlignCenter,
													JustifyContent: core.JustifyCenter,
													FlexShrink:     core.NoShrink,
												},
												StyleFunc: func() core.Style {
													return core.Style{Background: app.Theme.Accent()}
												},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string {
															n := app.UnreadCountFor(item().ChatID)
															if n > 99 {
																return "99+"
															}
															return fmt.Sprintf("%d", n)
														},
														Style:     core.Style{FontSize: 10, FontWeight: core.FontWeightSemibold},
														StyleFunc: func() core.Style { return core.Style{Color: app.Theme.OnAccent()} },
													},
												},
											}
										},
									},
								},
							},
						},
					}
				},
			},
		},
	}
}

func chatHeaderTop(cx *core.Scope, isCompact func() bool) core.Points {
	top := core.Points(8) + cx.Env().SafeArea().Top
	if isCompact != nil && isCompact() && runtime.GOOS == "darwin" {
		top = ui.ShellHeaderHeight(cx)
	}
	return top
}

func chatDetailContent(
	cx *core.Scope,
	app *state.AppState,
	currentUserID func() string,
	isCompact func() bool,
) core.Node {
	colors := ui.ColorsOf(cx)
	var msgScrollRef core.Ref
	showMsgScrollBottom := core.NewSignal(cx, false)
	lastChatID := ""
	lastTailID := ""
	wasEmpty := true

	scrollToBottomNow := func() {
		if len(app.Messages.Get()) == 0 {
			return
		}
		msgScrollRef.ScrollToEnd(false)
		showMsgScrollBottom.Set(false)
	}

	cx.Effect(func() {
		chat := app.SelectedChat.Get()
		msgs := app.Messages.Get()
		loading := app.IsLoadingMessages.Get()
		if chat == nil || len(msgs) == 0 {
			wasEmpty = true
			showMsgScrollBottom.Set(false)
			return
		}
		if loading && len(msgs) == 0 {
			return
		}
		tailID := msgs[len(msgs)-1].MessageID
		if wasEmpty || lastChatID != chat.ChatID || lastTailID != tailID {
			lastChatID = chat.ChatID
			lastTailID = tailID
			wasEmpty = false
			scrollToBottomNow()
		}
	})

	listHeader := core.View{
		Style: core.Style{Gap: 6},
		Children: []core.Node{
			core.Show{
				When: func() bool { return app.IsLoadingMessages.Get() && app.HasMoreMessages.Get() },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction:      core.Row,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Padding:        core.Symmetric(6, 0),
							Gap:            6,
						},
						Children: []core.Node{
							ui.Spinner{Label: "正在加载更早消息"},
							core.Text{
								Content: "正在加载更早消息...",
								Style:   core.Style{FontSize: 12, Color: colors.Muted()},
							},
						},
					}
				},
			},
			core.Show{
				When: func() bool { return app.MessageError.Get() != "" },
				Then: func(cx *core.Scope) core.Node {
					return core.Text{ContentFunc: app.MessageError.Get, Style: core.Style{FontSize: 12, Color: colors.Danger()}}
				},
			},
		},
	}

	onMsgScroll := func(ev core.ScrollEvent) {
		if !ev.Stale {
			distFromBottom := ev.ContentSize.Height - ev.Size.Height - ev.Offset.Y
			showMsgScrollBottom.Set(distFromBottom > scrollButtonThreshold)
		}
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
		Children: []core.Node{
			// Messages Area
			core.Show{
				When: func() bool { return app.IsLoadingMessages.Get() && len(app.Messages.Get()) == 0 },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 10},
						Children: []core.Node{
							ui.Spinner{Label: "正在加载消息..."},
							core.Text{Content: "正在加载历史消息...", Style: core.Style{FontSize: 13, Color: colors.Muted()}},
						},
					}
				},
				Else: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
						Children: []core.Node{
							core.List{
								Ref:           &msgScrollRef,
								TestID:        "chat-message-scroll",
								EstimatedSize: 64,
								Gap:           4,
								Alignment:     core.ListAlignEnd,
								Header:        listHeader,
								Count: func() int {
									return len(app.Messages.Get())
								},
								Key: func(i int) any {
									msgs := app.Messages.Get()
									if i >= 0 && i < len(msgs) {
										return msgs[i].MessageID
									}
									return i
								},
								Row: func(cx *core.Scope, row core.ListRow) core.Node {
									rowID := core.NewMemo(cx, func() string {
										msgs := app.Messages.Get()
										idx := row.Index()
										if idx >= 0 && idx < len(msgs) {
											return msgs[idx].MessageID
										}
										return ""
									})
									return core.Dynamic(func(cx *core.Scope) core.Node {
										if rowID.Get() == "" {
											return nil
										}
										item := func() models.MessageItem {
											msgs := app.Messages.Get()
											idx := row.Index()
											if idx >= 0 && idx < len(msgs) {
												return msgs[idx]
											}
											return models.MessageItem{}
										}
										return messageBubble(cx, app, item, row.Index, currentUserID)
									})
								},
								OnLoadMoreAtStart: func() {
									if !app.HasMoreMessages.Get() || app.IsLoadingMessages.Get() {
										return
									}
									if c := app.SelectedChat.Get(); c != nil {
										app.LoadMessages(c.ChatID, false)
									}
								},
								LoadMoreAtStartThreshold: 0.15,
								OnScroll:                 onMsgScroll,
								StyleFunc: func() core.Style {
									sizes := components.SizeConfigFor(cx.Env())
									headerHeight := max(sizes.HeaderPillHeight, max(40, ui.ShellHeaderHeight(cx)-8))
									topPad := chatHeaderTop(cx, isCompact) + headerHeight + 12
									return core.Style{
										FlexGrow:   1,
										FlexShrink: core.Shrink(1),
										Padding: core.Edges{
											Top:    topPad,
											Left:   16,
											Right:  16,
											Bottom: 84,
										},
									}
								},
							},
							floatingScrollButtonAt(
								app,
								showMsgScrollBottom.Get,
								app.InterfaceAnimationsEnabled,
								lucide.ChevronDown,
								"滚动到底部",
								"btn-msg-list-scroll-bottom",
								82,
								func() {
									msgScrollRef.ScrollToEnd(app.InterfaceAnimationsEnabled())
								},
							),
						},
					}
				},
			},
		},
	}
}

func chatDetailOverlay(
	cx *core.Scope,
	app *state.AppState,
	isCompact func() bool,
	effectiveSidebarOffset func() core.Points,
	currentUserName, currentUserID func() string,
) core.Node {
	colors := ui.ColorsOf(cx)
	sizes := components.SizeConfigFor(cx.Env())
	detailMenuOpen := core.NewSignal(cx, false)
	var detailMoreRef core.Ref
	var detailClickPos core.Point
	hasDetailClickPos := false
	copyChatID := func() {
		if c := app.SelectedChat.Get(); c != nil && c.ChatID != "" {
			cx.SetClipboard(c.ChatID)
			app.Notify("已复制", "已复制 Chat ID 到剪贴板", ui.ToastSuccess)
		}
	}
	copyChatRawJSON := func() {
		if c := app.SelectedChat.Get(); c != nil {
			if rawBytes, err := json.MarshalIndent(c, "", "  "); err == nil {
				cx.SetClipboard(string(rawBytes))
				app.Notify("已复制", "已复制会话原始 JSON 到剪贴板", ui.ToastSuccess)
			}
		}
	}
	showNativeDetailMenu := func() {
		items := []desktop.MenuItem{
			{
				Label:    "复制 Chat ID",
				Icon:     core.MenuIcon{SVG: lucide.Copy(), Template: true},
				OnSelect: copyChatID,
			},
		}
		if app.DeveloperModeEnabled() {
			items = append(items, desktop.MenuItem{
				Label:    "复制原始 JSON",
				Icon:     core.MenuIcon{SVG: lucide.Braces(), Template: true},
				OnSelect: copyChatRawJSON,
			})
		}
		if hasDetailClickPos {
			at := detailClickPos
			hasDetailClickPos = false
			desktop.PopupMenu(cx, items, at, nil)
			return
		}
		detailMoreRef.Measure(func(_, page core.Bounds, ok bool) {
			at := core.Point{}
			if ok {
				at = core.Point{X: page.Origin.X, Y: page.Origin.Y + page.Size.Height + 4}
			}
			desktop.PopupMenu(cx, items, at, nil)
		})
	}
	detailQuickAction := func(icon func() *core.SVG, label, testID string, onPress func()) core.Node {
		return core.View{
			Style: core.Style{AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(56)},
			Children: []core.Node{
				components.FloatingIconButton{
					Theme:    app.Theme,
					Glass:    app.LiquidGlassEnabled,
					Material: app.SurfaceMaterial,
					Icon:     icon,
					IconSize: sizes.ToolbarButtonIconSize,
					Size:     44,
					Label:    label,
					TestID:   testID,
					OnPress:  onPress,
				},
				core.Text{
					Content:   label,
					Style:     core.Style{FontSize: 11},
					StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
				},
			},
		}
	}
	comingSoon := func(feature string) func() {
		return func() {
			app.Notify(feature, "该功能暂未开放", ui.ToastInfo)
		}
	}
	return core.View{
		TestID:  "chat-detail-overlay",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		OnPress: func(core.PressEvent) {},
		Style: core.Style{
			Position: core.Absolute,
			Top:      core.Pt(0),
			Right:    core.Pt(0),
			Bottom:   core.Pt(0),
			ZIndex:   5,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Left:       core.Pt(effectiveSidebarOffset()),
				Background: app.Theme.Inset(),
			}
		},
		Children: []core.Node{
			// Floating back button
			core.View{
				Style: core.Style{
					Position: core.Absolute,
					Left:     core.Pt(12),
					ZIndex:   2,
				},
				StyleFunc: func() core.Style {
					return core.Style{Top: core.Pt(chatHeaderTop(cx, isCompact))}
				},
				Children: []core.Node{
					components.FloatingIconButton{
						Theme:    app.Theme,
						Glass:    app.LiquidGlassEnabled,
						Material: app.SurfaceMaterial,
						Icon:     assets.ChevronLeft,
						IconSize: sizes.ToolbarButtonIconSize,
						Size:     sizes.FloatingButtonSize,
						Label:    "返回聊天",
						TestID:   "btn-chat-detail-back",
						OnPress: func() {
							app.ShowInspector.Set(false)
						},
					},
				},
			},
			// Scrollable profile-style detail body
			core.Scroll{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
				Children: []core.Node{
					core.View{
						Style: core.Style{AlignItems: core.AlignCenter},
						StyleFunc: func() core.Style {
							return core.Style{
								Padding: core.Edges{
									Top:    chatHeaderTop(cx, isCompact) + 16,
									Left:   20,
									Right:  20,
									Bottom: 32,
								},
							}
						},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								c := app.SelectedChat.Get()
								if c == nil {
									return nil
								}
								name := app.MaskPrivacyName(c.DisplayName(currentUserName(), currentUserID()))
								subtitle := c.ModeDescription()
								if total := app.ChatMemberTotal.Get(); total > 0 && !c.IsP2P() {
									subtitle = fmt.Sprintf("%d 位成员", total)
								}
								return core.View{
									Style: core.Style{
										Width:    core.Pct(100),
										MaxWidth: core.Pt(560),
										Gap:      16,
									},
									Children: []core.Node{
										// Centered Avatar + Name + Subtitle
										core.View{
											Style: core.Style{AlignItems: core.AlignCenter, Gap: 8},
											Children: []core.Node{
												ui.Avatar{
													Name:  app.MaskPrivacyAvatarName(c.DisplayName(currentUserName(), currentUserID())),
													Image: app.PrivacyAvatarSource(c.Avatar),
													Size:  88,
													Style: core.Style{Overflow: core.Hidden},
												},
												core.Text{
													Content: name,
													Style:   core.Style{FontSize: 20, FontWeight: core.FontWeightSemibold},
												},
												core.Text{
													Content:   subtitle,
													Style:     core.Style{FontSize: 13},
													StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
												},
											},
										},
										// Quick Action Buttons Row (Telegram-style circular FloatingIconButton)
										core.View{
											TestID: "chat-detail-quick-actions",
											Style: core.Style{
												Direction:      core.Row,
												AlignItems:     core.AlignStart,
												JustifyContent: core.JustifyCenter,
												Gap:            20,
												Padding:        core.Edges{Top: 4, Bottom: 4},
											},
											Children: []core.Node{
												detailQuickAction(lucide.BellOff, "静音", "btn-chat-detail-action-mute", comingSoon("静音")),
												detailQuickAction(assets.Search, "搜索", "btn-chat-detail-action-search", comingSoon("搜索")),
												detailQuickAction(lucide.Ban, "屏蔽", "btn-chat-detail-action-block", comingSoon("屏蔽")),
												core.Dynamic(func(cx *core.Scope) core.Node {
													os := cx.Env().OS()
													if os == core.OSMacOS || os == core.OSWindows || os == core.OSLinux {
														return core.View{
															Style: core.Style{AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(56)},
															Children: []core.Node{
																core.View{
																	Ref: &detailMoreRef,
																	OnMouseDown: func(ev core.MouseButtonEvent) {
																		detailClickPos = ev.PagePosition
																		hasDetailClickPos = true
																	},
																	Children: []core.Node{
																		components.FloatingIconButton{
																			Theme:    app.Theme,
																			Glass:    app.LiquidGlassEnabled,
																			Material: app.SurfaceMaterial,
																			Icon:     assets.MoreHFilled,
																			IconSize: sizes.ToolbarButtonIconSize,
																			Size:     44,
																			Label:    "更多",
																			TestID:   "btn-chat-detail-action-more",
																			OnPress:  showNativeDetailMenu,
																		},
																	},
																},
																core.Text{
																	Content:   "更多",
																	Style:     core.Style{FontSize: 11},
																	StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
																},
															},
														}
													}
													return core.View{
														Style: core.Style{AlignItems: core.AlignCenter, Gap: 6, MinWidth: core.Pt(56)},
														Children: []core.Node{
															components.FloatingPill{
																Theme:    app.Theme,
																Glass:    app.LiquidGlassEnabled,
																Material: app.SurfaceMaterial,
																Style: core.Style{
																	Direction:      core.Row,
																	AlignItems:     core.AlignCenter,
																	JustifyContent: core.JustifyCenter,
																	Width:          core.Pt(44),
																	Height:         core.Pt(44),
																},
																Children: []core.Node{
																	ui.Menu{
																		Open:         detailMenuOpen.Get,
																		OnOpenChange: func(open bool, _ base.Reason) { detailMenuOpen.Set(open) },
																		Placement:    core.PlaceBottom,
																		Align:        core.AlignEnd,
																		Label:        "更多",
																		TestID:       "btn-chat-detail-action-more",
																		Trigger:      components.CircleIconButton(assets.MoreHFilled, "更多", "", 44, sizes.ToolbarButtonIconSize, nil),
																		Children: []core.Node{
																			ui.MenuItem{
																				TestID:   "chat-detail-menu-copy-id",
																				Text:     "复制 Chat ID",
																				Icon:     lucide.Copy,
																				OnSelect: copyChatID,
																			},
																			core.Show{
																				When: app.DeveloperModeEnabled,
																				Then: func(cx *core.Scope) core.Node {
																					return ui.MenuItem{
																						TestID:   "chat-detail-menu-copy-raw",
																						Text:     "复制原始 JSON",
																						Icon:     lucide.Braces,
																						OnSelect: copyChatRawJSON,
																					}
																				},
																			},
																		},
																	},
																},
															},
															core.Text{
																Content:   "更多",
																Style:     core.Style{FontSize: 11},
																StyleFunc: func() core.Style { return core.Style{Color: colors.Muted()} },
															},
														},
													}
												}),
											},
										},
										// Grouped Info Card
										core.View{
											Style: core.Style{
												CornerRadius: 12,
												Padding:      core.Symmetric(8, 14),
												Gap:          10,
											},
											StyleFunc: func() core.Style {
												return core.Style{
													Background:  app.Theme.Surface(),
													BorderColor: app.Theme.Line(),
													BorderWidth: 1,
												}
											},
											Children: []core.Node{
												inspectorRow(cx, "Chat ID", c.ChatID),
												inspectorRow(cx, "会话类型", c.ModeDescription()),
												inspectorRow(cx, "状态", c.StatusDescription()),
												inspectorRow(cx, "群主 ID", c.OwnerID),
												inspectorRow(cx, "成员数量", fmt.Sprintf("%d", app.ChatMemberTotal.Get())),
											},
										},
									},
								}
							}),
						},
					},
				},
			},
		},
	}
}

func inspectorPanel(cx *core.Scope, app *state.AppState, currentUserName, currentUserID func() string) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.ScrollView{
		Style:        core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
		ContentStyle: core.Style{Padding: core.All(14), Gap: 14},
		Children: []core.Node{
			core.Show{
				When: func() bool { return app.SelectedChat.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					c := app.SelectedChat.Get()
					rawBytes, _ := json.MarshalIndent(c, "", "  ")
					return core.View{
						Style: core.Style{Gap: 12},
						Children: []core.Node{
							inspectorRow(cx, "会话名称", app.MaskPrivacyName(c.DisplayName(currentUserName(), currentUserID()))),
							inspectorRow(cx, "Chat ID", c.ChatID),
							inspectorRow(cx, "会话类型", c.ModeDescription()),
							inspectorRow(cx, "状态", c.StatusDescription()),
							inspectorRow(cx, "群主 ID", c.OwnerID),
							inspectorRow(cx, "成员数量", fmt.Sprintf("%d", app.ChatMemberTotal.Get())),
							core.View{
								Style: core.Style{Gap: 6, Padding: core.Edges{Top: 8}, Borders: core.Edges{Top: 1}, BorderColor: colors.Line()},
								Children: []core.Node{
									core.Text{Content: "原始 OpenAPI JSON", Style: core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold}},
									core.View{
										Style: core.Style{Padding: core.All(10), CornerRadius: 8, Background: colors.Inset(), BorderColor: colors.Border(), BorderWidth: 1},
										Children: []core.Node{
											core.Text{Content: string(rawBytes), Selectable: core.SelectableOn, Style: core.Style{FontSize: 11, Color: colors.Muted()}},
										},
									},
								},
							},
						},
					}
				},
			},
		},
	}
}

func inspectorRow(cx *core.Scope, label, value string) core.Node {
	colors := ui.ColorsOf(cx)
	if value == "" {
		value = "-"
	}
	return core.View{
		Style: core.Style{Gap: 2},
		Children: []core.Node{
			core.Text{Content: label, Style: core.Style{FontSize: 11, Color: colors.Muted()}},
			core.Text{Content: value, Selectable: core.SelectableOn, Style: core.Style{FontSize: 12, FontWeight: core.FontWeightMedium}},
		},
	}
}

func addChatDialog(
	cx *core.Scope,
	app *state.AppState,
	chatIDInput *core.Signal[string],
	errMsg *core.Signal[string],
	isBusy *core.Signal[bool],
) core.Node {
	colors := ui.ColorsOf(cx)
	submit := func() {
		id := chatIDInput.Get()
		if id == "" {
			return
		}
		isBusy.Set(true)
		errMsg.Set("")
		app.OpenChatByID(id, func(err error) {
			isBusy.Set(false)
			if err != nil {
				errMsg.Set(err.Error())
				return
			}
			chatIDInput.Set("")
			app.ShowAddChatDialog.Set(false)
		})
	}

	return ui.Dialog{
		Open:         app.ShowAddChatDialog.Get,
		OnOpenChange: func(open bool, _ base.Reason) { app.ShowAddChatDialog.Set(open) },
		Title:        "发起私聊 / 打开会话",
		Description:  "搜索企业用户发起私聊，或直接输入 Chat ID (oc_...)",
		Style:        core.Style{Width: core.Pt(460), MaxWidth: core.Pct(95)},
		Children: []core.Node{
			core.View{
				Style: core.Style{Gap: 12},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, Gap: 8},
						Children: []core.Node{
							ui.Input{
								Value:       chatIDInput.Get,
								OnChange:    chatIDInput.Set,
								OnSubmit:    func(string) { app.SearchUsers(chatIDInput.Get()) },
								Placeholder: "输入姓名搜索用户，或输入 oc_... Chat ID",
								Style:       core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
							},
							ui.Button{
								Text:    "搜用户",
								Variant: ui.ButtonSecondary,
								Busy:    app.IsSearchingUsers.Get,
								OnPress: func() { app.SearchUsers(chatIDInput.Get()) },
							},
						},
					},
					core.Show{
						When: func() bool { return len(app.SearchedUsers.Get()) > 0 },
						Then: func(cx *core.Scope) core.Node {
							return ui.ScrollView{
								Style:        core.Style{Height: core.Pt(180), Background: colors.Inset(), CornerRadius: 8, BorderColor: colors.Border(), BorderWidth: 1},
								ContentStyle: core.Style{Padding: core.All(6), Gap: 4},
								Children: []core.Node{
									core.Each(app.SearchedUsers.Get, func(u models.SearchedUser) string { return u.OpenID },
										func(cx *core.Scope, item func() models.SearchedUser, _ func() int) core.Node {
											u := item()
											return ui.Button{
												Variant: ui.ButtonGhost,
												Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
												Text:    app.MaskPrivacyName(u.Name) + "  (" + u.Email + ")",
												OnPress: func() {
													app.OpenP2PUserChat(item())
													chatIDInput.Set("")
													app.ShowAddChatDialog.Set(false)
												},
											}
										},
									),
								},
							}
						},
					},
					core.Show{
						When: func() bool { return errMsg.Get() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.Text{ContentFunc: errMsg.Get, Style: core.Style{FontSize: 12, Color: colors.Danger()}}
						},
					},
				},
			},
		},
		Footer: []core.Node{
			ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: func() { app.ShowAddChatDialog.Set(false) }},
			ui.Button{Text: "按 Chat ID 打开", Variant: ui.ButtonPrimary, Busy: isBusy.Get, OnPress: submit},
		},
	}
}
