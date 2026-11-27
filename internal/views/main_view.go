package views

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// MainView renders the primary master-detail Larkite workspace using ui.SidebarShell.
func MainView(cx *core.Scope, app *state.AppState) core.Node {
	colors := ui.ColorsOf(cx)
	composerText := core.NewSignal(cx, "")
	addChatInput := core.NewSignal(cx, "")
	addChatError := core.NewSignal(cx, "")
	isOpeningChat := core.NewSignal(cx, false)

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

	sendComposer := func() {
		txt := composerText.Get()
		if txt == "" {
			return
		}
		app.SendTextMessage(txt, func(err error) {
			if err == nil {
				composerText.Set("")
			}
		})
	}

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1},
		Children: []core.Node{
			ui.SidebarShell{
				Open:              app.SidebarOpen.Get,
				OnOpenChange:      app.SidebarOpen.Set,
				ToggleLabel:       "切换侧边栏",
				DefaultWidth:      290,
				MinWidth:          240,
				MaxWidth:          400,
				RightOpen:         app.ShowInspector.Get,
				OnRightOpenChange: app.ShowInspector.Set,
				RightToggleLabel:  "群组详情",
				RightDefaultWidth: 300,
				RightMinWidth:     240,
				RightMaxWidth:     420,
				SidebarActions: []core.Node{
					ui.IconButton{
						Icon:    lucide.Plus,
						Label:   "按 Chat ID 打开会话",
						Variant: ui.IconButtonGhost,
						OnPress: func() {
							addChatError.Set("")
							app.ShowAddChatDialog.Set(true)
						},
					},
					ui.IconButton{
						Icon:    lucide.RefreshCw,
						Label:   "刷新会话列表",
						Variant: ui.IconButtonGhost,
						OnPress: func() { app.LoadChats(true) },
					},
				},
				Sidebar: []core.Node{
					// Search & Filter header
					core.View{
						Style: core.Style{Padding: core.Symmetric(8, 10), Gap: 8},
						Children: []core.Node{
							ui.Input{
								Value:       app.SearchQuery.Get,
								OnChange:    app.SearchQuery.Set,
								Placeholder: "搜索群名称、描述或 Chat ID...",
								Role:        core.RoleSearchField,
								Style:       core.Style{Width: core.Pct(100)},
							},
							ui.Tabs[models.ChatFilterMode]{
								Variant:  ui.TabsSegmented,
								Equal:    true,
								Size:     ui.SizeSmall,
								Value:    app.FilterMode.Get,
								OnChange: app.FilterMode.Set,
								Options: []ui.Option[models.ChatFilterMode]{
									{Value: models.ChatFilterAll, Label: "全部"},
									{Value: models.ChatFilterP2P, Label: "私聊"},
									{Value: models.ChatFilterGroup, Label: "群聊"},
									{Value: models.ChatFilterExternal, Label: "外部"},
								},
							},
						},
					},
					// Chat List
					core.Show{
						When: func() bool { return app.IsLoadingChat.Get() && len(app.Chats.Get()) == 0 },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 10},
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
									return ui.ScrollView{
										Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
										ContentStyle: core.Style{Padding: core.Symmetric(4, 8), Gap: 4},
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
									}
								},
							}
						},
					},
				},
				SidebarFooter: []core.Node{
					core.View{
						Style: core.Style{
							Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween,
							Padding: core.Symmetric(8, 10), Borders: core.Edges{Top: 1}, BorderColor: colors.Line(), Width: core.Pct(100),
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexShrink: 1},
								Children: []core.Node{
									ui.Avatar{
										Name:  currentUserName(),
										Image: avatarSource(currentUserAvatar()),
										Size:  28,
									},
									core.View{
										Style: core.Style{FlexShrink: 1},
										Children: []core.Node{
											core.Text{
												ContentFunc: currentUserName,
												MaxLines:    1,
												Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
											},
											core.Text{
												ContentFunc: func() string {
													if sess := app.Session.Get(); sess != nil {
														return sess.TokenType.DisplayName()
													}
													return ""
												},
												MaxLines: 1,
												Style:    core.Style{FontSize: 10, Color: colors.Muted()},
											},
										},
									},
								},
							},
							core.View{
								Style: core.Style{Direction: core.Row, Gap: 2},
								Children: []core.Node{
									ui.IconButton{
										Icon:    lucide.Terminal,
										Label:   "OpenAPI 调试台",
										Variant: ui.IconButtonGhost,
										OnPress: func() { app.ShowDebug.Set(true) },
									},
									ui.IconButton{
										Icon:    lucide.Settings,
										Label:   "设置",
										Variant: ui.IconButtonGhost,
										TestID:  "btn-main-settings",
										OnPress: func() {
											log.Printf("[Larkite] MainView settings button pressed")
											OpenSettingsWindow(app)
										},
									},
								},
							},
						},
					},
				},
				Header: []core.Node{
					core.Show{
						When: func() bool { return app.SelectedChat.Get() != nil },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string {
											if c := app.SelectedChat.Get(); c != nil {
												return c.DisplayName(currentUserName(), currentUserID())
											}
											return "Larkite"
										},
										MaxLines: 1,
										Style:    core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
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
							return core.Text{Content: "Larkite", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold}}
						},
					},
				},
				Actions: []core.Node{
					core.Show{
						When: func() bool { return app.SelectedChat.Get() != nil },
						Then: func(cx *core.Scope) core.Node {
							return ui.IconButton{
								Icon:    lucide.RefreshCw,
								Label:   "刷新消息",
								Variant: ui.IconButtonGhost,
								OnPress: func() {
									if c := app.SelectedChat.Get(); c != nil {
										app.LoadMessages(c.ChatID, true)
									}
								},
							}
						},
					},
				},
				Content: []core.Node{
					core.Show{
						When: func() bool { return app.SelectedChat.Get() == nil },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 10, Padding: core.All(32)},
								Children: []core.Node{
									core.Icon{SVG: lucide.MessageSquare(), Style: core.Style{FontSize: 40, Color: colors.Muted()}},
									core.Text{Content: "选择一个会话开始浏览与沟通", Style: core.Style{FontSize: 15, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
									core.Text{Content: "支持群聊、私聊消息查看、发送、回复与撤回", Style: core.Style{FontSize: 12, Color: colors.Faint()}},
								},
							}
						},
						Else: func(cx *core.Scope) core.Node {
							return chatDetailContent(cx, app, composerText, sendComposer, currentUserID)
						},
					},
				},
				RightHeader: []core.Node{
					core.Text{Content: "会话详情", Style: core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold}},
				},
				Right: []core.Node{
					inspectorPanel(cx, app, currentUserName, currentUserID),
				},
			},

			// Modals & Toasts
			DebugDialog(cx, app),
			addChatDialog(cx, app, addChatInput, addChatError, isOpeningChat),
			ui.Toasts{Toaster: app.Toaster, Placement: ui.ToastTop},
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

	isSelected := func() bool {
		sel := app.SelectedChat.Get()
		return sel != nil && sel.ChatID == item().ChatID
	}

	preview := func() string {
		if msg, ok := app.LastMessages.Get()[item().ChatID]; ok {
			return msg.ParseContent()
		}
		if item().Description != "" {
			return item().Description
		}
		return item().ModeDescription()
	}

	return core.View{
		Role: core.RoleButton,
		OnPress: func(core.PressEvent) {
			v := item()
			app.SelectChat(&v)
		},
		StyleFunc: func() core.Style {
			bg := core.Transparent
			if isSelected() {
				bg = colors.AccentFill()
			}
			return core.Style{
				Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10,
				Padding: core.Symmetric(8, 10), CornerRadius: 8, Background: bg,
			}
		},
		Children: []core.Node{
			ui.Avatar{Name: displayName, Image: avatarSource(c.Avatar), Size: 34},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, Gap: 2},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 4},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									return item().DisplayName(currentUserName(), currentUserID())
								},
								MaxLines: 1,
								StyleFunc: func() core.Style {
									col := colors.Text()
									if isSelected() {
										col = colors.OnAccent()
									}
									return core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: col, FlexShrink: 1}
								},
							},
							core.Show{
								When: func() bool { return item().IsP2P() },
								Then: func(cx *core.Scope) core.Node {
									return ui.Badge{Text: "私聊", Variant: ui.BadgeAccent}
								},
							},
						},
					},
					core.Text{
						ContentFunc: preview,
						MaxLines:    1,
						StyleFunc: func() core.Style {
							col := colors.Muted()
							if isSelected() {
								col = colors.OnAccent()
							}
							return core.Style{FontSize: 11, Color: col}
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
	composerText *core.Signal[string],
	sendComposer func(),
	currentUserID func() string,
) core.Node {
	colors := ui.ColorsOf(cx)
	var msgScrollRef core.Ref
	lastChatID := ""
	lastTailID := ""
	wasEmpty := true

	cx.Effect(func() {
		chat := app.SelectedChat.Get()
		msgs := app.Messages.Get()
		loading := app.IsLoadingMessages.Get()
		if chat == nil || len(msgs) == 0 {
			wasEmpty = true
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

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1},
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
					return ui.ScrollView{
						Ref:          &msgScrollRef,
						Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
						ContentStyle: core.Style{Padding: core.All(16), Gap: 10},
						Children: []core.Node{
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
								func(cx *core.Scope, item func() models.MessageItem, _ func() int) core.Node {
									return messageBubble(cx, app, item, currentUserID)
								},
							),
						},
					}
				},
			},

			// Reply indicator
			core.Show{
				When: func() bool { return app.ReplyingTo.Get() != nil },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{
							Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween,
							Padding: core.Symmetric(6, 14), Background: colors.Inset(),
							Borders: core.Edges{Top: 1}, BorderColor: colors.Line(),
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string {
									if r := app.ReplyingTo.Get(); r != nil {
										return "正在回复: " + r.ParseContent()
									}
									return ""
								},
								MaxLines: 1,
								Style:    core.Style{FontSize: 12, Color: colors.Muted(), FlexShrink: 1},
							},
							ui.Button{
								Text:    "取消",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								OnPress: func() { app.ReplyingTo.Set(nil) },
							},
						},
					}
				},
			},

			// Composer Bar
			core.View{
				Style: core.Style{
					Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
					Padding: core.Symmetric(10, 14), Borders: core.Edges{Top: 1}, BorderColor: colors.Line(),
					Background: colors.Surface(),
				},
				Children: []core.Node{
					ui.Input{
						Value:       composerText.Get,
						OnChange:    composerText.Set,
						OnSubmit:    func(string) { sendComposer() },
						Placeholder: "输入消息，按 Enter 发送...",
						Style:       core.Style{FlexGrow: 1, FlexShrink: 1},
						TestID:      "message-composer-input",
					},
					ui.Button{
						Text:      "发送",
						Variant:   ui.ButtonPrimary,
						Busy:      app.IsSendingMessage.Get,
						OnPress:   sendComposer,
						TestID:    "btn-send-message",
					},
				},
			},
		},
	}
}

func messageBubble(cx *core.Scope, app *state.AppState, item func() models.MessageItem, currentUserID func() string) core.Node {
	colors := ui.ColorsOf(cx)
	m := item()
	senderID := ""
	if m.Sender != nil {
		senderID = m.Sender.ID
	}
	isSelf := currentUserID() != "" && senderID == currentUserID()
	senderName := app.ResolveSenderName(senderID)

	align := core.AlignStart
	bubbleBg := colors.Surface()
	textCol := colors.Text()
	if isSelf {
		align = core.AlignEnd
		bubbleBg = colors.AccentFill()
		textCol = colors.OnAccent()
	}

	return core.View{
		Style: core.Style{AlignItems: align, Gap: 3},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
				Children: []core.Node{
					core.Text{Content: senderName, Style: core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, Color: colors.Muted()}},
					core.Text{Content: m.FormattedTime(), Style: core.Style{FontSize: 10, Color: colors.Faint()}},
				},
			},
			core.View{
				Style: core.Style{
					MaxWidth: core.Pct(78), Padding: core.Symmetric(9, 12),
					CornerRadius: 12, Background: bubbleBg,
					BorderColor: colors.Border(), BorderWidth: 1,
				},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return item().ParseContent() },
						Selectable:  core.SelectableOn,
						Style:       core.Style{FontSize: 13, Color: textCol},
					},
				},
			},
			core.Show{
				When: func() bool { return !item().Deleted },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Direction: core.Row, Gap: 6},
						Children: []core.Node{
							ui.Button{
								Text:    "回复",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								OnPress: func() {
									v := item()
									app.ReplyingTo.Set(&v)
								},
							},
							core.Show{
								When: func() bool { return isSelf },
								Then: func(cx *core.Scope) core.Node {
									return ui.Button{
										Text:    "撤回",
										Variant: ui.ButtonGhost,
										Size:    ui.SizeSmall,
										OnPress: func() { app.RecallMessage(item().MessageID) },
									}
								},
							},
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
