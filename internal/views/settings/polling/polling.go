package polling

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

var (
	activeIntervalPresets     = []int{3, 5, 10, 15, 30, 60}
	backgroundIntervalPresets = []int{15, 30, 60, 120, 300}
	chatListIntervalPresets   = []int{10, 15, 30, 60, 120}
	inactiveCheckPresets      = []int{0, 2, 3, 5, 8}
)

// Summary returns a short polling interval status for Settings rows.
func Summary(cfg models.PollingConfig) string {
	return cfg.Summary()
}

// Page renders the adaptive Message Polling & Sync settings page.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	updateCfg := func(mut func(*models.PollingConfig)) {
		cfg := app.PollingConfig.Get().Normalize()
		mut(&cfg)
		app.UpdatePollingConfig(cfg)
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

	return core.View{
		TestID: "settings-polling-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			// Master Toggle & Sync Status Card
			card(
				components.SwitchRow(
					app,
					lucide.RefreshCw,
					"自动轮询同步消息",
					"基于本地 SQLite 增量时间戳 (start_time) 拉取新消息，显著降低请求量与流量消耗",
					"switch-polling-enabled",
					func() bool { return app.PollingConfig.Get().Enabled },
					func(v bool) { updateCfg(func(c *models.PollingConfig) { c.Enabled = v }) },
				),
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding:        core.Symmetric(10, 16),
						Gap:            10,
					},
					Children: []core.Node{
						core.View{
							Style: core.Style{Gap: 2, FlexShrink: core.Shrink(1)},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if app.IsPolling.Get() {
											return "正在增量同步中..."
										}
										ts := app.LastPollAt.Get()
										if ts.IsZero() {
											return "尚未完成本轮同步"
										}
										return "上次同步：" + ts.Format("15:04:05")
									},
									Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
								},
								core.Show{
									When: func() bool { return app.PollError.Get() != "" },
									Then: func(cx *core.Scope) core.Node {
										return core.Text{
											ContentFunc: func() string { return "最近错误（已自动退避）：" + app.PollError.Get() },
											MaxLines:    2,
											Style:       core.Style{FontSize: 11},
											StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Danger()} },
										}
									},
								},
							},
						},
						ui.Button{
							Text:    "立即同步",
							Icon:    lucide.RefreshCw,
							Variant: ui.ButtonSecondary,
							Size:    ui.SizeSmall,
							Busy:    app.IsPolling.Get,
							TestID:  "btn-polling-sync-now",
							OnPress: app.PollNow,
						},
					},
				},
			),

			// Foreground & Background Intervals
			sectionTitle("轮询时间间隔"),
			card(
				intervalControlRow(
					app,
					"前台轮询间隔",
					"窗口激活时当前会话增量同步的间隔，支持滑块或快捷预设",
					activeIntervalPresets,
					"polling-active",
					func() int { return app.PollingConfig.Get().Normalize().ActiveIntervalSeconds },
					func(sec int) {
						updateCfg(func(c *models.PollingConfig) {
							c.ActiveIntervalSeconds = sec
							if c.BackgroundIntervalSeconds < sec {
								c.BackgroundIntervalSeconds = sec
							}
							if c.ChatListIntervalSeconds < sec {
								c.ChatListIntervalSeconds = sec
							}
						})
					},
				),
				intervalControlRow(
					app,
					"后台 / 最小化轮询间隔",
					"应用最小化或在后台运行时自动放慢频率以省电和减少 API 限流风险",
					backgroundIntervalPresets,
					"polling-bg",
					func() int { return app.PollingConfig.Get().Normalize().BackgroundIntervalSeconds },
					func(sec int) {
						updateCfg(func(c *models.PollingConfig) { c.BackgroundIntervalSeconds = sec })
					},
				),
				intervalControlRow(
					app,
					"会话列表同步间隔",
					"检测其他会话新动态与排序变更的最小间隔（已缓存会话自动复用元数据，无需重复拉取详情）",
					chatListIntervalPresets,
					"polling-chatlist",
					func() int { return app.PollingConfig.Get().Normalize().ChatListIntervalSeconds },
					func(sec int) {
						updateCfg(func(c *models.PollingConfig) { c.ChatListIntervalSeconds = sec })
					},
				),
			),

			// Inactive chat discovery cap
			sectionTitle("后台新消息发现"),
			card(
				inactiveChatsControlRow(
					app,
					func() int { return app.PollingConfig.Get().Normalize().CheckTopInactiveChats },
					func(n int) {
						updateCfg(func(c *models.PollingConfig) { c.CheckTopInactiveChats = n })
					},
				),
			),
		},
	}
}

func intervalControlRow(
	app *state.AppState,
	title, desc string,
	presets []int,
	testIDPrefix string,
	currentSec func() int,
	onSelect func(int),
) core.Node {
	stepIndex := func() float64 {
		cur := currentSec()
		for i, v := range presets {
			if v == cur {
				return float64(i)
			}
		}
		best := 0
		for i, v := range presets {
			if v <= cur {
				best = i
			}
		}
		return float64(best)
	}

	chips := make([]core.Node, 0, len(presets))
	for _, s := range presets {
		sec := s
		chips = append(chips, pollChip(
			app,
			formatSecondsLabel(sec),
			fmt.Sprintf("%s-%d", testIDPrefix, sec),
			func() bool { return currentSec() == sec },
			func() { onSelect(sec) },
		))
	}

	return core.View{
		Style: core.Style{Padding: core.Symmetric(12, 16), Gap: 8},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
				Children: []core.Node{
					core.Text{
						Content:   title,
						Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					core.Text{
						ContentFunc: func() string { return formatSecondsLabel(currentSec()) },
						Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
						StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
					},
				},
			},
			ui.Slider{
				Min:    0,
				Max:    float64(len(presets) - 1),
				Step:   1,
				Value:  stepIndex,
				Label:  title,
				TestID: "slider-" + testIDPrefix,
				OnChange: func(v float64) {
					idx := int(math.Round(v))
					if idx < 0 {
						idx = 0
					}
					if idx >= len(presets) {
						idx = len(presets) - 1
					}
					onSelect(presets[idx])
				},
				Style: core.Style{Width: core.Pct(100)},
			},
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6},
				Children: chips,
			},
			core.Text{
				Content:   desc,
				Style:     core.Style{FontSize: 11},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
		},
	}
}

func inactiveChatsControlRow(app *state.AppState, current func() int, onSelect func(int)) core.Node {
	labelFor := func(n int) string {
		if n <= 0 {
			return "仅当前会话"
		}
		return fmt.Sprintf("前 %d 个会话", n)
	}
	chips := make([]core.Node, 0, len(inactiveCheckPresets))
	for _, v := range inactiveCheckPresets {
		n := v
		chips = append(chips, pollChip(
			app,
			labelFor(n),
			fmt.Sprintf("polling-inactive-%d", n),
			func() bool { return current() == n },
			func() { onSelect(n) },
		))
	}
	return core.View{
		Style: core.Style{Padding: core.Symmetric(12, 16), Gap: 8},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8},
				Children: []core.Node{
					core.Text{
						Content:   "每轮检查的非当前活跃会话数",
						Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
					},
					core.Text{
						ContentFunc: func() string { return labelFor(current()) },
						Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
						StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
					},
				},
			},
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6},
				Children: chips,
			},
			core.Text{
				Content:   "用于在后台发现其他会话的新消息并触发系统通知与未读角标；设为 0 可将请求数降至最低。",
				Style:     core.Style{FontSize: 11},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
		},
	}
}

func pollChip(app *state.AppState, label, testID string, selected func() bool, onPress func()) core.Node {
	return core.View{
		Role:   core.RoleButton,
		TestID: testID,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Padding:        core.Symmetric(5, 11),
			CornerRadius:   999,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			if selected() {
				return core.Style{Background: app.Theme.Accent()}
			}
			return core.Style{Background: app.Theme.TrackMuted()}
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style {
					if selected() {
						return core.Style{Color: app.Theme.OnAccent()}
					}
					return core.Style{Color: app.Theme.Text()}
				},
			},
		},
	}
}

func formatSecondsLabel(sec int) string {
	if sec >= 60 && sec%60 == 0 {
		return fmt.Sprintf("%d 分钟", sec/60)
	}
	return fmt.Sprintf("%d 秒", sec)
}
