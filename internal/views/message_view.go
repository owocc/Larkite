package views

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/larkite/larkite/internal/assets/fluentemoji"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func messageBubbleContent(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
	isSelf bool,
	textCol func() core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		m := item()
		if m.Deleted {
			return core.Text{
				Content:   "此消息已撤回",
				Style:     core.Style{FontSize: 13, FontStyle: core.FontStyleItalic},
				StyleFunc: func() core.Style { return core.Style{Color: ui.Alpha(textCol(), 0.7)} },
			}
		}

		switch m.MsgType {
		case "image":
			imgKey := m.ImageKey()
			if imgKey == "" {
				return core.Text{
					Content:   "[图片]",
					Style:     core.Style{FontSize: 13},
					StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
				}
			}
			return messageImageNode(cx, app, m.MessageID, imgKey, isSelf, textCol)

		case "file", "media", "audio":
			fileKey, fileName := m.FileInfo()
			if fileKey == "" {
				return core.Text{
					Content:    m.ParseContent(),
					Selectable: core.SelectableOn,
					Style:      core.Style{FontSize: 13},
					StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
				}
			}
			if fileName == "" {
				switch m.MsgType {
				case "media":
					fileName = "视频文件"
				case "audio":
					fileName = "语音消息.opus"
				default:
					fileName = "附件文件"
				}
			}
			return messageFileCard(cx, app, m.MessageID, fileKey, fileName, false, isSelf, textCol)

		case "post":
			parsed := m.ParsePostContent()
			if parsed == nil {
				return core.Text{
					Content:    m.ParseContent(),
					Selectable: core.SelectableOn,
					Style:      core.Style{FontSize: 13},
					StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
				}
			}
			return messagePostNode(cx, app, m.MessageID, parsed, isSelf, textCol, colors)

		default:
			txt := m.ParseContent()
			firstURL := services.ExtractFirstURL(txt)

			var textNode core.Node
			if firstURL != "" || textContainsFluentEmoji(txt) {
				var blocks []textview.Block
				for _, line := range strings.Split(txt, "\n") {
					blocks = append(blocks, textview.Paragraph{Content: textWithLinksAndFluentEmojis(line)})
				}
				textNode = textview.TextView{
					Document:   textview.Document{Blocks: blocks},
					Selectable: true,
					OpenLinks:  true,
					CustomSpan: fluentEmojiCustomSpan,
					StyleOf:    bubbleTextViewStyleOf(cx, isSelf),
				}
			} else {
				textNode = core.Text{
					Content:    txt,
					Selectable: core.SelectableOn,
					Style:      core.Style{FontSize: 13, LineHeight: 19},
					StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
				}
			}

			if firstURL == "" {
				return textNode
			}
			return core.View{
				Style: core.Style{Gap: 6, MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
				Children: []core.Node{
					textNode,
					linkPreviewCard(cx, app, m.MessageID, firstURL, isSelf, textCol),
				},
			}
		}
	})
}

func messagePostNode(
	cx *core.Scope,
	app *state.AppState,
	messageID string,
	post *models.ParsedPost,
	isSelf bool,
	textCol func() core.Color,
	colors ui.Colors,
) core.Node {
	var children []core.Node
	if post.Title != "" {
		children = append(children, core.Text{
			Content:    post.Title,
			Selectable: core.SelectableOn,
			Style:      core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold},
			StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
		})
	}

	var pendingBlocks []textview.Block
	flushBlocks := func() {
		if len(pendingBlocks) == 0 {
			return
		}
		doc := textview.Document{Blocks: pendingBlocks}
		children = append(children, textview.TextView{
			Document:   doc,
			Selectable: true,
			OpenLinks:  true,
			CustomSpan: fluentEmojiCustomSpan,
			StyleOf:    bubbleTextViewStyleOf(cx, isSelf),
		})
		pendingBlocks = nil
	}

	for _, row := range post.Rows {
		if len(row) == 1 && row[0].Tag == "md" {
			flushBlocks()
			mdDoc := textview.Parse(row[0].Text)
			children = append(children, textview.TextView{
				Document:   mdDoc,
				Selectable: true,
				OpenLinks:  true,
				CustomSpan: fluentEmojiCustomSpan,
				StyleOf:    bubbleTextViewStyleOf(cx, isSelf),
			})
			continue
		}
		if len(row) == 1 && row[0].Tag == "code_block" {
			pendingBlocks = append(pendingBlocks, textview.CodeBlock{
				Language: row[0].Language,
				Code:     row[0].Text,
			})
			continue
		}
		if len(row) == 1 && row[0].Tag == "hr" {
			pendingBlocks = append(pendingBlocks, textview.Rule{})
			continue
		}

		var inlines []textview.Inline
		for _, elem := range row {
			switch elem.Tag {
			case "img":
				if len(inlines) > 0 {
					pendingBlocks = append(pendingBlocks, textview.Paragraph{Content: inlines})
					inlines = nil
				}
				flushBlocks()
				if elem.ImageKey != "" {
					children = append(children, messageImageNode(cx, app, messageID, elem.ImageKey, isSelf, textCol))
				}
			case "media":
				if len(inlines) > 0 {
					pendingBlocks = append(pendingBlocks, textview.Paragraph{Content: inlines})
					inlines = nil
				}
				flushBlocks()
				if elem.FileKey != "" {
					children = append(children, messageFileCard(cx, app, messageID, elem.FileKey, "视频文件", false, isSelf, textCol))
				}
			default:
				inlines = append(inlines, postElemToInlines(elem)...)
			}
		}
		if len(inlines) > 0 {
			pendingBlocks = append(pendingBlocks, textview.Paragraph{Content: inlines})
		}
	}
	flushBlocks()

	for _, att := range post.Files {
		name := att.FileName
		if name == "" {
			if att.IsFolder {
				name = "文件夹"
			} else {
				name = "附件文件"
			}
		}
		children = append(children, messageFileCard(cx, app, messageID, att.FileKey, name, att.IsFolder, isSelf, textCol))
	}

	if len(children) == 0 {
		return core.Text{
			Content:   "[富文本消息]",
			Style:     core.Style{FontSize: 13},
			StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
		}
	}
	return core.View{
		Style:    core.Style{Gap: 6},
		Children: children,
	}
}

func postElemToInlines(elem models.PostElement) []textview.Inline {
	switch elem.Tag {
	case "text":
		segs := textWithFluentEmojis(elem.Text)
		out := make([]textview.Inline, 0, len(segs))
		for _, inl := range segs {
			if _, isCustom := inl.(textview.Custom); isCustom {
				out = append(out, inl)
			} else {
				out = append(out, wrapPostStyles(inl, elem.Styles))
			}
		}
		return out
	case "a":
		txt := elem.Text
		if txt == "" {
			txt = elem.Href
		}
		inner := wrapPostStyles(textview.Text{Text: txt}, elem.Styles)
		return []textview.Inline{textview.Link{URL: elem.Href, Content: []textview.Inline{inner}}}
	case "at":
		name := elem.UserName
		if name == "" {
			if elem.UserID == "all" || elem.UserID == "@_all" {
				name = "所有人"
			} else {
				name = "成员"
			}
		}
		return []textview.Inline{textview.Strong{Content: []textview.Inline{textview.Text{Text: "@" + name}}}}
	case "emotion":
		if elem.EmojiType != "" {
			return []textview.Inline{textview.Text{Text: ":" + elem.EmojiType + ":"}}
		}
		return nil
	default:
		if elem.Text != "" {
			return textWithFluentEmojis(elem.Text)
		}
		return nil
	}
}

func textContainsFluentEmoji(text string) bool {
	for _, seg := range fluentemoji.SplitTextWithEmojis(text) {
		if seg.IsEmoji {
			return true
		}
	}
	return false
}

func textWithFluentEmojis(text string) []textview.Inline {
	segs := fluentemoji.SplitTextWithEmojis(text)
	out := make([]textview.Inline, 0, len(segs))
	for _, seg := range segs {
		if seg.IsEmoji {
			out = append(out, textview.Custom{Name: "emoji", Text: seg.Glyph})
		} else if seg.Text != "" {
			out = append(out, textview.Text{Text: seg.Text})
		}
	}
	return out
}

func textWithLinksAndFluentEmojis(text string) []textview.Inline {
	urls := services.ExtractURLs(text)
	if len(urls) == 0 {
		return textWithFluentEmojis(text)
	}
	var out []textview.Inline
	rest := text
	for _, u := range urls {
		idx := strings.Index(rest, u)
		if idx < 0 {
			continue
		}
		if idx > 0 {
			out = append(out, textWithFluentEmojis(rest[:idx])...)
		}
		out = append(out, textview.Link{
			URL:     u,
			Content: []textview.Inline{textview.Text{Text: u}},
		})
		rest = rest[idx+len(u):]
	}
	if rest != "" {
		out = append(out, textWithFluentEmojis(rest)...)
	}
	return out
}

func linkPreviewCard(
	cx *core.Scope,
	app *state.AppState,
	messageID, rawURL string,
	isSelf bool,
	textCol func() core.Color,
) core.Node {
	app.LoadLinkPreview(rawURL)

	return core.Dynamic(func(cx *core.Scope) core.Node {
		_ = app.LinkPreviewRev.Get()
		p, _ := app.GetLinkPreview(rawURL)
		if p == nil || (p.Title == "" && p.Description == "" && len(p.ImageData) == 0) {
			return nil
		}

		siteCol := func() core.Color {
			if isSelf {
				return textCol()
			}
			return app.Theme.Accent()
		}
		titleCol := func() core.Color {
			if isSelf {
				return textCol()
			}
			return app.Theme.Text()
		}
		descCol := func() core.Color {
			if isSelf {
				return ui.Alpha(textCol(), 0.82)
			}
			return app.Theme.Muted()
		}

		var textNodes []core.Node
		if p.SiteName != "" {
			textNodes = append(textNodes, core.Text{
				TestID:    "msg-link-preview-site-" + messageID,
				Content:   p.SiteName,
				MaxLines:  1,
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
				StyleFunc: func() core.Style { return core.Style{Color: siteCol()} },
			})
		}
		if p.Title != "" {
			textNodes = append(textNodes, core.Text{
				TestID:    "msg-link-preview-title-" + messageID,
				Content:   p.Title,
				MaxLines:  2,
				Style:     core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, LineHeight: 18},
				StyleFunc: func() core.Style { return core.Style{Color: titleCol()} },
			})
		}
		if p.Description != "" {
			textNodes = append(textNodes, core.Text{
				TestID:    "msg-link-preview-desc-" + messageID,
				Content:   p.Description,
				MaxLines:  2,
				Style:     core.Style{FontSize: 12, LineHeight: 16},
				StyleFunc: func() core.Style { return core.Style{Color: descCol()} },
			})
		}

		rowChildren := []core.Node{
			core.View{
				Style:    core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), Gap: 2, Overflow: core.Hidden},
				Children: textNodes,
			},
		}
		if len(p.ImageData) > 0 {
			rowChildren = append(rowChildren, core.Image{
				TestID:     "msg-link-preview-img-" + messageID,
				Source:     core.ImageSource{Data: p.ImageData},
				ResizeMode: core.Cover,
				Style:      core.Style{Width: core.Pt(64), Height: core.Pt(64), CornerRadius: 6, FlexShrink: 0},
			})
		}

		return core.View{
			TestID:  "msg-link-preview-" + messageID,
			Role:    core.RoleButton,
			NoFocus: true,
			OnPress: func(core.PressEvent) {
				cx.OpenURL(rawURL, nil)
			},
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				MaxWidth:     core.Pct(100),
				Overflow:     core.Hidden,
				Gap:          10,
				Padding:      core.Edges{Top: 6, Bottom: 6, Left: 10, Right: 8},
				CornerRadius: 6,
				Borders:      core.Edges{Left: 3},
			},
			StyleFunc: func() core.Style {
				if isSelf {
					tc := textCol()
					return core.Style{
						BorderColors: core.EdgeColors{Left: ui.Alpha(tc, 0.85)},
						Background:   ui.Alpha(tc, 0.14),
					}
				}
				return core.Style{
					BorderColors: core.EdgeColors{Left: app.Theme.Accent()},
					Background:   app.Theme.AccentTint(),
				}
			},
			Children: rowChildren,
		}
	})
}

func fluentEmojiCustomSpan(n textview.Custom) core.Span {
	if n.Name == "emoji" {
		if data := fluentemoji.PNG(n.Text); len(data) > 0 {
			return core.Span{
				Content: n.Text,
				Attachment: core.Image{
					Source:     core.ImageSource{Data: data},
					ResizeMode: core.Contain,
					Style:      core.Style{Width: core.Pt(18), Height: core.Pt(18), VerticalAlign: core.VerticalAlignMiddle},
				},
			}
		}
	}
	return core.Span{Content: n.Text}
}

func wrapPostStyles(node textview.Inline, styles []string) textview.Inline {
	out := node
	for _, s := range styles {
		switch s {
		case "bold":
			out = textview.Strong{Content: []textview.Inline{out}}
		case "italic":
			out = textview.Emphasis{Content: []textview.Inline{out}}
		case "underline":
			out = textview.Underline{Content: []textview.Inline{out}}
		case "lineThrough":
			out = textview.Strikethrough{Content: []textview.Inline{out}}
		}
	}
	return out
}

func bubbleTextViewStyleOf(cx *core.Scope, isSelf bool) func(textview.Part) core.Style {
	styles := ui.Themed(cx, func() textview.Styles {
		c := ui.ColorsOf(cx).Now()
		txtCol := c.Text
		linkCol := c.Accent
		codeBg := c.Raised
		codeCol := c.Code
		ruleCol := c.Line
		quoteCol := c.Muted
		if isSelf {
			txtCol = c.OnAccent
			linkCol = txtCol
			codeBg = ui.Alpha(txtCol, 0.16)
			codeCol = txtCol
			ruleCol = ui.Alpha(txtCol, 0.3)
			quoteCol = ui.Alpha(txtCol, 0.85)
		}
		codeFont := core.Style{FontFamily: ui.Mono, FontSize: 12}
		return textview.Styles{
			textview.PartRoot:            {Gap: 4, Color: txtCol, FontSize: 13, LineHeight: 19},
			textview.PartHeading:         {FontWeight: ui.Semibold, Color: txtCol},
			textview.PartHeading1:        {FontSize: 16, LineHeight: 22},
			textview.PartHeading2:        {FontSize: 15, LineHeight: 21},
			textview.PartHeading3:        {FontSize: 14, LineHeight: 20},
			textview.PartStrong:          {FontWeight: ui.Semibold},
			textview.PartEmphasis:        {FontStyle: core.FontStyleItalic},
			textview.PartUnderline:       {TextDecoration: core.TextDecorationUnderline},
			textview.PartStrikethrough:   {TextDecoration: core.TextDecorationLineThrough},
			textview.PartLink:            {Color: linkCol, TextDecoration: core.TextDecorationUnderline},
			textview.PartCode:            codeFont.Merge(core.Style{Background: codeBg, CornerRadius: 4, Color: codeCol}),
			textview.PartCodeBlock:       {Background: codeBg, CornerRadius: 8, Padding: core.Symmetric(6, 8)},
			textview.PartCodeBlockScroll: {Padding: core.All(4)},
			textview.PartCodeBlockCode:   codeFont.Merge(core.Style{LineHeight: 17, Color: codeCol}),
			textview.PartBlockquote:      {Gap: 2, Padding: core.Edges{Left: 8}, Borders: core.Edges{Left: 2}, BorderColors: core.EdgeColors{Left: ruleCol}, Color: quoteCol},
			textview.PartList:            {Gap: 2},
			textview.PartListItem:        {Direction: core.Row, Gap: 6},
			textview.PartListMarker:      {Color: quoteCol, MinWidth: core.Pt(12)},
			textview.PartListItemContent: {FlexGrow: 1, FlexShrink: 1, Gap: 2},
			textview.PartRule:            {Height: core.Pt(1), Background: ruleCol, Margin: core.Symmetric(3, 0)},
		}
	})
	return func(p textview.Part) core.Style { return styles()[p] }
}

func messageImageNode(
	cx *core.Scope,
	app *state.AppState,
	messageID, imageKey string,
	isSelf bool,
	textCol func() core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	previewOpen := core.NewSignal(cx, false)

	// Trigger async load on mount/render if not yet cached.
	app.LoadMessageResource(messageID, imageKey, "image")

	return core.View{
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = app.ResourceRev.Get()
				data, errMsg, loading := app.GetCachedResource(messageID, imageKey)
				if len(data) > 0 {
					return core.View{
						Role:    core.RoleButton,
						OnPress: func(core.PressEvent) { previewOpen.Set(true) },
						Style:   core.Style{CornerRadius: 8, Overflow: core.Hidden, AlignSelf: core.AlignStart},
						Children: []core.Node{
							core.Image{
								Source:     core.ImageSource{Data: data},
								ResizeMode: core.Contain,
								Style:      core.Style{MaxWidth: core.Pt(260), MaxHeight: core.Pt(220), Width: core.Pt(220), Height: core.Pt(150), CornerRadius: 8},
							},
						},
					}
				}
				if errMsg != "" {
					return core.View{
						Style: core.Style{
							Direction:    core.Row,
							AlignItems:   core.AlignCenter,
							Gap:          6,
							Padding:      core.Symmetric(6, 10),
							CornerRadius: 8,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: ui.Alpha(textCol(), 0.1)}
						},
						Children: []core.Node{
							core.Icon{
								SVG:       lucide.Image(),
								Style:     core.Style{FontSize: 16},
								StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
							},
							core.Text{
								Content:   "图片加载失败",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
							},
							ui.Button{
								Text:    "重试",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								OnPress: func() { app.LoadMessageResource(messageID, imageKey, "image") },
							},
						},
					}
				}
				if loading || len(data) == 0 {
					return core.View{
						Style: core.Style{
							Width:          core.Pt(180),
							Height:         core.Pt(110),
							CornerRadius:   8,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Gap:            6,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: ui.Alpha(textCol(), 0.08)}
						},
						Children: []core.Node{
							ui.Spinner{Label: "加载图片"},
							core.Text{
								Content:   "正在加载图片...",
								Style:     core.Style{FontSize: 11},
								StyleFunc: func() core.Style { return core.Style{Color: ui.Alpha(textCol(), 0.75)} },
							},
						},
					}
				}
				return nil
			}),
			ui.Dialog{
				Open:         previewOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { previewOpen.Set(open) },
				Title:        "图片预览",
				Style:        core.Style{Width: core.Pt(640), MaxWidth: core.Pct(92)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						_ = app.ResourceRev.Get()
						data, _, _ := app.GetCachedResource(messageID, imageKey)
						if len(data) == 0 {
							return core.Text{Content: "图片尚未加载", Style: core.Style{Color: colors.Muted()}}
						}
						return core.Image{
							Source:     core.ImageSource{Data: data},
							ResizeMode: core.Contain,
							Style:      core.Style{Width: core.Pct(100), Height: core.Pt(420), CornerRadius: 8},
						}
					}),
				},
				Footer: []core.Node{
					ui.Button{
						Text:    "保存图片",
						Icon:    lucide.Download,
						Variant: ui.ButtonSecondary,
						OnPress: func() {
							data, _, _ := app.GetCachedResource(messageID, imageKey)
							if len(data) == 0 {
								return
							}
							name := strings.TrimSpace(imageKey) + ".png"
							cx.SaveFile(core.SaveOptions{Name: name, Data: data}, func(saved bool, path string, err error) {
								if err != nil {
									app.Notify("保存失败", err.Error(), ui.ToastError)
								} else if saved {
									app.Notify("已保存", path, ui.ToastSuccess)
								}
							})
						},
					},
					ui.Button{
						Text:    "关闭",
						Variant: ui.ButtonPrimary,
						OnPress: func() { previewOpen.Set(false) },
					},
				},
			},
		},
	}
}

func messageFileCard(
	cx *core.Scope,
	app *state.AppState,
	messageID, fileKey, fileName string,
	isFolder bool,
	isSelf bool,
	textCol func() core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	downloading := core.NewSignal(cx, false)

	iconCol := func() core.Color {
		if isSelf {
			return textCol()
		}
		return colors.Accent()
	}
	subCol := func() core.Color {
		if isSelf {
			return ui.Alpha(textCol(), 0.8)
		}
		return colors.Muted()
	}

	icon := lucide.FileText()
	subText := "点击下载文件"
	if isFolder {
		icon = lucide.Folder()
		subText = "文件夹附件"
	}

	download := func() {
		if isFolder || downloading.Get() {
			return
		}
		downloading.Set(true)
		app.FetchMessageResource(messageID, fileKey, "file", func(data []byte, err error) {
			downloading.Set(false)
			if err != nil {
				app.Notify("下载失败", err.Error(), ui.ToastError)
				return
			}
			cx.SaveFile(core.SaveOptions{Name: fileName, Data: data}, func(saved bool, path string, saveErr error) {
				if saveErr != nil {
					app.Notify("保存失败", saveErr.Error(), ui.ToastError)
				} else if saved {
					app.Notify("下载完成", fmt.Sprintf("已保存至 %s", path), ui.ToastSuccess)
				}
			})
		})
	}

	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          10,
			Padding:      core.Symmetric(8, 10),
			CornerRadius: 10,
			BorderWidth:  1,
			MinWidth:     core.Pt(200),
			MaxWidth:     core.Pt(300),
		},
		StyleFunc: func() core.Style {
			if isSelf {
				tc := textCol()
				return core.Style{
					Background:  ui.Alpha(tc, 0.14),
					BorderColor: ui.Alpha(tc, 0.25),
				}
			}
			return core.Style{
				Background:  colors.Inset(),
				BorderColor: colors.Border(),
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(34),
					Height:         core.Pt(34),
					CornerRadius:   8,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					FlexShrink:     0,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: ui.Alpha(iconCol(), 0.14)}
				},
				Children: []core.Node{
					core.Icon{
						SVG:       icon,
						Style:     core.Style{FontSize: 18},
						StyleFunc: func() core.Style { return core.Style{Color: iconCol()} },
					},
				},
			},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), Gap: 2},
				Children: []core.Node{
					core.Text{
						Content:       fileName,
						MaxLines:      1,
						EllipsizeMode: core.EllipsizeTail,
						Style:         core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
						StyleFunc:     func() core.Style { return core.Style{Color: textCol()} },
					},
					core.Text{
						Content:   subText,
						Style:     core.Style{FontSize: 11},
						StyleFunc: func() core.Style { return core.Style{Color: subCol()} },
					},
				},
			},
			core.Show{
				When: func() bool { return !isFolder },
				Then: func(cx *core.Scope) core.Node {
					return ui.Button{
						Icon:    lucide.Download,
						Label:   "下载",
						Variant: ui.ButtonGhost,
						Size:    ui.SizeSmall,
						Busy:    downloading.Get,
						OnPress: download,
					}
				},
			},
		},
	}
}

type bubbleClusterPosition uint8

const (
	bubbleSingle bubbleClusterPosition = iota
	bubbleFirst
	bubbleMiddle
	bubbleLast
)

func (p bubbleClusterPosition) hasTail() bool {
	return p == bubbleSingle || p == bubbleLast
}

func (p bubbleClusterPosition) isFirstInGroup() bool {
	return p == bubbleSingle || p == bubbleFirst
}

const consecutiveMessageWindow = 10 * time.Minute

func sameMessageCluster(a, b models.MessageItem) bool {
	if a.Sender == nil || b.Sender == nil {
		return false
	}
	if a.Sender.ID == "" || a.Sender.ID != b.Sender.ID {
		return false
	}
	diff := a.CreatedAt().Sub(b.CreatedAt())
	if diff < 0 {
		diff = -diff
	}
	return diff < consecutiveMessageWindow
}

func computeBubbleClusterPosition(messages []models.MessageItem, index int) bubbleClusterPosition {
	if index < 0 || index >= len(messages) {
		return bubbleSingle
	}
	curr := messages[index]
	prevConsec := index > 0 && sameMessageCluster(messages[index-1], curr)
	nextConsec := index+1 < len(messages) && sameMessageCluster(curr, messages[index+1])
	switch {
	case prevConsec && nextConsec:
		return bubbleMiddle
	case prevConsec && !nextConsec:
		return bubbleLast
	case !prevConsec && nextConsec:
		return bubbleFirst
	default:
		return bubbleSingle
	}
}

const (
	bubbleTailWidth   float32 = 6
	bubbleTailHeight  float32 = 6
	bubbleLargeRadius float32 = 14
	bubbleSmallRadius float32 = 5
)

func drawChatBubble(
	d *core.Drawing,
	size core.Size,
	isSelf bool,
	pos bubbleClusterPosition,
	fill core.Color,
	border core.Color,
	hasBorder bool,
) {
	w := float32(size.Width)
	h := float32(size.Height)
	if w <= bubbleTailWidth+4 || h <= 4 {
		return
	}

	inset := float32(0)
	if hasBorder {
		inset = 0.5
	}
	minX := inset
	maxX := w - inset
	minY := inset
	maxY := h - inset

	maxR := min((maxX-minX-bubbleTailWidth)/2, (maxY-minY)/2)
	rLarge := min(bubbleLargeRadius, maxR)
	rSmall := min(bubbleSmallRadius, maxR)
	hasTail := pos.hasTail()

	d.BeginPath()
	if isSelf {
		bMinX := minX
		bMaxX := maxX - bubbleTailWidth
		rTL := rLarge
		rBL := rLarge
		rTR := rLarge
		if pos == bubbleMiddle || pos == bubbleLast {
			rTR = rSmall
		}
		rBR := rLarge
		if pos == bubbleFirst || pos == bubbleMiddle {
			rBR = rSmall
		}

		d.MoveTo(bMinX+rTL, minY)
		d.LineTo(bMaxX-rTR, minY)
		d.Arc(bMaxX-rTR, minY+rTR, rTR, -math.Pi/2, 0, false)

		if hasTail {
			tailStartY := max(minY+rTR, maxY-bubbleTailHeight-4)
			tailBaseX := max(bMinX+rBL, bMaxX-12)
			d.LineTo(bMaxX, tailStartY)
			d.CubicTo(bMaxX, maxY-2.5, maxX-2.5, maxY-0.5, maxX, maxY)
			d.CubicTo(maxX-2.5, maxY, bMaxX-5, maxY, tailBaseX, maxY)
		} else {
			d.LineTo(bMaxX, maxY-rBR)
			d.Arc(bMaxX-rBR, maxY-rBR, rBR, 0, math.Pi/2, false)
		}

		d.LineTo(bMinX+rBL, maxY)
		d.Arc(bMinX+rBL, maxY-rBL, rBL, math.Pi/2, math.Pi, false)
		d.LineTo(bMinX, minY+rTL)
		d.Arc(bMinX+rTL, minY+rTL, rTL, math.Pi, 3*math.Pi/2, false)
	} else {
		bMinX := minX + bubbleTailWidth
		bMaxX := maxX
		rTR := rLarge
		rBR := rLarge
		rTL := rLarge
		if pos == bubbleMiddle || pos == bubbleLast {
			rTL = rSmall
		}
		rBL := rLarge
		if pos == bubbleFirst || pos == bubbleMiddle {
			rBL = rSmall
		}

		d.MoveTo(bMinX+rTL, minY)
		d.LineTo(bMaxX-rTR, minY)
		d.Arc(bMaxX-rTR, minY+rTR, rTR, -math.Pi/2, 0, false)
		d.LineTo(bMaxX, maxY-rBR)
		d.Arc(bMaxX-rBR, maxY-rBR, rBR, 0, math.Pi/2, false)

		if hasTail {
			tailBaseX := min(bMaxX-rBR, bMinX+12)
			tailEndY := max(minY+rTL, maxY-bubbleTailHeight-4)
			d.LineTo(tailBaseX, maxY)
			d.CubicTo(bMinX+5, maxY, minX+2.5, maxY, minX, maxY)
			d.CubicTo(minX+2.5, maxY-0.5, bMinX, maxY-2.5, bMinX, tailEndY)
		} else {
			d.LineTo(bMinX+rBL, maxY)
			d.Arc(bMinX+rBL, maxY-rBL, rBL, math.Pi/2, math.Pi, false)
		}

		d.LineTo(bMinX, minY+rTL)
		d.Arc(bMinX+rTL, minY+rTL, rTL, math.Pi, 3*math.Pi/2, false)
	}
	d.ClosePath()

	d.SetFillColor(fill)
	d.Fill()
	if hasBorder {
		d.SetStrokeColor(border)
		d.SetLineWidth(1)
		d.Stroke()
	}
}

func systemMessageRow(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
) core.Node {
	m := item()
	pill := core.View{
		TestID: "msg-system-" + m.MessageID,
		Style: core.Style{
			MaxWidth:     core.Pct(80),
			Padding:      core.Symmetric(4, 12),
			CornerRadius: 12,
		},
		StyleFunc: func() core.Style {
			return core.Style{
				Background: app.Theme.TrackMuted(),
			}
		},
		Children: []core.Node{
			core.Text{
				TestID:   "msg-system-text-" + m.MessageID,
				Content:  m.ParseContent(),
				MaxLines: 3,
				Style:    core.Style{FontSize: 12, LineHeight: 16, TextAlign: core.TextAlignCenter},
				StyleFunc: func() core.Style {
					return core.Style{Color: app.Theme.Muted()}
				},
			},
		},
	}

	content := core.Show{
		When: app.CopyRawMessageEnabled,
		Then: func(cx *core.Scope) core.Node {
			return ui.ContextMenu{
				TestID:  "msg-context-menu-" + m.MessageID,
				Trigger: pill,
				Children: []core.Node{
					ui.MenuItem{
						TestID: "msg-menu-copy-raw-" + m.MessageID,
						Text:   "复制原始内容",
						Icon:   lucide.Braces,
						OnSelect: func() {
							if raw := item().RawJSON(); raw != "" {
								cx.SetClipboard(raw)
								app.Notify("已复制", "已复制原始消息内容到剪贴板", ui.ToastSuccess)
							}
						},
					},
				},
			}
		},
		Else: func(cx *core.Scope) core.Node {
			return pill
		},
	}

	return core.View{
		TestID: "msg-row-" + m.MessageID,
		Style: core.Style{
			Direction:      core.Row,
			JustifyContent: core.JustifyCenter,
			AlignItems:     core.AlignCenter,
			Margin:         core.Symmetric(4, 0),
		},
		Children: []core.Node{content},
	}
}

func messageBubble(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
	index func() int,
	currentUserID func() string,
) core.Node {
	m := item()
	if m.MsgType == "system" {
		return systemMessageRow(cx, app, item)
	}
	senderID := ""
	if m.Sender != nil {
		senderID = m.Sender.ID
	}
	isSelf := currentUserID() != "" && senderID == currentUserID()
	senderName := app.ResolveSenderName(senderID)

	posMemo := core.NewMemo(cx, func() bubbleClusterPosition {
		return computeBubbleClusterPosition(app.Messages.Get(), index())
	})
	hasTail := func() bool { return posMemo.Get().hasTail() }
	isLeft := func() bool { return !isSelf || app.ChatMessageAlignment() == models.MessageAlignmentLeftOnly }
	tailOnRight := func() bool { return isSelf && app.ChatMessageAlignment() != models.MessageAlignmentLeftOnly }
	isGroupChat := func() bool {
		c := app.SelectedChat.Get()
		return c != nil && !c.IsP2P()
	}
	showSenderHeader := func() bool { return !isSelf && isGroupChat() && posMemo.Get().isFirstInGroup() }

	textCol := func() core.Color {
		if isSelf {
			return app.Theme.OnAccent()
		}
		return app.Theme.Text()
	}
	timeCol := func() core.Color {
		if isSelf {
			return ui.Alpha(app.Theme.OnAccent(), 0.7)
		}
		return app.Theme.Faint()
	}

	bubbleNode := core.View{
		TestID: "msg-bubble-" + m.MessageID,
		Style:  core.Style{Position: core.Relative, MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.Canvas{
				TestID: "msg-bubble-shape-" + m.MessageID,
				LabelFunc: func() string {
					if hasTail() {
						return "tail"
					}
					return "no-tail"
				},
				Style: core.Style{
					Position:      core.Absolute,
					Top:           core.Pt(0),
					Right:         core.Pt(0),
					Bottom:        core.Pt(0),
					Left:          core.Pt(0),
					PointerEvents: core.PointerEventsNone,
				},
				Draw: func(d *core.Drawing, size core.Size) {
					pos := posMemo.Get()
					if isSelf {
						drawChatBubble(d, size, tailOnRight(), pos, app.Theme.AccentFill(), 0, false)
					} else {
						drawChatBubble(d, size, false, pos, app.Theme.Surface(), app.Theme.Border(), true)
					}
				},
			},
			core.View{
				Style: core.Style{Gap: 4, MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
				StyleFunc: func() core.Style {
					if tailOnRight() {
						return core.Style{Padding: core.Edges{Top: 8, Bottom: 8, Left: 12, Right: 12 + core.Points(bubbleTailWidth)}}
					}
					return core.Style{Padding: core.Edges{Top: 8, Bottom: 8, Left: 12 + core.Points(bubbleTailWidth), Right: 12}}
				},
				Children: []core.Node{
					core.Show{
						When: showSenderHeader,
						Then: func(cx *core.Scope) core.Node {
							return core.Text{
								TestID:  "msg-sender-" + m.MessageID,
								Content: senderName,
								Style:   core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold},
								StyleFunc: func() core.Style {
									return core.Style{Color: app.Theme.Accent()}
								},
							}
						},
					},
					messageBubbleContent(cx, app, item, isSelf, textCol),
					core.View{
						Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd},
						Children: []core.Node{
							core.Text{
								Content:   m.FormattedTime(),
								Style:     core.Style{FontSize: 10},
								StyleFunc: func() core.Style { return core.Style{Color: timeCol()} },
							},
						},
					},
				},
			},
		},
	}

	hovered := core.NewSignal(cx, false)

	menuItems := []core.Node{
		core.Show{
			When: func() bool { return !item().Deleted },
			Then: func(cx *core.Scope) core.Node {
				return ui.MenuItem{
					TestID: "msg-menu-reply-" + m.MessageID,
					Text:   "回复",
					Icon:   lucide.Reply,
					OnSelect: func() {
						v := item()
						app.ReplyingTo.Set(&v)
					},
				}
			},
		},
		core.Show{
			When: func() bool { return !item().Deleted },
			Then: func(cx *core.Scope) core.Node {
				return ui.MenuItem{
					TestID: "msg-menu-copy-" + m.MessageID,
					Text:   "复制文本",
					Icon:   lucide.Copy,
					OnSelect: func() {
						if text := item().ParseContent(); text != "" {
							cx.SetClipboard(text)
						}
					},
				}
			},
		},
		core.Show{
			When: app.CopyRawMessageEnabled,
			Then: func(cx *core.Scope) core.Node {
				return ui.MenuItem{
					TestID: "msg-menu-copy-raw-" + m.MessageID,
					Text:   "复制原始内容",
					Icon:   lucide.Braces,
					OnSelect: func() {
						if raw := item().RawJSON(); raw != "" {
							cx.SetClipboard(raw)
							app.Notify("已复制", "已复制原始消息内容到剪贴板", ui.ToastSuccess)
						}
					},
				}
			},
		},
	}
	if isSelf {
		menuItems = append(menuItems,
			core.Show{
				When: func() bool { return !item().Deleted },
				Then: func(cx *core.Scope) core.Node {
					return ui.MenuItem{
						TestID: "msg-menu-recall-" + m.MessageID,
						Text:   "撤回",
						Icon:   lucide.Undo2,
						OnSelect: func() {
							app.RecallMessage(item().MessageID)
						},
					}
				},
			},
			core.Show{
				When: func() bool { return !item().Deleted },
				Then: func(cx *core.Scope) core.Node {
					return ui.MenuItem{
						TestID:  "msg-menu-delete-" + m.MessageID,
						Text:    "删除",
						Icon:    lucide.Trash,
						Variant: ui.MenuItemDanger,
						OnSelect: func() {
							app.DeleteLocalMessage(item().MessageID)
						},
					}
				},
			},
		)
	}

	bubbleWithReply := core.View{
		TestID: "msg-hover-area-" + m.MessageID,
		Style:  core.Style{Position: core.Relative, MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
		OnMouseEnter: func(core.MouseEvent) {
			hovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			hovered.Set(false)
		},
		Children: []core.Node{
			bubbleNode,
			core.Show{
				When: func() bool { return !isSelf && !item().Deleted && hovered.Get() },
				Then: func(cx *core.Scope) core.Node {
					return core.View{
						TestID:  "msg-hover-reply-" + m.MessageID,
						NoFocus: true,
						Style: core.Style{
							Position:     core.Absolute,
							Top:          core.Pt(-10),
							Right:        core.Pt(-8),
							CornerRadius: 12,
							Padding:      core.Edges{Top: 3, Bottom: 3, Left: 8, Right: 8},
							BorderWidth:  1,
						},
						StyleFunc: func() core.Style {
							return core.Style{
								Background:  app.Theme.Surface(),
								BorderColor: app.Theme.Border(),
							}
						},
						OnPress: func(core.PressEvent) {
							v := item()
							app.ReplyingTo.Set(&v)
						},
						Children: []core.Node{
							core.Text{
								Content: "回复",
								Style:   core.Style{FontSize: 11, FontWeight: core.FontWeightMedium},
								StyleFunc: func() core.Style {
									return core.Style{Color: app.Theme.Text()}
								},
							},
						},
					}
				},
			},
		},
	}

	bubbleWithMenu := core.Show{
		When: func() bool { return !item().Deleted || app.CopyRawMessageEnabled() },
		Then: func(cx *core.Scope) core.Node {
			return ui.ContextMenu{
				TestID:   "msg-context-menu-" + m.MessageID,
				Style:    core.Style{MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
				Trigger:  bubbleWithReply,
				Children: menuItems,
			}
		},
		Else: func(cx *core.Scope) core.Node {
			return bubbleNode
		},
	}

	rowChildren := []core.Node{
		core.Show{
			When: func() bool { return isLeft() && app.ShowChatAvatar() },
			Then: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Width: core.Pt(32), FlexShrink: 0, AlignItems: core.AlignCenter, JustifyContent: core.JustifyEnd},
					Children: []core.Node{
						core.Show{
							When: hasTail,
							Then: func(cx *core.Scope) core.Node {
								return ui.Avatar{
									TestID: "msg-avatar-" + m.MessageID,
									Name:   senderName,
									Size:   32,
								}
							},
							Else: func(cx *core.Scope) core.Node {
								return core.View{Style: core.Style{Width: core.Pt(32), Height: core.Pt(32)}}
							},
						},
					},
				}
			},
		},
		core.View{
			Style: core.Style{MaxWidth: core.Pct(80), MinWidth: core.Pt(0), FlexShrink: 1, Gap: 3},
			StyleFunc: func() core.Style {
				if tailOnRight() {
					return core.Style{AlignItems: core.AlignEnd}
				}
				return core.Style{AlignItems: core.AlignStart}
			},
			Children: []core.Node{
				bubbleWithMenu,
			},
		},
	}

	return core.View{
		TestID: "msg-row-" + m.MessageID,
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignEnd,
			Gap:        8,
		},
		StyleFunc: func() core.Style {
			st := core.Style{JustifyContent: core.JustifyStart}
			if tailOnRight() {
				st.JustifyContent = core.JustifyEnd
			}
			if index() > 0 && posMemo.Get().isFirstInGroup() {
				st.Margin = core.Edges{Top: 8}
			}
			return st
		},
		Children: rowChildren,
	}
}
