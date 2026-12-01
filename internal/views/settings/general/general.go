package general

import (
	"strings"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/network"
	"github.com/larkite/larkite/internal/views/settings/polling"
	"github.com/larkite/larkite/internal/views/settings/powersaving"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// PrivacySummary returns a concise description of the current privacy mode configuration.
func PrivacySummary(cfg models.GeneralConfig) string {
	if !cfg.PrivacyMode {
		return "已关闭"
	}
	var extras []string
	if cfg.PrivacyHideMessages {
		extras = append(extras, "消息")
	}
	if cfg.PrivacyHideAvatars {
		extras = append(extras, "头像")
	}
	if cfg.PrivacyHideMessageImages {
		extras = append(extras, "图片")
	}
	if len(extras) == 0 {
		return "已开启 · 隐藏名称"
	}
	return "已开启 · 名称/" + strings.Join(extras, "/")
}

// Page renders the General Settings subpage with nested routes such as Privacy, Power Saving, Network, and Polling.
func Page(cx *core.Scope, app *state.AppState, onOpenPowerSaving func(), onOpenNetwork func(), onOpenExtra ...func()) core.Node {
	var openPolling func()
	if len(onOpenExtra) > 0 {
		openPolling = onOpenExtra[0]
	}
	var openPrivacy func()
	if len(onOpenExtra) > 1 {
		openPrivacy = onOpenExtra[1]
	}
	children := []core.Node{
		core.Text{
			Content:   "隐私模式",
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
			StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
		},
		core.View{
			Style: core.Style{
				CornerRadius: 16,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Background: app.Theme.Inset(),
				}
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding:        core.Edges{Right: 16},
						Gap:            8,
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
							Children: []core.Node{
								components.NavRow(cx, app, lucide.EyeOff, "隐私模式", func() string {
									return PrivacySummary(app.GeneralConfig.Get())
								}, "nav-settings-privacy", openPrivacy),
							},
						},
						ui.Switch{
							Checked:  app.PrivacyModeEnabled,
							OnChange: app.SetPrivacyMode,
							Size:     ui.SizeSmall,
							Variant:  components.SwitchVariant(app),
							Label:    "隐私模式",
							TestID:   "switch-general-privacy-mode",
						},
					},
				},
			},
		},
		core.Text{
			Content:   "电池与节能",
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
			StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
		},
		core.View{
			Style: core.Style{
				CornerRadius: 16,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Background: app.Theme.Inset(),
				}
			},
			Children: []core.Node{
				components.NavRow(cx, app, lucide.BatteryCharging, "电池与动画", func() string {
					return powersaving.Summary(app.PowerSavingConfig.Get())
				}, "nav-settings-power-saving", onOpenPowerSaving),
			},
		},
		core.Text{
			Content:   "消息同步与轮询",
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
			StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
		},
		core.View{
			Style: core.Style{
				CornerRadius: 16,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Background: app.Theme.Inset(),
				}
			},
			Children: []core.Node{
				components.NavRow(cx, app, lucide.RefreshCw, "消息轮询与同步", func() string {
					return polling.Summary(app.PollingConfig.Get())
				}, "nav-settings-polling", openPolling),
			},
		},
		core.Text{
			Content:   "网络与连接",
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
			StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
		},
		core.View{
			Style: core.Style{
				CornerRadius: 16,
				Overflow:     core.Hidden,
			},
			StyleFunc: func() core.Style {
				return core.Style{
					Background: app.Theme.Inset(),
				}
			},
			Children: []core.Node{
				components.NavRow(cx, app, lucide.Globe, "网络与代理", func() string {
					return network.Label(app.NetworkConfig.Get().ProxyMode)
				}, "nav-settings-network", onOpenNetwork),
			},
		},
	}

	if cx.Env().OS() == core.OSAndroid {
		children = append(children,
			core.Text{
				Content:   "Android 交互",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.View{
				Style: core.Style{
					CornerRadius: 16,
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background: app.Theme.Inset(),
					}
				},
				Children: []core.Node{
					components.SwitchRow(
						app,
						lucide.ArrowLeft,
						"预见式返回 (Predictive Back)",
						"开启后在二级页面支持 Android 系统侧滑预览返回上一页",
						"switch-general-predictive-back",
						app.PredictiveBackEnabled,
						app.SetPredictiveBack,
					),
				},
			},
		)
	}

	return core.View{
		TestID:   "settings-general-page",
		Style:    core.Style{Padding: core.All(18), Gap: 12},
		Children: children,
	}
}

// PrivacyPage renders the Privacy Mode secondary configuration page.
func PrivacyPage(cx *core.Scope, app *state.AppState) core.Node {
	return core.View{
		TestID: "settings-privacy-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "隐私模式",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.View{
				Style: core.Style{
					CornerRadius: 16,
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: app.Theme.Inset()}
				},
				Children: []core.Node{
					components.SwitchRow(
						app,
						lucide.EyeOff,
						"开启隐私模式",
						"一键隐藏所有人的名称，开启后名称文本用符号占位，并可配置下方细项",
						"switch-privacy-mode",
						app.PrivacyModeEnabled,
						app.SetPrivacyMode,
					),
				},
			},
			core.Show{
				When: app.PrivacyModeEnabled,
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						Style: core.Style{Gap: 12},
						Children: []core.Node{
							core.Text{
								Content:   "隐私占位细项",
								Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Margin: core.Edges{Top: 4}},
								StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
							},
							core.View{
								Style: core.Style{
									CornerRadius: 16,
									Overflow:     core.Hidden,
								},
								StyleFunc: func() core.Style {
									return core.Style{Background: app.Theme.Inset()}
								},
								Children: []core.Node{
									components.SwitchRow(
										app,
										lucide.MessageSquareOff,
										"同时隐藏消息内容",
										"开启后所有消息文本也将用符号占位",
										"switch-general-privacy-hide-messages",
										app.PrivacyHideMessagesOption,
										app.SetPrivacyHideMessages,
									),
									components.SwitchRow(
										app,
										lucide.UserX,
										"隐藏头像",
										"开启后所有用户与会话头像将用占位符显示",
										"switch-general-privacy-hide-avatars",
										app.PrivacyHideAvatarsOption,
										app.SetPrivacyHideAvatars,
									),
									components.SwitchRow(
										app,
										lucide.ImageOff,
										"隐藏消息图片",
										"开启后消息中的图片将用占位符显示",
										"switch-general-privacy-hide-message-images",
										app.PrivacyHideMessageImagesOption,
										app.SetPrivacyHideMessageImages,
									),
								},
							},
						},
					}
				},
			},
		},
	}
}
