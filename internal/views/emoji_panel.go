package views

import (
	"fmt"
	"slices"

	"github.com/larkite/larkite/internal/assets/fluentemoji"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

type emojiCategory struct {
	ID    string
	Label string
	Icon  func() *core.SVG
	Group string
}

var emojiCategories = []emojiCategory{
	{ID: "recent", Label: "最近使用", Icon: lucide.Clock, Group: ""},
	{ID: "smileys", Label: "笑脸与情绪", Icon: lucide.Sticker, Group: "Smileys & Emotion"},
	{ID: "people", Label: "手势与人物", Icon: lucide.Hand, Group: "People & Body"},
	{ID: "animals", Label: "动物与自然", Icon: lucide.Cat, Group: "Animals & Nature"},
	{ID: "food", Label: "食物与饮品", Icon: lucide.Coffee, Group: "Food & Drink"},
	{ID: "activities", Label: "活动", Icon: lucide.Trophy, Group: "Activities"},
	{ID: "objects", Label: "物品", Icon: lucide.Lightbulb, Group: "Objects"},
	{ID: "symbols", Label: "符号与爱心", Icon: lucide.Heart, Group: "Symbols"},
}

// telegramEmojiPanel renders the Telegram-style Fluent UI 3D emoji picker
// inside SidebarShell's shared right-side panel.
func telegramEmojiPanel(
	cx *core.Scope,
	onPick func(glyph string),
) core.Node {
	colors := ui.ColorsOf(cx)
	searchQuery := core.NewSignal(cx, "")
	activeCat := core.NewSignal(cx, "all")
	recentGlyphs := core.NewSignalFunc(cx, []string{"👍", "❤️", "😂", "🎉", "🔥", "👏", "🙏", "🤔"}, slices.Equal)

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

	return core.View{
		TestID: "telegram-emoji-panel",
		Style: core.Style{
			FlexGrow:   1,
			FlexShrink: 1,
		},
		Children: []core.Node{
			// Subheader: Telegram-style "Emoji" tab indicator
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Edges{Top: 4, Left: 12, Right: 12, Bottom: 0},
					Borders:        core.Edges{Bottom: 1},
					BorderColor:    colors.Line(),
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
					core.Text{
						Content: "Fluent UI 3D",
						Style:   core.Style{FontSize: 11, Color: colors.Faint()},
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
						Placeholder: "搜索表情 (英文关键词或分类)...",
						TestID:      "emoji-search-input",
					},
				},
			},

			// Scrollable Fluent UI Emoji Grid
			ui.ScrollView{
				Style:        core.Style{FlexGrow: 1, FlexShrink: 1},
				ContentStyle: core.Style{Padding: core.Edges{Left: 10, Right: 10, Bottom: 12}, Gap: 12},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						q := searchQuery.Get()
						if q != "" {
							matches := fluentemoji.Search(q)
							if len(matches) == 0 {
								return core.View{
									Style: core.Style{Padding: core.All(24), AlignItems: core.AlignCenter},
									Children: []core.Node{
										core.Text{Content: "未找到匹配的表情", Style: core.Style{FontSize: 12, Color: colors.Muted()}},
									},
								}
							}
							return emojiGridSection(cx, fmtEmojiTitle("搜索结果", len(matches)), matches, recordAndPick)
						}

						cat := activeCat.Get()
						if cat == "recent" {
							return core.Dynamic(func(cx *core.Scope) core.Node {
								rec := emojisFromGlyphs(recentGlyphs.Get())
								return emojiGridSection(cx, "最近使用", rec, recordAndPick)
							})
						}

						all := fluentemoji.All()
						var sections []core.Node
						if cat == "all" {
							sections = append(sections, core.Dynamic(func(cx *core.Scope) core.Node {
								rec := emojisFromGlyphs(recentGlyphs.Get())
								if len(rec) == 0 {
									return nil
								}
								return emojiGridSection(cx, "最近使用", rec, recordAndPick)
							}))
						}
						for _, c := range emojiCategories {
							if c.Group == "" {
								continue
							}
							if cat != "all" && cat != c.ID {
								continue
							}
							var groupItems []fluentemoji.Emoji
							for _, em := range all {
								if em.Group == c.Group {
									groupItems = append(groupItems, em)
								}
							}
							if len(groupItems) > 0 {
								sections = append(sections, emojiGridSection(cx, c.Label, groupItems, recordAndPick))
							}
						}
						return core.View{Style: core.Style{Gap: 14}, Children: sections}
					}),
				},
			},

			// Bottom Category Bar (Telegram-style)
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceAround,
					Padding:        core.Symmetric(6, 6),
					Borders:        core.Edges{Top: 1},
					BorderColor:    colors.Line(),
					Background:     colors.Inset(),
				},
				Children: categoryBarButtons(cx, activeCat, searchQuery),
			},
		},
	}
}

func categoryBarButtons(cx *core.Scope, activeCat, searchQuery *core.Signal[string]) []core.Node {
	colors := ui.ColorsOf(cx)
	nodes := make([]core.Node, 0, len(emojiCategories)+1)
	allBtn := ui.IconButton{
		Icon:     lucide.LayoutGrid,
		Label:    "全部表情",
		Variant:  ui.IconButtonGhost,
		Selected: func() bool { return activeCat.Get() == "all" && searchQuery.Get() == "" },
		Size:     28,
		OnPress: func() {
			searchQuery.Set("")
			activeCat.Set("all")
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
			Size:     28,
			OnPress: func() {
				searchQuery.Set("")
				activeCat.Set(cat.ID)
			},
		})
	}
	_ = colors
	return nodes
}

func emojiGridSection(
	cx *core.Scope,
	title string,
	items []fluentemoji.Emoji,
	onPick func(glyph string),
) core.Node {
	colors := ui.ColorsOf(cx)
	cells := make([]core.Node, 0, len(items))
	for _, em := range items {
		item := em
		pngData := fluentemoji.PNG(item.Glyph)
		if len(pngData) == 0 {
			continue
		}
		cells = append(cells, emojiGridCell(cx, item, pngData, onPick))
	}
	return core.View{
		Style: core.Style{Gap: 6},
		Children: []core.Node{
			core.Text{
				Content: title,
				Style:   core.Style{FontSize: 11, FontWeight: core.FontWeightSemibold, Color: colors.Muted()},
			},
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 2},
				Children: cells,
			},
		},
	}
}

func emojiGridCell(
	cx *core.Scope,
	em fluentemoji.Emoji,
	pngData []byte,
	onPick func(glyph string),
) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Role:  core.RoleButton,
		Label: em.Name,
		OnPress: func(core.PressEvent) {
			onPick(em.Glyph)
		},
		Style: core.Style{
			Width:          core.Pt(38),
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
			core.Image{
				Source:     core.ImageSource{Data: pngData},
				ResizeMode: core.Contain,
				Style:      core.Style{Width: core.Pt(28), Height: core.Pt(28)},
			},
		},
	}
}

func emojisFromGlyphs(glyphs []string) []fluentemoji.Emoji {
	all := fluentemoji.All()
	var out []fluentemoji.Emoji
	for _, g := range glyphs {
		idx := slices.IndexFunc(all, func(e fluentemoji.Emoji) bool { return e.Glyph == g })
		if idx >= 0 {
			out = append(out, all[idx])
		}
	}
	return out
}

func fmtEmojiTitle(prefix string, count int) string {
	return fmt.Sprintf("%s (%d)", prefix, count)
}
