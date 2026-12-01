package datastorage

import (
	"fmt"
	"math"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	viewcomp "github.com/larkite/larkite/internal/views/components"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type cacheScope string

const (
	scopeCurrent cacheScope = "current"
	scopeAll     cacheScope = "all"
)

var (
	generalCapacityStepsMB = []int64{256, 512, 1024, 2048, 5120, 10240, 0}
	generalKeepDaysSteps   = []int{3, 7, 30, 0}
	stickerCapacityStepsMB = []int64{128, 256, 512, 1024, 0}
	stickerKeepDaysSteps   = []int{30, 90, 180, 365, 0}
)

var (
	colorImage   = core.RGB(0x3B82F6)
	colorVideo   = core.RGB(0x8B5CF6)
	colorSticker = core.RGB(0xF59E0B)
	colorFile    = core.RGB(0x10B981)
	colorDB      = core.RGB(0x06B6D4)
	colorLink    = core.RGB(0xEC4899)
)

// Summary returns a short storage usage label for navigation rows.
func Summary(stats models.TotalCacheStats) string {
	return models.FormatBytes(stats.TotalBytes())
}

// Page renders the Telegram-inspired Data & Storage Management settings page.
func Page(cx *core.Scope, app *state.AppState, onOpenPolling func()) core.Node {
	app.RefreshCacheStats()

	viewScope := core.NewSignal(cx, scopeCurrent)
	selImages := core.NewSignal(cx, true)
	selVideos := core.NewSignal(cx, true)
	selStickers := core.NewSignal(cx, false) // Stickers default unchecked so user doesn't wipe long-lived emoji cache accidentally.
	selFiles := core.NewSignal(cx, true)
	selLinks := core.NewSignal(cx, false)
	selDB := core.NewSignal(cx, false)
	isClearing := core.NewSignal(cx, false)

	activeAccountID := func() string { return app.ActiveAccountID.Get() }

	accountDisplayName := func(accountID string) string {
		for _, acc := range app.Accounts.Get() {
			if acc.ID == accountID {
				return app.MaskPrivacyName(acc.DisplayName())
			}
		}
		if accountID == "" || accountID == "default" {
			return "默认缓存空间"
		}
		if len(accountID) > 12 {
			return app.MaskPrivacyName("账号 " + accountID[:12] + "…")
		}
		return app.MaskPrivacyName(accountID)
	}

	type displayUsage struct {
		imageBytes   int64
		imageCount   int
		videoBytes   int64
		videoCount   int
		stickerBytes int64
		stickerCount int
		fileBytes    int64
		fileCount    int
		dbBytes      int64
		linkBytes    int64
		chatCount    int
		msgCount     int
	}

	currentUsage := func() displayUsage {
		stats := app.CacheStats.Get()
		if viewScope.Get() == scopeCurrent && activeAccountID() != "" {
			aid := activeAccountID()
			for _, a := range stats.Accounts {
				if a.AccountID == aid {
					return displayUsage{
						imageBytes:   a.ImageBytes,
						imageCount:   a.ImageCount,
						videoBytes:   a.VideoBytes,
						videoCount:   a.VideoCount,
						stickerBytes: a.StickerBytes,
						stickerCount: a.StickerCount,
						fileBytes:    a.FileBytes,
						fileCount:    a.FileCount,
						dbBytes:      a.DBBytes,
						linkBytes:    stats.LinkPreviewBytes,
						chatCount:    a.ChatCount,
						msgCount:     a.MessageCount,
					}
				}
			}
			return displayUsage{linkBytes: stats.LinkPreviewBytes}
		}
		var u displayUsage
		u.imageBytes = stats.TotalImageBytes
		u.videoBytes = stats.TotalVideoBytes
		u.stickerBytes = stats.TotalStickerBytes
		u.fileBytes = stats.TotalFileBytes
		u.dbBytes = stats.TotalDBBytes
		u.linkBytes = stats.LinkPreviewBytes
		u.chatCount = stats.TotalChatCount
		u.msgCount = stats.TotalMessageCount
		for _, a := range stats.Accounts {
			u.imageCount += a.ImageCount
			u.videoCount += a.VideoCount
			u.stickerCount += a.StickerCount
			u.fileCount += a.FileCount
		}
		return u
	}

	selectedClearBytes := func() int64 {
		u := currentUsage()
		var total int64
		if selImages.Get() {
			total += u.imageBytes
		}
		if selVideos.Get() {
			total += u.videoBytes
		}
		if selStickers.Get() {
			total += u.stickerBytes
		}
		if selFiles.Get() {
			total += u.fileBytes
		}
		if selLinks.Get() {
			total += u.linkBytes
		}
		if selDB.Get() {
			total += u.dbBytes
		}
		return total
	}

	hasAnySelected := func() bool {
		return selImages.Get() || selVideos.Get() || selStickers.Get() || selFiles.Get() || selLinks.Get() || selDB.Get()
	}

	clearSelected := func() {
		if isClearing.Get() || !hasAnySelected() {
			return
		}
		var cats []models.MediaCategory
		if selImages.Get() {
			cats = append(cats, models.MediaCategoryImage)
		}
		if selVideos.Get() {
			cats = append(cats, models.MediaCategoryVideo)
		}
		if selStickers.Get() {
			cats = append(cats, models.MediaCategorySticker)
		}
		if selFiles.Get() {
			cats = append(cats, models.MediaCategoryFile)
		}
		targetAccount := ""
		if viewScope.Get() == scopeCurrent {
			targetAccount = activeAccountID()
		}
		isClearing.Set(true)
		app.ClearCache(targetAccount, cats, selDB.Get(), selLinks.Get(), func(err error) {
			isClearing.Set(false)
			if err != nil {
				app.Notify("清理缓存失败", err.Error(), ui.ToastError)
				return
			}
			app.Notify("缓存已清理", "所选缓存空间已成功释放", ui.ToastSuccess)
		})
	}

	openCurrentDir := func() {
		target := ""
		if viewScope.Get() == scopeCurrent {
			target = activeAccountID()
		}
		app.OpenCacheDirectory(cx, target)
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

	categoryRow := func(
		dotColor core.Color,
		title, subtitle, testID string,
		checked func() bool,
		onChange func(bool),
		sizeText func() string,
	) core.Node {
		return core.View{
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(10, 16),
				Gap:            12,
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexShrink: core.Shrink(1)},
					Children: []core.Node{
						ui.Checkbox{
							Checked:  checked,
							OnChange: onChange,
							Label:    title,
							TestID:   testID,
						},
						core.View{
							Style: core.Style{
								Width:        core.Pt(10),
								Height:       core.Pt(10),
								CornerRadius: 5,
								Background:   dotColor,
								FlexShrink:   core.NoShrink,
							},
						},
						core.View{
							Style: core.Style{Gap: 1, FlexShrink: core.Shrink(1)},
							Children: []core.Node{
								core.Text{
									Content:   title,
									Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
								},
								core.Text{
									Content:   subtitle,
									Style:     core.Style{FontSize: 11},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
								},
							},
						},
					},
				},
				core.Text{
					ContentFunc: sizeText,
					Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, FlexShrink: core.NoShrink},
					StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
				},
			},
		}
	}

	return core.View{
		TestID: "settings-data-storage-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			// Scope selector (Current account vs All accounts)
			viewcomp.SegmentedTabs[cacheScope]{
				Size:  ui.SizeSmall,
				Value: viewScope.Get,
				OnChange: func(s cacheScope) {
					viewScope.Set(s)
				},
				Options: []ui.Option[cacheScope]{
					{Value: scopeCurrent, Label: "当前账号缓存"},
					{Value: scopeAll, Label: "全部账号汇总"},
				},
			},

			// Storage Usage Overview Card (Telegram-style Donut + Breakdown)
			card(
				core.View{
					Style: core.Style{Padding: core.All(16), Gap: 14},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 18},
							Children: []core.Node{
								// Telegram-style Donut Ring Chart
								core.View{
									Style: core.Style{
										Width:          core.Pt(104),
										Height:         core.Pt(104),
										Position:       core.Relative,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
										FlexShrink:     core.NoShrink,
									},
									Children: []core.Node{
										core.Canvas{
											TestID: "cache-usage-ring",
											Style: core.Style{
												Position: core.Absolute,
												Top:      core.Pt(0),
												Left:     core.Pt(0),
												Right:    core.Pt(0),
												Bottom:   core.Pt(0),
											},
											Draw: func(d *core.Drawing, size core.Size) {
												u := currentUsage()
												segments := []ringSegment{
													{value: u.imageBytes, color: colorImage},
													{value: u.videoBytes, color: colorVideo},
													{value: u.stickerBytes, color: colorSticker},
													{value: u.fileBytes, color: colorFile},
													{value: u.dbBytes, color: colorDB},
													{value: u.linkBytes, color: colorLink},
												}
												drawStorageRing(d, size, segments, app.Theme.TrackMuted())
											},
										},
										core.View{
											Style: core.Style{AlignItems: core.AlignCenter, Gap: 1},
											Children: []core.Node{
												core.Text{
													TestID: "cache-total-size-text",
													ContentFunc: func() string {
														u := currentUsage()
														total := u.imageBytes + u.videoBytes + u.stickerBytes + u.fileBytes + u.dbBytes + u.linkBytes
														return models.FormatBytes(total)
													},
													Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightBold},
													StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
												},
												core.Text{
													Content:   "已用缓存",
													Style:     core.Style{FontSize: 10},
													StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
												},
											},
										},
									},
								},
								// Summary stats & quick buttons
								core.View{
									Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Gap: 6},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string {
												if viewScope.Get() == scopeCurrent {
													return accountDisplayName(activeAccountID())
												}
												return fmt.Sprintf("全部账号 (%d 个缓存目录)", len(app.CacheStats.Get().Accounts))
											},
											MaxLines:  1,
											Style:     core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Text()} },
										},
										core.Text{
											ContentFunc: func() string {
												u := currentUsage()
												return fmt.Sprintf("结构化缓存：%d 个会话 · %d 条消息", u.chatCount, u.msgCount)
											},
											Style:     core.Style{FontSize: 12},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
										},
										core.View{
											Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 8, Margin: core.Edges{Top: 4}},
											Children: []core.Node{
												ui.Button{
													Text:    "打开缓存目录",
													Icon:    lucide.FolderOpen,
													Variant: ui.ButtonSecondary,
													Size:    ui.SizeSmall,
													TestID:  "btn-cache-open-dir",
													OnPress: openCurrentDir,
												},
												ui.Button{
													Text:    "刷新统计",
													Icon:    lucide.RefreshCw,
													Variant: ui.ButtonGhost,
													Size:    ui.SizeSmall,
													TestID:  "btn-cache-refresh",
													OnPress: app.RefreshCacheStats,
												},
											},
										},
									},
								},
							},
						},
					},
				},
				categoryRow(colorImage, "图片与视频封面", "聊天图片、富文本插图与视频缩略图", "chk-cache-images", selImages.Get, selImages.Set, func() string {
					u := currentUsage()
					return fmt.Sprintf("%s (%d)", models.FormatBytes(u.imageBytes), u.imageCount)
				}),
				categoryRow(colorVideo, "视频缓存", "下载后支持直接离线播放的视频文件", "chk-cache-videos", selVideos.Get, selVideos.Set, func() string {
					u := currentUsage()
					return fmt.Sprintf("%s (%d)", models.FormatBytes(u.videoBytes), u.videoCount)
				}),
				categoryRow(colorSticker, "表情包与贴纸", "独立容量与更长缓存周期（默认保留）", "chk-cache-stickers", selStickers.Get, selStickers.Set, func() string {
					u := currentUsage()
					return fmt.Sprintf("%s (%d)", models.FormatBytes(u.stickerBytes), u.stickerCount)
				}),
				categoryRow(colorFile, "文件与语音", "聊天中下载的文档、音频与其他附件", "chk-cache-files", selFiles.Get, selFiles.Set, func() string {
					u := currentUsage()
					return fmt.Sprintf("%s (%d)", models.FormatBytes(u.fileBytes), u.fileCount)
				}),
				categoryRow(colorLink, "网页链接预览", "链接卡片标题、摘要与预览缩略图", "chk-cache-links", selLinks.Get, selLinks.Set, func() string {
					return models.FormatBytes(currentUsage().linkBytes)
				}),
				categoryRow(colorDB, "SQLite 消息与会话缓存", "清空后会重新从飞书拉取历史消息与会话信息", "chk-cache-db", selDB.Get, selDB.Set, func() string {
					return models.FormatBytes(currentUsage().dbBytes)
				}),
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding:        core.Symmetric(12, 16),
						Gap:            10,
					},
					Children: []core.Node{
						ui.Button{
							Text:    "清理过期缓存",
							Variant: ui.ButtonGhost,
							Size:    ui.SizeSmall,
							TestID:  "btn-cache-clean-expired",
							OnPress: func() {
								app.CleanExpiredCache(func(err error) {
									if err != nil {
										app.Notify("清理失败", err.Error(), ui.ToastError)
									} else {
										app.Notify("过期缓存已清理", "已按当前容量与保留期限完成整理", ui.ToastSuccess)
									}
								})
							},
						},
						ui.Button{
							TextFunc: func() string {
								return fmt.Sprintf("清理选中 (%s)", models.FormatBytes(selectedClearBytes()))
							},
							Icon:     lucide.Trash,
							Variant:  ui.ButtonDanger,
							Size:     ui.SizeSmall,
							Busy:     isClearing.Get,
							Disabled: func() bool { return !hasAnySelected() },
							TestID:   "btn-cache-clear-selected",
							OnPress:  clearSelected,
						},
					},
				},
			),

			// General Media Capacity & Retention (Telegram-style stepped slider + chips)
			sectionTitle("常规媒体缓存限制（图片、视频、文件）"),
			card(
				capacityControlRow(
					app,
					"最大缓存容量",
					"超出上限后将按最近最少使用 (LRU) 自动清理常规媒体，不影响表情包独立配额",
					generalCapacityStepsMB,
					"slider-cache-max-general",
					func() int64 { return app.CacheConfig.Get().MaxCacheSizeMB },
					func(mb int64) {
						cfg := app.CacheConfig.Get()
						cfg.MaxCacheSizeMB = mb
						app.UpdateCacheConfig(cfg)
					},
				),
				keepDaysControlRow(
					app,
					"自动清理时间",
					"超过此时限的常规媒体缓存将自动清除",
					generalKeepDaysSteps,
					"cache-general-ttl",
					func() int { return app.CacheConfig.Get().KeepMediaDays },
					func(days int) {
						cfg := app.CacheConfig.Get()
						cfg.KeepMediaDays = days
						app.UpdateCacheConfig(cfg)
					},
				),
			),

			// Sticker / Emoji Dedicated Cache Pool
			sectionTitle("表情包独立缓存（独立容量与更长保留期）"),
			card(
				capacityControlRow(
					app,
					"表情包最大容量",
					"为表情贴纸分配独立磁盘容量，避免被大视频或图片缓存挤出",
					stickerCapacityStepsMB,
					"slider-cache-max-sticker",
					func() int64 { return app.CacheConfig.Get().StickerMaxSizeMB },
					func(mb int64) {
						cfg := app.CacheConfig.Get()
						cfg.StickerMaxSizeMB = mb
						app.UpdateCacheConfig(cfg)
					},
				),
				keepDaysControlRow(
					app,
					"表情包缓存时长",
					"建议设为 6 个月或永久，减少重复下载常用表情包",
					stickerKeepDaysSteps,
					"cache-sticker-ttl",
					func() int { return app.CacheConfig.Get().StickerKeepDays },
					func(days int) {
						cfg := app.CacheConfig.Get()
						cfg.StickerKeepDays = days
						app.UpdateCacheConfig(cfg)
					},
				),
			),

			// SQLite Structured Cache & Sync link
			sectionTitle("结构化缓存与同步优化"),
			card(
				components.SwitchRow(
					app,
					lucide.Database,
					"SQLite 结构化缓存",
					"分账号本地持久化会话列表、消息记录、群成员与联系人，打开会话秒级展示并大幅减少重复请求",
					"switch-cache-structured-sqlite",
					func() bool { return app.CacheConfig.Get().StructuredCacheEnabled },
					func(v bool) {
						cfg := app.CacheConfig.Get()
						cfg.StructuredCacheEnabled = v
						app.UpdateCacheConfig(cfg)
					},
				),
				core.Show{
					When: func() bool { return onOpenPolling != nil },
					Then: func(cx *core.Scope) core.Node {
						return components.NavRow(cx, app, lucide.RefreshCw, "消息轮询与同步间隔", func() string {
							return app.PollingConfig.Get().Summary()
						}, "nav-data-to-polling", onOpenPolling)
					},
				},
			),

			// Per-Account Cache Directory Breakdown
			sectionTitle("分账号缓存目录"),
			card(
				core.Dynamic(func(cx *core.Scope) core.Node {
					stats := app.CacheStats.Get()
					if len(stats.Accounts) == 0 {
						return core.View{
							Style: core.Style{Padding: core.All(16)},
							Children: []core.Node{
								core.Text{
									Content:   "暂无分账号缓存数据",
									Style:     core.Style{FontSize: 12},
									StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
								},
							},
						}
					}
					rows := make([]core.Node, 0, len(stats.Accounts))
					for _, accStat := range stats.Accounts {
						st := accStat
						isActive := st.AccountID == activeAccountID()
						rows = append(rows, core.View{
							Style: core.Style{
								Direction:      core.Row,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifySpaceBetween,
								Padding:        core.Symmetric(10, 16),
								Gap:            10,
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{Gap: 2, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
											Children: []core.Node{
												core.Text{
													ContentFunc: func() string { return accountDisplayName(st.AccountID) },
													MaxLines:    1,
													Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
													StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Text()} },
												},
												core.Show{
													When: func() bool { return isActive },
													Then: func(cx *core.Scope) core.Node {
														return ui.Badge{Text: "当前", Variant: ui.BadgeAccent}
													},
												},
											},
										},
										core.Text{
											Content: fmt.Sprintf(
												"总计 %s · 常规媒体 %s · 表情包 %s · 数据库 %s",
												models.FormatBytes(st.TotalBytes()),
												models.FormatBytes(st.GeneralMediaBytes()),
												models.FormatBytes(st.StickerBytes),
												models.FormatBytes(st.DBBytes),
											),
											MaxLines:  2,
											Style:     core.Style{FontSize: 11},
											StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
										},
									},
								},
								core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4, FlexShrink: core.NoShrink},
									Children: []core.Node{
										ui.Button{
											Icon:    lucide.FolderOpen,
											Label:   "打开账号缓存目录",
											Variant: ui.ButtonGhost,
											Size:    ui.SizeSmall,
											OnPress: func() { app.OpenCacheDirectory(cx, st.AccountID) },
										},
										ui.Button{
											Text:    "清理媒体",
											Variant: ui.ButtonGhost,
											Size:    ui.SizeSmall,
											OnPress: func() {
												app.ClearCache(st.AccountID, []models.MediaCategory{
													models.MediaCategoryImage,
													models.MediaCategoryVideo,
													models.MediaCategoryFile,
												}, false, false, func(err error) {
													if err != nil {
														app.Notify("清理失败", err.Error(), ui.ToastError)
													} else {
														app.Notify("已清理账号媒体缓存", accountDisplayName(st.AccountID), ui.ToastSuccess)
													}
												})
											},
										},
									},
								},
							},
						})
					}
					return core.View{Children: rows}
				}),
			),

			// Cache Directory Path info
			sectionTitle("本地缓存路径"),
			card(
				core.View{
					Style: core.Style{Padding: core.All(14), Gap: 8},
					Children: []core.Node{
						core.Text{
							ContentFunc: func() string {
								dir := app.CacheDirectory("")
								if dir == "" {
									return "当前运行环境仅使用内存缓存"
								}
								return dir
							},
							Selectable: core.SelectableOn,
							Style:      core.Style{FontFamily: ui.Mono, FontSize: 11, LineHeight: 16},
							StyleFunc:  func() core.Style { return core.Style{Color: app.Theme.Muted()} },
						},
						core.View{
							Style: core.Style{Direction: core.Row, Gap: 8},
							Children: []core.Node{
								ui.Button{
									Text:    "打开根目录",
									Icon:    lucide.FolderOpen,
									Variant: ui.ButtonSecondary,
									Size:    ui.SizeSmall,
									OnPress: func() { app.OpenCacheDirectory(cx, "") },
								},
								ui.Button{
									Text:    "复制路径",
									Icon:    lucide.Copy,
									Variant: ui.ButtonGhost,
									Size:    ui.SizeSmall,
									OnPress: func() {
										if dir := app.CacheDirectory(""); dir != "" {
											cx.SetClipboard(dir)
											app.Notify("已复制", "缓存目录路径已复制到剪贴板", ui.ToastSuccess)
										}
									},
								},
							},
						},
					},
				},
			),
		},
	}
}

func capacityControlRow(
	app *state.AppState,
	title, desc string,
	steps []int64,
	testID string,
	currentMB func() int64,
	onSelect func(int64),
) core.Node {
	stepIndex := func() float64 {
		cur := currentMB()
		for i, v := range steps {
			if v == cur {
				return float64(i)
			}
		}
		// Nearest finite step if custom value was stored.
		if cur <= 0 {
			return float64(len(steps) - 1)
		}
		best := 0
		for i, v := range steps {
			if v > 0 && v <= cur {
				best = i
			}
		}
		return float64(best)
	}

	chips := make([]core.Node, 0, len(steps))
	for _, v := range steps {
		val := v
		chips = append(chips, optionChip(
			app,
			models.FormatCapacityMB(val),
			fmt.Sprintf("%s-chip-%d", testID, val),
			func() bool { return currentMB() == val },
			func() { onSelect(val) },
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
						ContentFunc: func() string { return models.FormatCapacityMB(currentMB()) },
						Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
						StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Accent()} },
					},
				},
			},
			ui.Slider{
				Min:    0,
				Max:    float64(len(steps) - 1),
				Step:   1,
				Value:  stepIndex,
				Label:  title,
				TestID: testID,
				OnChange: func(v float64) {
					idx := int(math.Round(v))
					if idx < 0 {
						idx = 0
					}
					if idx >= len(steps) {
						idx = len(steps) - 1
					}
					onSelect(steps[idx])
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

func keepDaysControlRow(
	app *state.AppState,
	title, desc string,
	options []int,
	testIDPrefix string,
	currentDays func() int,
	onSelect func(int),
) core.Node {
	chips := make([]core.Node, 0, len(options))
	for _, d := range options {
		days := d
		chips = append(chips, optionChip(
			app,
			models.FormatKeepDays(days),
			fmt.Sprintf("%s-%d", testIDPrefix, days),
			func() bool { return currentDays() == days },
			func() { onSelect(days) },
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
						ContentFunc: func() string { return models.FormatKeepDays(currentDays()) },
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
				Content:   desc,
				Style:     core.Style{FontSize: 11},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
		},
	}
}

type ringSegment struct {
	value int64
	color core.Color
}

func optionChip(app *state.AppState, label, testID string, selected func() bool, onPress func()) core.Node {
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

func drawStorageRing(d *core.Drawing, size core.Size, segments []ringSegment, trackColor core.Color) {
	w := float32(size.Width)
	h := float32(size.Height)
	if w <= 12 || h <= 12 {
		return
	}
	cx := w / 2
	cy := h / 2
	stroke := float32(10)
	r := min(w, h)/2 - stroke/2 - 2
	if r <= 4 {
		return
	}

	// Base track circle
	d.BeginPath()
	d.Arc(cx, cy, r, 0, 2*math.Pi, false)
	d.SetStrokeColor(trackColor)
	d.SetLineWidth(stroke)
	d.Stroke()

	var total int64
	for _, s := range segments {
		if s.value > 0 {
			total += s.value
		}
	}
	if total <= 0 {
		return
	}

	startAngle := float32(-math.Pi / 2)
	const gapRad = float32(0.03)
	for _, s := range segments {
		if s.value <= 0 {
			continue
		}
		sweep := float32(float64(s.value)/float64(total)) * float32(2*math.Pi)
		if sweep < 0.08 {
			sweep = 0.08
		}
		endAngle := startAngle + sweep - gapRad
		if endAngle <= startAngle {
			endAngle = startAngle + 0.04
		}
		d.BeginPath()
		d.Arc(cx, cy, r, startAngle, endAngle, false)
		d.SetStrokeColor(s.color)
		d.SetLineWidth(stroke)
		d.SetLineCap(core.CapRound)
		d.Stroke()
		startAngle += sweep
	}
}
