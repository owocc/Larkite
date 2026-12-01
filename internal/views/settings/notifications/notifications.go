package notifications

import (
	"fmt"
	"math"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// Summary returns a concise label for Settings rows.
func Summary(cfg models.NotificationConfig) string {
	return cfg.Summary()
}

// Page renders the Telegram-style Notifications & Sounds settings page.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	app.RefreshNotificationPermission()

	updateCfg := func(mut func(*models.NotificationConfig)) {
		cfg := app.NotificationConfig.Get().Normalize()
		mut(&cfg)
		app.UpdateNotificationConfig(cfg)
	}

	sectionTitle := func(text string) core.Node {
		return core.Text{
			Content:   text,
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
			StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
		}
	}

	card := func(children ...core.Node) core.Node {
		return core.View{
			Style: core.Style{
				CornerRadius: 16,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				return core.Style{Background: app.Theme.Inset()}
			},
			Children: children,
		}
	}

	permBadgeText := func() string {
		switch app.NotificationPermission.Get() {
		case core.NotificationsGranted:
			return "已授权"
		case core.NotificationsDenied:
			return "已在系统设置中拒绝"
		case core.NotificationsUnavailable:
			return "当前运行方式不可用"
		default:
			return "未请求权限"
		}
	}

	permBadgeVariant := func() ui.BadgeVariant {
		switch app.NotificationPermission.Get() {
		case core.NotificationsGranted:
			return ui.BadgeSuccess
		case core.NotificationsDenied:
			return ui.BadgeDanger
		default:
			return ui.BadgeWarn
		}
	}

	soundOptions := models.AvailableNotificationSounds()
	soundRows := make([]core.Node, 0, len(soundOptions))
	for _, opt := range soundOptions {
		item := opt
		hovered := core.NewSignal(cx, false)
		soundRows = append(soundRows, core.View{
			Role:   core.RoleButton,
			TestID: "notif-sound-opt-" + string(item.Tone),
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnPress: func(core.PressEvent) {
				updateCfg(func(c *models.NotificationConfig) {
					c.SoundTone = item.Tone
					if item.Tone == models.SoundToneNone {
						c.SoundEnabled = false
					} else {
						c.SoundEnabled = true
					}
				})
				if item.Tone != models.SoundToneNone && item.Tone != models.SoundToneSystem {
					app.PreviewNotificationTone(item.Tone)
				}
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(10, 16),
				Gap:            12,
			},
			StyleFunc: func() core.Style {
				if hovered.Get() {
					return core.Style{Background: app.Theme.Hover()}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexShrink: core.Shrink(1)},
					Children: []core.Node{
						core.View{
							Style: core.Style{Width: core.Pt(18), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
							Children: []core.Node{
								core.Show{
									When: func() bool { return app.NotificationConfig.Get().Normalize().SoundTone == item.Tone },
									Then: func(cx *core.Scope) core.Node {
										return core.Icon{
											SVG:       lucide.Check(),
											Style:     core.Style{FontSize: 16},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
										}
									},
								},
							},
						},
						core.View{
							Style: core.Style{Gap: 1, FlexShrink: core.Shrink(1)},
							Children: []core.Node{
								core.Text{
									Content:   item.Label,
									Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
								},
								core.Text{
									Content:   item.Desc,
									Style:     core.Style{FontSize: 11},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
								},
							},
						},
					},
				},
				core.Show{
					When: func() bool {
						return item.Tone != models.SoundToneNone && item.Tone != models.SoundToneSystem
					},
					Then: func(cx *core.Scope) core.Node {
						return ui.Button{
							Text:    "试听",
							Icon:    lucide.Play,
							Variant: ui.ButtonGhost,
							Size:    ui.SizeSmall,
							TestID:  "btn-preview-sound-" + string(item.Tone),
							OnPress: func() {
								app.PreviewNotificationTone(item.Tone)
							},
						}
					},
				},
			},
		})
	}

	return core.View{
		TestID: "settings-notifications-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			// System Permission & Quick Test Card
			card(
				core.View{
					Style: core.Style{Padding: core.All(16), Gap: 10},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
							Children: []core.Node{
								core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
									Children: []core.Node{
										core.Icon{
											SVG:       lucide.Bell(),
											Style:     core.Style{FontSize: 18},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
										},
										core.Text{
											Content:   "系统通知状态",
											Style:     core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
										},
									},
								},
								core.Dynamic(func(cx *core.Scope) core.Node {
									return ui.Badge{
										Text:    permBadgeText(),
										Variant: permBadgeVariant(),
									}
								}),
							},
						},
						core.Text{
							Content:   "新消息到达时调用操作系统原生通知中心提醒，并支持点击通知直接跳转到对应会话。",
							Style:     core.Style{FontSize: 12, LineHeight: 17},
							StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
						},
						core.View{
							Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8, Margin: core.Edges{Top: 2}},
							Children: []core.Node{
								core.Show{
									When: func() bool {
										return app.NotificationPermission.Get() != core.NotificationsGranted
									},
									Then: func(cx *core.Scope) core.Node {
										return ui.Button{
											Text:    "请求通知权限",
											Icon:    lucide.Bell,
											Variant: ui.ButtonPrimary,
											Size:    ui.SizeSmall,
											TestID:  "btn-notification-request-perm",
											OnPress: func() {
												app.RequestNotificationPermission(func(p core.NotificationPermission) {
													if p == core.NotificationsGranted {
														app.Notify("通知权限已开启", "现在可以正常接收系统通知提醒", ui.ToastSuccess)
													} else if p == core.NotificationsDenied {
														app.Notify("通知权限被拒绝", "请在系统设置中允许 Larkite 发送通知", ui.ToastWarning)
													} else {
														app.Notify("通知不可用", "请以打包应用 (.app/.exe) 方式运行以启用系统通知", ui.ToastInfo)
													}
												})
											},
										}
									},
								},
								ui.Button{
									Text:    "发送测试通知",
									Icon:    lucide.Volume2,
									Variant: ui.ButtonSecondary,
									Size:    ui.SizeSmall,
									TestID:  "btn-notification-test",
									OnPress: app.SendTestNotification,
								},
							},
						},
					},
				},
			),

			// Global Notification Switches
			sectionTitle("全局通知"),
			card(
				components.SwitchRow(
					app,
					lucide.Bell,
					"启用系统通知",
					"接收新消息时向系统通知中心发送提醒横幅",
					"switch-notif-enabled",
					func() bool { return app.NotificationConfig.Get().Enabled },
					func(v bool) {
						updateCfg(func(c *models.NotificationConfig) { c.Enabled = v })
						if v && app.NotificationPermission.Get() == core.NotificationsNotAsked {
							app.RequestNotificationPermission(nil)
						}
					},
				),
				components.SwitchRow(
					app,
					lucide.BellOff,
					"当前会话免打扰",
					"窗口处于前台时，不对正在查看的当前会话弹出通知",
					"switch-notif-mute-active",
					func() bool { return app.NotificationConfig.Get().MuteActiveChat },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.MuteActiveChat = v }) },
				),
				components.SwitchRow(
					app,
					lucide.Activity,
					"前台运行时提醒其他会话",
					"关闭后仅在应用最小化或切到后台时弹出系统通知",
					"switch-notif-foreground",
					func() bool { return app.NotificationConfig.Get().NotifyInForeground },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.NotifyInForeground = v }) },
				),
			),

			// Telegram-style Category Controls
			sectionTitle("消息类型"),
			card(
				components.SwitchRow(
					app,
					lucide.MessageSquare,
					"私聊消息通知",
					"接收一对一私聊新消息通知",
					"switch-notif-private",
					func() bool { return app.NotificationConfig.Get().PrivateChats },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.PrivateChats = v }) },
				),
				components.SwitchRow(
					app,
					lucide.Users,
					"群聊消息通知",
					"接收群组会话新消息通知",
					"switch-notif-group",
					func() bool { return app.NotificationConfig.Get().GroupChats },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.GroupChats = v }) },
				),
				components.SwitchRow(
					app,
					lucide.AtSign,
					"@提及 始终提醒",
					"即使关闭群聊通知，在群内被 @我 或 @所有人 时仍然发送通知",
					"switch-notif-mentions",
					func() bool { return app.NotificationConfig.Get().MentionsAlwaysNotify },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.MentionsAlwaysNotify = v }) },
				),
			),

			// Telegram-style Privacy / Preview Controls
			sectionTitle("通知预览与角标"),
			card(
				components.SwitchRow(
					app,
					lucide.User,
					"显示发送者名称",
					"在通知标题中显示发送人或群聊名称",
					"switch-notif-show-name",
					func() bool { return app.NotificationConfig.Get().ShowSenderName },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.ShowSenderName = v }) },
				),
				components.SwitchRow(
					app,
					lucide.Eye,
					"显示消息正文预览",
					"关闭后通知内容将隐藏为“你收到了一条新消息”以保护隐私",
					"switch-notif-show-preview",
					func() bool { return app.NotificationConfig.Get().ShowMessagePreview },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.ShowMessagePreview = v }) },
				),
				components.SwitchRow(
					app,
					lucide.CircleDot,
					"应用图标未读角标",
					"在 Dock / 任务栏 / 桌面图标上同步显示未读计数",
					"switch-notif-badge",
					func() bool { return app.NotificationConfig.Get().BadgeEnabled },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.BadgeEnabled = v }) },
				),
				components.SwitchRow(
					app,
					lucide.Hash,
					"角标按未读会话数统计",
					"开启时统计有未读消息的会话数量；关闭时统计全部未读消息条数",
					"switch-notif-badge-chats",
					func() bool { return app.NotificationConfig.Get().CountUnreadChats },
					func(v bool) { updateCfg(func(c *models.NotificationConfig) { c.CountUnreadChats = v }) },
				),
			),

			// Telegram-style Sound & Tone Controls
			sectionTitle("通知声音"),
			card(
				components.SwitchRow(
					app,
					lucide.Volume2,
					"播放提示音",
					"收到符合条件的通知时播放声音提示",
					"switch-notif-sound",
					func() bool { return app.NotificationConfig.Get().SoundEnabled },
					func(v bool) {
						updateCfg(func(c *models.NotificationConfig) {
							c.SoundEnabled = v
							if v && c.SoundTone == models.SoundToneNone {
								c.SoundTone = models.SoundToneNote
							}
						})
					},
				),
				core.Show{
					When: func() bool {
						c := app.NotificationConfig.Get().Normalize()
						return c.SoundEnabled && c.SoundTone != models.SoundToneNone && c.SoundTone != models.SoundToneSystem
					},
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{Padding: core.Symmetric(8, 16), Gap: 6},
							Children: []core.Node{
								core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
									Children: []core.Node{
										core.Text{
											Content:   "提示音音量",
											Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
										},
										core.Text{
											ContentFunc: func() string {
												v := app.NotificationConfig.Get().Normalize().SoundVolume
												return fmt.Sprintf("%d%%", int(math.Round(float64(v)*100)))
											},
											Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Accent()} },
										},
									},
								},
								ui.Slider{
									Min:    0.1,
									Max:    1.0,
									Step:   0.05,
									Label:  "提示音音量",
									TestID: "slider-notif-volume",
									Value: func() float64 {
										return float64(app.NotificationConfig.Get().Normalize().SoundVolume)
									},
									OnChange: func(v float64) {
										updateCfg(func(c *models.NotificationConfig) {
											c.SoundVolume = float32(v)
										})
									},
									Style: core.Style{Width: core.Pct(100)},
								},
							},
						}
					},
				},
				core.View{Children: soundRows},
			),
		},
	}
}
