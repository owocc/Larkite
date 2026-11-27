package views

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"strings"

	"github.com/larkite/larkite/assets"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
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
	visible func() bool,
	animate func() bool,
	icon func() *core.SVG,
	label, testID string,
	onPress func(),
) core.Node {
	return floatingScrollButtonAt(visible, animate, icon, label, testID, 14, onPress)
}

func floatingScrollButtonAt(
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
			colors := ui.ColorsOf(cx)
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

			return core.View{
				Style: style,
				Children: []core.Node{
					ui.IconButton{
						Icon:     icon,
						Label:    label,
						Variant:  ui.IconButtonFilled,
						Fill:     colors.Raised,
						Size:     36,
						IconSize: 18,
						TestID:   testID,
						OnPress:  onPress,
					},
				},
			}
		},
	}
}

// MainView renders the primary master-detail Larkite workspace using ui.SidebarShell.
func MainView(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	addChatInput := core.NewSignal(cx, "")
	addChatError := core.NewSignal(cx, "")
	isOpeningChat := core.NewSignal(cx, false)
	menuOpen := core.NewSignal(cx, false)
	meTabOpen := core.NewSignal(cx, false)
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
	onSelectSidebarTab := func(tab sidebarTab) {
		switch tab {
		case sidebarTabMe:
			meTabOpen.Set(true)
		case sidebarTabContacts:
			meTabOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterP2P)
		case sidebarTabGroups:
			meTabOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterGroup)
		default:
			meTabOpen.Set(false)
			app.FilterMode.Set(models.ChatFilterAll)
		}
	}

	sidebarNodes := []core.Node{
		core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), ZIndex: 1},
			Children: []core.Node{
				core.Show{
					When: func() bool { return !meTabOpen.Get() },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
					Children: []core.Node{
						// Search header (Telegram-style: hamburger menu button + search bar)
						core.View{
							StyleFunc: func() core.Style {
								// Only macOS needs top space in the sidebar for window traffic lights;
								// Windows and Linux pull the search bar right to the top edge.
								topPad := core.Points(0)
								if runtime.GOOS != "darwin" {
									topPad = 10
								}
								return core.Style{
									Padding: core.Edges{Top: topPad, Left: 10, Right: 10, Bottom: 8},
									Gap:     8,
								}
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
									Children: []core.Node{
										ui.IconButton{
											Icon:    lucide.Menu,
											Label:   "打开菜单",
											Variant: ui.IconButtonGhost,
											TestID:  "btn-sidebar-menu",
											OnPress: func() { menuOpen.Set(!menuOpen.Get()) },
										},
										searchInput{
											Value:       app.SearchQuery.Get,
											OnChange:    app.SearchQuery.Set,
											Placeholder: "搜索群名称、描述或 Chat ID...",
											TestID:      "sidebar-search-input",
											Style:       core.Style{FlexGrow: 1, FlexShrink: 1},
										},
									},
								},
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
											Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
											Children: []core.Node{
												ui.ScrollView{
													Ref:          &chatScrollRef,
													Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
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
																return chatRow(cx, app, item, currentUserName, currentUserID)
															},
														),
														core.Show{
															When: app.HasMoreChats.Get,
															Then: func(cx *core.Scope) core.Node {
																return ui.Button{
																	Text:      "加载更多会话",
																	Variant:   ui.ButtonGhost,
																	Size:      ui.SizeSmall,
																	Busy:      app.IsLoadingChat.Get,
																	Style:     core.Style{Width: core.Pct(100), Margin: core.Edges{Top: 4}},
																	OnPress:   func() { app.LoadChats(false) },
																}
															},
														},
													},
												},
												floatingScrollButtonAt(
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
				return sidebarMeView(cx, app, addChatError, currentUserName, currentUserAvatar)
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
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							c := app.SelectedChat.Get()
							if c == nil {
								return nil
							}
							return ui.Avatar{
								Name:  c.DisplayName(currentUserName(), currentUserID()),
								Image: avatarSource(c.Avatar),
								Size:  28,
							}
						}),
						core.View{
							Style: core.Style{Gap: 1},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if c := app.SelectedChat.Get(); c != nil {
											return c.DisplayName(currentUserName(), currentUserID())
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
	actionsNodes := []core.Node{
		core.Show{
			When: func() bool { return app.SelectedChat.Get() != nil },
			Then: func(cx *core.Scope) core.Node {
				return ui.Button{
					Icon:     assets.Search,
					IconSize: 20,
					Label:    "搜索消息",
					Variant:  ui.ButtonGhost,
					Size:     ui.SizeSmall,
					Style:    core.Style{Width: core.Pt(40), Height: core.Pt(40), Padding: core.All(0), CornerRadius: 999},
					OnPress:  func() {},
				}
			},
		},
		ui.Popover{
			Open:         moreMenuOpen.Get,
			OnOpenChange: func(open bool, _ base.Reason) { moreMenuOpen.Set(open) },
			Placement:    core.PlaceBottom,
			Align:        core.AlignEnd,
			Label:        "更多操作",
			Trigger: ui.Button{
				Icon:     assets.MoreHFilled,
				IconSize: 20,
				Label:    "更多操作",
				Variant:  ui.ButtonGhost,
				Size:     ui.SizeSmall,
				Style:    core.Style{Width: core.Pt(40), Height: core.Pt(40), Padding: core.All(0), CornerRadius: 999},
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Gap: 2, Width: core.Pt(156)},
					Children: []core.Node{
						ui.Button{
							Text:    "查看详情",
							Icon:    lucide.PanelRight,
							Variant: ui.ButtonGhost,
							Size:    ui.SizeSmall,
							Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
							OnPress: func() {
								moreMenuOpen.Set(false)
								toggleRightPanel()
							},
						},
						core.Show{
							When: func() bool { return app.SelectedChat.Get() != nil },
							Then: func(cx *core.Scope) core.Node {
								return ui.Button{
									Text:    "刷新消息",
									Icon:    lucide.RefreshCw,
									Variant: ui.ButtonGhost,
									Size:    ui.SizeSmall,
									Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
									OnPress: func() {
										moreMenuOpen.Set(false)
										if c := app.SelectedChat.Get(); c != nil {
											app.LoadMessages(c.ChatID, true)
										}
									},
								}
							},
						},
					},
				},
			},
		},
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
		Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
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
					return chatDetailContent(cx, app, currentUserID)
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

	renderWorkspaceShell := func(inset bool) core.Node {
		const sidebarWidth core.Points = 290
		insetMargin := core.Points(0)
		sidebarRadius := core.Points(0)
		sidebarTestID := "plain-sidebar-card"
		if inset {
			insetMargin = 8
			sidebarRadius = 14
			sidebarTestID = "inset-sidebar-card"
		}

		sidebarChildren := make([]core.Node, 0, len(sidebarNodes)+2)
		if runtime.GOOS == "darwin" {
			sidebarChildren = append(sidebarChildren, core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					return core.Style{
						Height:     core.Pt(max(0, ui.ShellHeaderHeight(cx)-insetMargin)),
						FlexShrink: 0,
					}
				},
			})
		}
		sidebarChildren = append(sidebarChildren, sidebarNodes...)

		bottomTabsStyle := core.Style{
			Padding:         core.All(4),
			CornerRadius:    999,
			BackdropFilters: []core.Filter{core.Blur(16)},
			Shadows: []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 12, Color: app.Theme.ShadowSubtle()},
			},
		}
		if runtime.GOOS == "darwin" {
			bottomTabsStyle.GlassEffect = core.GlassRegular
		} else {
			bottomTabsStyle.Background = app.Theme.GlassHeader()
		}
		bottomIndicatorStyle := core.Style{
			CornerRadius:     999,
			BackdropFilters:  []core.Filter{core.Blur(16)},
			GlassEffect:      core.GlassRegular,
			GlassInteractive: true,
		}
		sidebarChildren = append(sidebarChildren, core.View{
			Style: core.Style{
				Position: core.Absolute,
				Left:     core.Pt(10),
				Right:    core.Pt(10),
				Bottom:   core.Pt(10),
				ZIndex:   6,
			},
			Children: []core.Node{
				ui.Tabs[sidebarTab]{
					Variant:        ui.TabsSegmented,
					Equal:          true,
					Size:           ui.SizeSmall,
					Label:          "侧边栏导航",
					TestID:         "sidebar-bottom-tabs",
					Value:          activeSidebarTab,
					OnChange:       onSelectSidebarTab,
					Style:          bottomTabsStyle,
					IndicatorStyle: bottomIndicatorStyle,
					TabStyle: core.Style{
						Height:       core.Pt(42),
						Padding:      core.All(0),
						CornerRadius: 999,
						Color:        colors.Text(),
						Selected:     &core.Style{Color: colors.Accent()},
					},
					Options: []ui.Option[sidebarTab]{
						{
							Value:   sidebarTabAll,
							Label:   "全部",
							TestID:  "sidebar-tab-all",
							Content: ui.Icon(assets.MessagesFilled, 22, ui.Inherited),
						},
						{
							Value:   sidebarTabContacts,
							Label:   "联系人",
							TestID:  "sidebar-tab-contacts",
							Content: ui.Icon(assets.ContactFilled, 22, ui.Inherited),
						},
						{
							Value:   sidebarTabGroups,
							Label:   "群聊",
							TestID:  "sidebar-tab-groups",
							Content: ui.Icon(assets.GroupFilled, 22, ui.Inherited),
						},
						{
							Value:  sidebarTabMe,
							Label:  "我的",
							TestID: "sidebar-tab-me",
							Content: core.Dynamic(func(cx *core.Scope) core.Node {
								return ui.Avatar{
									Name:  currentUserName(),
									Image: avatarSource(currentUserAvatar()),
									Size:  28,
								}
							}),
						},
					},
				},
			},
		})

		floatingHeaderPillStyle := func(pad core.Edges, flexShrink float32) func() core.Style {
			return func() core.Style {
				style := core.Style{
					Direction:       core.Row,
					AlignItems:      core.AlignCenter,
					Padding:         pad,
					CornerRadius:    999,
					FlexShrink:      flexShrink,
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
			}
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

		sidebarStyle := core.Style{
			Position:     core.Absolute,
			Top:          core.Pt(insetMargin),
			Left:         core.Pt(insetMargin),
			Bottom:       core.Pt(insetMargin),
			Width:        core.Pt(sidebarWidth),
			ZIndex:       4,
			CornerRadius: sidebarRadius,
			Overflow:     core.Hidden,
		}
		if inset {
			sidebarStyle.Borders = core.All(1)
			sidebarStyle.Shadows = []core.BoxShadow{
				{Offset: core.Point{Y: 2}, Blur: 8, Color: app.Theme.ShadowSubtle()},
				{Offset: core.Point{Y: 8}, Blur: 24, Color: app.Theme.ShadowMedium()},
			}
		} else {
			sidebarStyle.Borders = core.Edges{Right: 1}
		}

		inspectorStyle := core.Style{
			Position: core.Absolute,
			Top:      core.Pt(insetMargin),
			Right:    core.Pt(insetMargin),
			Bottom:   core.Pt(insetMargin),
			Width:    core.Pt(300),
			ZIndex:   3,
			Overflow: core.Hidden,
		}
		if inset {
			inspectorStyle.CornerRadius = 14
			inspectorStyle.Borders = core.All(1)
		} else {
			inspectorStyle.Borders = core.Edges{Left: 1}
		}

		return core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Overflow: core.Hidden},
			Children: []core.Node{
				// Layer 1: Background wallpaper
				wallpaperNode,

				// Layer 2: Message list
				core.View{
					TestID: "chat-message-layer",
					Style: core.Style{
						Direction:  core.Row,
						FlexGrow:   1,
						FlexShrink: 1,
						MinHeight:  core.Pt(0),
						ZIndex:     2,
					},
					StyleFunc: func() core.Style {
						rightOffset := core.Points(0)
						if app.ShowInspector.Get() {
							rightOffset = 300 + insetMargin
						}
						return core.Style{
							Margin: core.Edges{Left: sidebarWidth + insetMargin, Right: rightOffset},
						}
					},
					Children: []core.Node{
						core.View{
							TestID: "chat-pane",
							Style:  core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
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
									Style: core.Style{
										Position:        core.Absolute,
										Top:             core.Pt(0),
										Left:            core.Pt(0),
										Right:           core.Pt(0),
										Height:          core.Pt(ui.ShellHeaderHeight(cx) + 20),
										PointerEvents:   core.PointerEventsNone,
										BackdropFilters: []core.Filter{core.Blur(16)},
										Mask:            &topBlurMask,
									},
								},
								core.View{
									TestID: "chat-bottom-progressive-blur",
									Style: core.Style{
										Position:        core.Absolute,
										Bottom:          core.Pt(0),
										Left:            core.Pt(0),
										Right:           core.Pt(0),
										Height:          core.Pt(84),
										PointerEvents:   core.PointerEventsNone,
										BackdropFilters: []core.Filter{core.Blur(16)},
										Mask:            &bottomBlurMask,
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
						Left:          core.Pt(sidebarWidth + insetMargin),
						Bottom:        core.Pt(0),
						ZIndex:        3,
						PointerEvents: core.PointerEventsBoxNone,
					},
					StyleFunc: func() core.Style {
						rightOffset := core.Points(0)
						if app.ShowInspector.Get() {
							rightOffset = 300 + insetMargin
						}
						return core.Style{Right: core.Pt(rightOffset)}
					},
					Children: []core.Node{
						core.View{
							TestID:  "chat-header",
							Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
							Style: core.Style{
								Position:       core.Absolute,
								Top:            core.Pt(8),
								Left:           core.Pt(12),
								Right:          core.Pt(12),
								ZIndex:         3,
								Direction:      core.Row,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifySpaceBetween,
								MinHeight:      core.Pt(max(40, ui.ShellHeaderHeight(cx)-8)),
								Gap:            10,
							},
							Children: []core.Node{
								core.View{
									TestID:    "chat-header-title",
									Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOn},
									Style:     core.Style{MinWidth: core.Pt(0), MinHeight: core.Pt(40), Gap: 8},
									StyleFunc: floatingHeaderPillStyle(core.Edges{Top: 4, Bottom: 4, Left: 4, Right: 14}, 1),
									Children:  headerNodes,
								},
								core.View{
									TestID:    "chat-header-actions",
									Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOn},
									Style:     core.Style{Height: core.Pt(40), Gap: 0},
									StyleFunc: floatingHeaderPillStyle(core.All(0), 0),
									Children:  actionsNodes,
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

				// Layer 3: Right detail / emoji inspector panel (same ZIndex as header & composer, above progressive blur)
				core.Show{
					When: app.ShowInspector.Get,
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: inspectorStyle,
							StyleFunc: func() core.Style {
								borderCol := app.Theme.Border()
								if !inset {
									borderCol = app.Theme.Line()
								}
								return core.Style{
									Background:  app.Theme.Surface(),
									BorderColor: borderCol,
								}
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
									Style:    core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
									Children: rightNodes,
								},
							},
						}
					},
				},

				// Sidebar card (floating in inset mode, docked in plain mode)
				core.View{
					TestID: sidebarTestID,
					Style:  sidebarStyle,
					StyleFunc: func() core.Style {
						borderCol := app.Theme.Border()
						if !inset {
							borderCol = app.Theme.Line()
						}
						return core.Style{
							Background:  app.Theme.Surface(),
							BorderColor: borderCol,
						}
					},
					Children: sidebarChildren,
				},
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
		Style: core.Style{FlexGrow: 1, FlexShrink: 1},
		Children: []core.Node{
			core.Show{
				When: app.InsetLayout,
				Then: func(*core.Scope) core.Node { return renderWorkspaceShell(true) },
				Else: func(*core.Scope) core.Node { return renderWorkspaceShell(false) },
			},

			// Telegram-style Left Menu Drawer
			telegramMenuDrawer(cx, app, menuOpen, addChatError, currentUserName, currentUserAvatar),

			// Modals
			DebugDialog(cx, app),
			addChatDialog(cx, app, addChatInput, addChatError, isOpeningChat),
		},
	}
}

func sidebarMeView(
	cx *core.Scope,
	app *state.AppState,
	addChatError *core.Signal[string],
	currentUserName func() string,
	currentUserAvatar func() string,
) core.Node {
	topPad := core.Points(0)
	if runtime.GOOS != "darwin" {
		topPad = 10
	}
	return ui.ScrollView{
		TestID:       "sidebar-me-view",
		Style:        core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
		ContentStyle: core.Style{Padding: core.Edges{Top: topPad, Left: 8, Right: 8, Bottom: 72}, Gap: 4},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:  core.Row,
					AlignItems: core.AlignCenter,
					Padding:    core.Edges{Top: 10, Left: 10, Right: 10, Bottom: 14},
					Gap:        12,
					Borders:    core.Edges{Bottom: 1},
					Margin:     core.Edges{Bottom: 4},
				},
				StyleFunc: func() core.Style {
					return core.Style{BorderColor: app.Theme.Line()}
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						return ui.Avatar{
							Name:  currentUserName(),
							Image: avatarSource(currentUserAvatar()),
							Size:  46,
						}
					}),
					core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), Gap: 2},
						Children: []core.Node{
							core.Text{
								ContentFunc: currentUserName,
								MaxLines:    1,
								Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
								StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
							},
							core.Text{
								ContentFunc: func() string {
									if sess := app.Session.Get(); sess != nil {
										return sess.TokenType.DisplayName()
									}
									return ""
								},
								MaxLines:  1,
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
						},
					},
				},
			},
			menuDrawerItem(cx, app, lucide.Plus, "发起私聊 / 打开会话", func() {
				addChatError.Set("")
				app.ShowAddChatDialog.Set(true)
			}),
			menuDrawerItem(cx, app, lucide.RefreshCw, "刷新会话列表", func() {
				app.LoadChats(true)
			}),
			menuDrawerItem(cx, app, lucide.UserPlus, "添加 / 切换账号", func() {
				app.IsAddingAccount.Set(true)
			}),
			menuDrawerItem(cx, app, lucide.Terminal, "OpenAPI 调试台", func() {
				app.ShowDebug.Set(true)
			}),
			menuDrawerItem(cx, app, lucide.Settings, "设置", func() {
				app.ShowSettings.Set(true)
			}),
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(10, 12),
					CornerRadius:   8,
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
			core.View{
				Style:     core.Style{Height: core.Pt(1), Margin: core.Symmetric(4, 8)},
				StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Line()} },
			},
			menuDrawerItem(cx, app, lucide.LogOut, "退出当前账号", func() {
				app.LogoutCurrentAccount()
			}),
		},
	}
}

func telegramMenuDrawer(
	cx *core.Scope,
	app *state.AppState,
	menuOpen *core.Signal[bool],
	addChatError *core.Signal[string],
	currentUserName func() string,
	currentUserAvatar func() string,
) core.Node {
	return core.Show{
		When: menuOpen.Get,
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				Style: core.Style{
					Position: core.Absolute,
					Top:      core.Pt(0),
					Left:     core.Pt(0),
					Right:    core.Pt(0),
					Bottom:   core.Pt(0),
					ZIndex:   20,
				},
				Children: []core.Node{
					// Dimmed backdrop
					core.View{
						NoFocus: true,
						OnPress: func(core.PressEvent) {
							menuOpen.Set(false)
						},
						Style: core.Style{
							Position:   core.Absolute,
							Top:        core.Pt(0),
							Left:       core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(0),
							Background: app.Theme.Scrim(),
						},
					},
					// Left drawer panel
					core.View{
						Style: core.Style{
							Position:   core.Absolute,
							Top:        core.Pt(0),
							Left:       core.Pt(0),
							Bottom:     core.Pt(0),
							Width:      core.Pt(272),
							Borders:    core.Edges{Right: 1},
							PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea, Bottom: core.EnvSafeArea},
							Shadows: []core.BoxShadow{
								{Offset: core.Point{X: 4, Y: 0}, Blur: 20, Color: app.Theme.ShadowStrong()},
							},
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Surface(),
								BorderColor: app.Theme.Line(),
							}
						},
						Children: []core.Node{
							// User Profile Header
							core.View{
								Style: core.Style{
									Padding: core.Edges{Top: 22, Left: 18, Right: 18, Bottom: 16},
									Gap:     12,
									Borders: core.Edges{Bottom: 1},
								},
								StyleFunc: func() core.Style {
									return core.Style{BorderColor: app.Theme.Line()}
								},
								Children: []core.Node{
									ui.Avatar{
										Name:  currentUserName(),
										Image: avatarSource(currentUserAvatar()),
										Size:  52,
									},
									core.View{
										Style: core.Style{Gap: 2},
										Children: []core.Node{
											core.Text{
												ContentFunc: currentUserName,
												MaxLines:    1,
												Style:       core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
												StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
											},
											core.Text{
												ContentFunc: func() string {
													if sess := app.Session.Get(); sess != nil {
														return sess.TokenType.DisplayName()
													}
													return ""
												},
												MaxLines:  1,
												Style:     core.Style{FontSize: 12},
												StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
											},
										},
									},
								},
							},
							// Menu Items
							ui.ScrollView{
								Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
								ContentStyle: core.Style{Padding: core.Symmetric(8, 8), Gap: 2},
								Children: []core.Node{
									menuDrawerItem(cx, app, lucide.Plus, "发起私聊 / 打开会话", func() {
										menuOpen.Set(false)
										addChatError.Set("")
										app.ShowAddChatDialog.Set(true)
									}),
									menuDrawerItem(cx, app, lucide.RefreshCw, "刷新会话列表", func() {
										menuOpen.Set(false)
										app.LoadChats(true)
									}),
									menuDrawerItem(cx, app, lucide.UserPlus, "添加 / 切换账号", func() {
										menuOpen.Set(false)
										app.IsAddingAccount.Set(true)
									}),
									menuDrawerItem(cx, app, lucide.Terminal, "OpenAPI 调试台", func() {
										menuOpen.Set(false)
										app.ShowDebug.Set(true)
									}),
									menuDrawerItem(cx, app, lucide.Settings, "设置", func() {
										menuOpen.Set(false)
										log.Printf("[Larkite] MainView menu settings pressed")
										app.ShowSettings.Set(true)
									}),
									// Night mode toggle row
									core.View{
										Style: core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifySpaceBetween,
											Padding:        core.Symmetric(10, 12),
											CornerRadius:   8,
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
									core.View{
										Style:     core.Style{Height: core.Pt(1), Margin: core.Symmetric(4, 8)},
										StyleFunc: func() core.Style { return core.Style{Background: app.Theme.Line()} },
									},
									menuDrawerItem(cx, app, lucide.LogOut, "退出当前账号", func() {
										menuOpen.Set(false)
										app.LogoutCurrentAccount()
									}),
								},
							},
							// Bottom Footer
							core.View{
								Style: core.Style{
									Padding: core.Symmetric(12, 18),
									Borders: core.Edges{Top: 1},
									Gap:     2,
								},
								StyleFunc: func() core.Style { return core.Style{BorderColor: app.Theme.Line()} },
								Children: []core.Node{
									core.Text{
										Content:   "Larkite",
										Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
									},
									core.Text{
										Content:   "v0.1.0 · 跨平台飞书客户端",
										Style:     core.Style{FontSize: 11},
										StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Faint()} },
									},
								},
							},
						},
					},
				},
			}
		},
	}
}

func menuDrawerItem(cx *core.Scope, app *state.AppState, icon func() *core.SVG, label string, onPress func()) core.Node {
	hovered := core.NewSignal(cx, false)

	return core.View{
		Role: core.RoleButton,
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		OnPress: func(core.PressEvent) {
			onPress()
		},
		StyleFunc: func() core.Style {
			bg := core.Transparent
			if hovered.Get() {
				bg = app.Theme.Hover()
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          14,
				Padding:      core.Symmetric(10, 12),
				CornerRadius: 8,
				Background:   bg,
			}
		},
		Children: []core.Node{
			core.Icon{
				SVG:       icon(),
				Style:     core.Style{FontSize: 18},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.Text{
				Content:   label,
				Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
			},
		},
	}
}

func avatarSource(url string) core.ImageSource {
	if url == "" {
		return core.ImageSource{}
	}
	return core.Src(url)
}

func chatRow(
	cx *core.Scope,
	app *state.AppState,
	item func() models.ChatItem,
	currentUserName func() string,
	currentUserID func() string,
) core.Node {
	colors := ui.ColorsOf(cx)
	c := item()
	displayName := c.DisplayName(currentUserName(), currentUserID())
	hovered := core.NewSignal(cx, false)

	isSelected := func() bool {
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
		return strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text))
	}

	return core.View{
		Role: core.RoleButton,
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
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
				Width: core.Pct(100), Padding: core.Symmetric(8, 10), CornerRadius: 10, Background: bg,
			}
		},
		Children: []core.Node{
			ui.Avatar{Name: displayName, Image: avatarSource(c.Avatar), Size: 40},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), Overflow: core.Hidden, Gap: 3},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 6},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									return item().DisplayName(currentUserName(), currentUserID())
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
									return core.Style{FontSize: 13, FontWeight: weight, Color: col, FlexShrink: 1, MinWidth: core.Pt(0)}
								},
							},
							core.Show{
								When: func() bool { return lastMsgTime() != "" },
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: lastMsgTime,
										Style:       core.Style{FontSize: 11, FlexShrink: 0},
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
					core.Text{
						ContentFunc:   preview,
						MaxLines:      1,
						EllipsizeMode: core.EllipsizeTail,
						Style:         core.Style{FontSize: 12},
						StyleFunc: func() core.Style {
							if isSelected() {
								return core.Style{Color: app.Theme.SidebarSelectedMuted()}
							}
							return core.Style{Color: colors.Muted()}
						},
					},
				},
			},
		},
	}
}

func chatDetailContent(
	cx *core.Scope,
	app *state.AppState,
	currentUserID func() string,
) core.Node {
	colors := ui.ColorsOf(cx)
	var msgScrollRef core.Ref
	showMsgScrollBottom := core.NewSignal(cx, false)
	lastChatID := ""
	lastTailID := ""
	wasEmpty := true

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
			msgScrollRef.ScrollToEnd(false)
		}
	})

	contentPadding := core.Edges{
		Top:    ui.ShellHeaderHeight(cx) + 12,
		Left:   16,
		Right:  16,
		Bottom: 84,
	}

	scrollChildren := []core.Node{
		core.Show{
			When: app.HasMoreMessages.Get,
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{AlignItems: core.AlignCenter},
					Children: []core.Node{
						ui.Button{
							Text:    "加载更早消息",
							Variant: ui.ButtonSecondary,
							Size:    ui.SizeSmall,
							Busy:    app.IsLoadingMessages.Get,
							OnPress: func() {
								if c := app.SelectedChat.Get(); c != nil {
									app.LoadMessages(c.ChatID, false)
								}
							},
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
		core.Each(app.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
			func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
				return messageBubble(cx, app, item, index, currentUserID)
			},
		),
	}

	onMsgScroll := func(ev core.ScrollEvent) {
		if !ev.Stale {
			distFromBottom := ev.ContentSize.Height - ev.Size.Height - ev.Offset.Y
			showMsgScrollBottom.Set(distFromBottom > scrollButtonThreshold)
		}
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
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
						Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
						Children: []core.Node{
							core.Scroll{
								Ref:      &msgScrollRef,
								TestID:   "chat-message-scroll",
								Style:    core.Style{FlexGrow: 1, FlexShrink: 1},
								OnScroll: onMsgScroll,
								Children: []core.Node{
									core.View{
										Style:    core.Style{Padding: contentPadding, Gap: 4},
										Children: scrollChildren,
									},
								},
							},
							floatingScrollButtonAt(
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

func inspectorPanel(cx *core.Scope, app *state.AppState, currentUserName, currentUserID func() string) core.Node {
	colors := ui.ColorsOf(cx)
	return ui.ScrollView{
		Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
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
							inspectorRow(cx, "会话名称", c.DisplayName(currentUserName(), currentUserID())),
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
								Style:       core.Style{FlexGrow: 1, FlexShrink: 1},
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
												Text:    u.Name + "  (" + u.Email + ")",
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
