package views

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

const emojiGridCols = 7

var emojiLangs = []string{"zh-Hans", "en"}

type emojiCategory struct {
	ID       string
	Label    string
	Icon     func() *core.SVG
	Category base.EmojiCategory
}

var emojiCategories = []emojiCategory{
	{ID: "recent", Label: "最近使用", Icon: lucide.Clock, Category: base.EmojiRecent},
	{ID: "smileys", Label: "笑脸与情绪", Icon: lucide.FaceSlightlySmiling, Category: base.EmojiSmileys},
	{ID: "people", Label: "手势与人物", Icon: lucide.Hand, Category: base.EmojiPeople},
	{ID: "animals", Label: "动物与自然", Icon: lucide.PawPrint, Category: base.EmojiAnimals},
	{ID: "food", Label: "食物与饮品", Icon: lucide.Utensils, Category: base.EmojiFood},
	{ID: "travel", Label: "旅行与地点", Icon: lucide.Plane, Category: base.EmojiTravel},
	{ID: "activities", Label: "活动", Icon: lucide.Trophy, Category: base.EmojiActivities},
	{ID: "objects", Label: "物品", Icon: lucide.Lightbulb, Category: base.EmojiObjects},
	{ID: "symbols", Label: "符号与爱心", Icon: lucide.Heart, Category: base.EmojiSymbols},
	{ID: "flags", Label: "旗帜", Icon: lucide.Flag, Category: base.EmojiFlags},
}

type emojiListRow struct {
	id       string
	key      string
	isHeader bool
	title    string
	items    []base.Emoji
}

type emojiPanelOptions struct {
	AdaptiveHeight bool
	MaxListHeight  core.Points
}

// telegramEmojiPanel renders the Telegram-style system emoji picker
// inside SidebarShell's shared right-side panel, backed by NSGo's CLDR catalog.
func telegramEmojiPanel(
	cx *core.Scope,
	onPick func(glyph string),
) core.Node {
	return telegramEmojiPanelWithOptions(cx, emojiPanelOptions{}, onPick)
}

func telegramEmojiPanelWithOptions(
	cx *core.Scope,
	opts emojiPanelOptions,
	onPick func(glyph string),
) core.Node {
	maxListHeight := opts.MaxListHeight
	if maxListHeight <= 0 {
		maxListHeight = 280
	}
	colors := ui.ColorsOf(cx)
	searchQuery := core.NewSignal(cx, "")
	activeCat := core.NewSignal(cx, "all")
	recentGlyphs := core.NewSignalFunc(cx, []string{"👍", "❤️", "😂", "🎉", "🔥", "👏", "🙏", "🤔"}, slices.Equal)
	listRef := new(core.Ref)

	recordAndPick := func(glyph string) {
		recentGlyphs.Update(func(prev []string) []string {
			if len(prev) > 0 && prev[0] == glyph {
				return prev
			}
			out := make([]string, 0, min(len(prev)+1, 24))
			out = append(out, glyph)
			for _, g := range prev {
				if g != glyph && len(out) < 24 {
					out = append(out, g)
				}
			}
			return out
		})
		if onPick != nil {
			onPick(glyph)
		}
	}

	rowsMemo := core.NewMemoFunc(cx, func() []emojiListRow {
		if q := strings.TrimSpace(searchQuery.Get()); q != "" {
			matches := base.SearchEmojis(q, emojiLangs...)
			if len(matches) == 0 {
				return nil
			}
			return appendEmojiSectionRows(nil, "search", fmtEmojiTitle("搜索结果", len(matches)), matches, true)
		}

		cat := activeCat.Get()
		if cat == "recent" {
			rec := emojisFromGlyphs(recentGlyphs.Get())
			return appendEmojiSectionRows(nil, "recent", "最近使用", rec, true)
		}

		var rows []emojiListRow
		if cat == "all" {
			rec := emojisFromGlyphs(recentGlyphs.Get())
			rows = appendEmojiSectionRows(rows, "recent", "最近使用", rec, true)
		}
		for _, c := range emojiCategories {
			if c.Category == base.EmojiRecent {
				continue
			}
			if cat != "all" && cat != c.ID {
				continue
			}
			groupItems := base.EmojisInCategory(c.Category, emojiLangs...)
			rows = appendEmojiSectionRows(rows, c.ID, c.Label, groupItems, false)
		}
		return rows
	}, func(a, b []emojiListRow) bool { return false })

	return core.View{
		TestID: "telegram-emoji-panel",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
		},
		Children: []core.Node{
			// Subheader: Telegram-style "Emoji" tab indicator
			core.View{
				Style: core.Style{
					Direction:   core.Row,
					AlignItems:  core.AlignCenter,
					Padding:     core.Edges{Top: 4, Left: 12, Right: 12, Bottom: 0},
					Borders:     core.Edges{Bottom: 1},
					BorderColor: colors.Line(),
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Padding:     core.Edges{Top: 6, Bottom: 8, Left: 4, Right: 4},
							Borders:     core.Edges{Bottom: 2},
							BorderColor: colors.Accent(),
						},
						Children: []core.Node{
							core.Text{
								Content: "Emoji",
								Style:   core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: colors.Accent()},
							},
						},
					},
				},
			},

			// Search input
			core.View{
				Style: core.Style{Padding: core.Symmetric(8, 10)},
				Children: []core.Node{
					searchInput{
						Value:       searchQuery.Get,
						OnChange:    searchQuery.Set,
						Placeholder: "搜索表情 (中英文关键词)...",
						TestID:      "emoji-search-input",
					},
				},
			},

			// Virtualized system Emoji Grid
			core.List{
				Ref:           listRef,
				EstimatedSize: 40,
				Count:         func() int { return len(rowsMemo.Get()) },
				Key: func(i int) any {
					if rows := rowsMemo.GetUntracked(); i >= 0 && i < len(rows) {
						return rows[i].key
					}
					return i
				},
				StyleFunc: func() core.Style {
					s := core.Style{
						Padding: core.Edges{Left: 10, Right: 10, Bottom: 12},
					}
					if !opts.AdaptiveHeight {
						s.FlexGrow = 1
						s.FlexShrink = core.Shrink(1)
						s.MinHeight = core.Pt(0)
						return s
					}
					s.Height = core.Pt(estimateEmojiListHeight(rowsMemo.Get(), maxListHeight))
					s.FlexShrink = core.NoShrink
					return s
				},
				Empty: core.View{
					Style: core.Style{Padding: core.All(24), AlignItems: core.AlignCenter},
					Children: []core.Node{
						core.Text{Content: "未找到匹配的表情", Style: core.Style{FontSize: 12, Color: colors.Muted()}},
					},
				},
				Row: func(cx *core.Scope, r core.ListRow) core.Node {
					rowMemo := core.NewMemoFunc(cx, func() emojiListRow {
						rows := rowsMemo.Get()
						if i := r.Index(); i >= 0 && i < len(rows) {
							return rows[i]
						}
						return emojiListRow{}
					}, func(a, b emojiListRow) bool { return false })
					isHeader := core.NewMemo(cx, func() bool { return rowMemo.Get().isHeader })

					return core.Dynamic(func(cx *core.Scope) core.Node {
						if isHeader.Get() {
							return core.View{
								StyleFunc: func() core.Style {
									top := core.Points(12)
									if r.First() {
										top = 4
									}
									return core.Style{Padding: core.Edges{Top: top, Bottom: 4}}
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return rowMemo.Get().title },
										Style:       core.Style{FontSize: 11, FontWeight: core.FontWeightSemibold, Color: colors.Muted()},
									},
								},
							}
						}

						cells := make([]core.Node, emojiGridCols)
						for col := range emojiGridCols {
							c := col
							cells[c] = core.Dynamic(func(cx *core.Scope) core.Node {
								row := rowMemo.Get()
								if row.isHeader || c >= len(row.items) {
									return core.View{
										NoFocus:                     true,
										AccessibilityElementsHidden: func() bool { return true },
										Style:                       core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0)},
									}
								}
								return emojiGridCell(cx, row.items[c], fmt.Sprintf("emoji-cell-%s-%d", row.id, c), recordAndPick)
							})
						}
						return core.View{
							Style: core.Style{
								Direction: core.Row,
								Gap:       2,
								Margin:    core.Edges{Bottom: 2},
							},
							Children: cells,
						}
					})
				},
			},

			// Bottom Category Bar (Telegram-style, horizontally scrollable)
			core.View{
				Style: core.Style{
					FlexShrink: core.NoShrink,
				},
				Children: []core.Node{
					core.Scroll{
						TestID:        "emoji-category-scroll",
						Horizontal:    true,
						HideIndicator: true,
						Style: core.Style{
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        4,
							Padding:    core.Symmetric(6, 8),
						},
						Children: categoryBarButtons(cx, activeCat, searchQuery, listRef),
					},
				},
			},
		},
	}
}

func appendEmojiSectionRows(
	rows []emojiListRow,
	prefix, title string,
	items []base.Emoji,
	includeContentInKey bool,
) []emojiListRow {
	if len(items) == 0 {
		return rows
	}
	rows = append(rows, emojiListRow{
		id:       prefix + "-hdr",
		key:      prefix + "-hdr:" + title,
		isHeader: true,
		title:    title,
	})
	for start, r := 0, 0; start < len(items); start, r = start+emojiGridCols, r+1 {
		end := min(start+emojiGridCols, len(items))
		chunk := items[start:end]
		id := fmt.Sprintf("%s-r%d", prefix, r)
		key := id
		if includeContentInKey {
			var b strings.Builder
			b.WriteString(id)
			b.WriteByte(':')
			for idx, em := range chunk {
				if idx > 0 {
					b.WriteByte('|')
				}
				b.WriteString(em.Emoji)
			}
			key = b.String()
		}
		rows = append(rows, emojiListRow{
			id:    id,
			key:   key,
			items: chunk,
		})
	}
	return rows
}

func categoryBarButtons(cx *core.Scope, activeCat, searchQuery *core.Signal[string], listRef *core.Ref) []core.Node {
	nodes := make([]core.Node, 0, len(emojiCategories)+1)
	allBtn := ui.IconButton{
		Icon:     lucide.LayoutGrid,
		Label:    "全部表情",
		Variant:  ui.IconButtonGhost,
		Selected: func() bool { return activeCat.Get() == "all" && searchQuery.Get() == "" },
		Size:     24,
		OnPress: func() {
			searchQuery.Set("")
			activeCat.Set("all")
			listRef.ScrollToIndexAt(0, 0, 0, false)
		},
	}
	nodes = append(nodes, allBtn)

	for _, c := range emojiCategories {
		cat := c
		nodes = append(nodes, ui.IconButton{
			Icon:     cat.Icon,
			Label:    cat.Label,
			Variant:  ui.IconButtonGhost,
			Selected: func() bool { return activeCat.Get() == cat.ID && searchQuery.Get() == "" },
			Size:     24,
			OnPress: func() {
				searchQuery.Set("")
				activeCat.Set(cat.ID)
				listRef.ScrollToIndexAt(0, 0, 0, false)
			},
		})
	}
	return nodes
}

func emojiGridCell(
	cx *core.Scope,
	em base.Emoji,
	testID string,
	onPick func(glyph string),
) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Role:   core.RoleButton,
		Label:  em.Name,
		TestID: testID,
		OnPress: func(core.PressEvent) {
			onPick(em.Emoji)
		},
		Style: core.Style{
			FlexGrow:       1,
			FlexShrink:     core.Shrink(1),
			FlexBasis:      core.Pt(0),
			Height:         core.Pt(38),
			CornerRadius:   8,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background: core.Transparent,
				Hover:      &core.Style{Background: colors.Hover()},
				Active:     &core.Style{Background: colors.Pressed()},
			}
		},
		Children: []core.Node{
			core.Text{
				Content: em.Emoji,
				Style:   core.Style{FontSize: 22, LineHeight: 26, TextAlign: core.TextAlignCenter},
			},
		},
	}
}

func emojisFromGlyphs(glyphs []string) []base.Emoji {
	var out []base.Emoji
	for _, g := range glyphs {
		if em, ok := base.EmojiByString(g, emojiLangs...); ok {
			out = append(out, em)
		} else if g != "" {
			out = append(out, base.Emoji{Emoji: g, Name: g})
		}
	}
	return out
}

func fmtEmojiTitle(prefix string, count int) string {
	return fmt.Sprintf("%s (%d)", prefix, count)
}

func estimateEmojiListHeight(rows []emojiListRow, maxHeight core.Points) core.Points {
	if len(rows) == 0 {
		return min(core.Points(72), maxHeight)
	}
	total := core.Points(12)
	for i, row := range rows {
		if row.isHeader {
			if i == 0 {
				total += 22
			} else {
				total += 30
			}
		} else {
			total += 40
		}
		if total >= maxHeight {
			return maxHeight
		}
	}
	return total
}
