package views

import (
	"fmt"
	"strings"

	"github.com/larkite/larkite/internal/assets/fluentemoji"
	"github.com/larkite/larkite/internal/models"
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
	textCol core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	return core.Dynamic(func(cx *core.Scope) core.Node {
		m := item()
		if m.Deleted {
			return core.Text{
				Content: "此消息已撤回",
				Style:   core.Style{FontSize: 13, FontStyle: core.FontStyleItalic, Color: ui.Alpha(textCol, 0.7)},
			}
		}

		switch m.MsgType {
		case "image":
			imgKey := m.ImageKey()
			if imgKey == "" {
				return core.Text{Content: "[图片]", Style: core.Style{FontSize: 13, Color: textCol}}
			}
			return messageImageNode(cx, app, m.MessageID, imgKey, isSelf, textCol)

		case "file", "media", "audio":
			fileKey, fileName := m.FileInfo()
			if fileKey == "" {
				return core.Text{Content: m.ParseContent(), Selectable: core.SelectableOn, Style: core.Style{FontSize: 13, Color: textCol}}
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
				return core.Text{Content: m.ParseContent(), Selectable: core.SelectableOn, Style: core.Style{FontSize: 13, Color: textCol}}
			}
			return messagePostNode(cx, app, m.MessageID, parsed, isSelf, textCol, colors)

		default:
			txt := m.ParseContent()
			if textContainsFluentEmoji(txt) {
				var blocks []textview.Block
				for _, line := range strings.Split(txt, "\n") {
					blocks = append(blocks, textview.Paragraph{Content: textWithFluentEmojis(line)})
				}
				return textview.TextView{
					Document:   textview.Document{Blocks: blocks},
					Selectable: true,
					OpenLinks:  true,
					CustomSpan: fluentEmojiCustomSpan,
					StyleOf:    bubbleTextViewStyleOf(cx, isSelf, textCol),
				}
			}
			return core.Text{
				Content:    txt,
				Selectable: core.SelectableOn,
				Style:      core.Style{FontSize: 13, LineHeight: 19, Color: textCol},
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
	textCol core.Color,
	colors ui.Colors,
) core.Node {
	var children []core.Node
	if post.Title != "" {
		children = append(children, core.Text{
			Content:    post.Title,
			Selectable: core.SelectableOn,
			Style:      core.Style{FontSize: 14, FontWeight: core.FontWeightSemibold, Color: textCol},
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
			StyleOf:    bubbleTextViewStyleOf(cx, isSelf, textCol),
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
				StyleOf:    bubbleTextViewStyleOf(cx, isSelf, textCol),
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
		return core.Text{Content: "[富文本消息]", Style: core.Style{FontSize: 13, Color: textCol}}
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

func bubbleTextViewStyleOf(cx *core.Scope, isSelf bool, textCol core.Color) func(textview.Part) core.Style {
	styles := ui.Themed(cx, func() textview.Styles {
		c := ui.ColorsOf(cx).Now()
		linkCol := c.Accent
		codeBg := c.Raised
		codeCol := c.Code
		ruleCol := c.Line
		quoteCol := c.Muted
		if isSelf {
			linkCol = textCol
			codeBg = ui.Alpha(textCol, 0.16)
			codeCol = textCol
			ruleCol = ui.Alpha(textCol, 0.3)
			quoteCol = ui.Alpha(textCol, 0.85)
		}
		codeFont := core.Style{FontFamily: ui.Mono, FontSize: 12}
		return textview.Styles{
			textview.PartRoot:            {Gap: 4, Color: textCol, FontSize: 13, LineHeight: 19},
			textview.PartHeading:         {FontWeight: ui.Semibold, Color: textCol},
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
	textCol core.Color,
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
							Direction:  core.Row,
							AlignItems: core.AlignCenter,
							Gap:        6,
							Padding:    core.Symmetric(6, 10),
							CornerRadius: 8,
							Background: ui.Alpha(textCol, 0.1),
						},
						Children: []core.Node{
							core.Icon{SVG: lucide.Image(), Style: core.Style{FontSize: 16, Color: textCol}},
							core.Text{Content: "图片加载失败", Style: core.Style{FontSize: 12, Color: textCol}},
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
							Background:     ui.Alpha(textCol, 0.08),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Gap:            6,
						},
						Children: []core.Node{
							ui.Spinner{Label: "加载图片"},
							core.Text{Content: "正在加载图片...", Style: core.Style{FontSize: 11, Color: ui.Alpha(textCol, 0.75)}},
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
	textCol core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	downloading := core.NewSignal(cx, false)

	cardBg := colors.Inset()
	borderCol := colors.Border()
	iconCol := colors.Accent()
	subCol := colors.Muted()
	if isSelf {
		cardBg = ui.Alpha(textCol, 0.14)
		borderCol = ui.Alpha(textCol, 0.25)
		iconCol = textCol
		subCol = ui.Alpha(textCol, 0.8)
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
			Background:   cardBg,
			BorderWidth:  1,
			BorderColor:  borderCol,
			MinWidth:     core.Pt(200),
			MaxWidth:     core.Pt(300),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(34),
					Height:         core.Pt(34),
					CornerRadius:   8,
					Background:     ui.Alpha(iconCol, 0.14),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					FlexShrink:     0,
				},
				Children: []core.Node{
					core.Icon{SVG: icon, Style: core.Style{FontSize: 18, Color: iconCol}},
				},
			},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0), Gap: 2},
				Children: []core.Node{
					core.Text{
						Content:       fileName,
						MaxLines:      1,
						EllipsizeMode: core.EllipsizeTail,
						Style:         core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, Color: textCol},
					},
					core.Text{
						Content: subText,
						Style:   core.Style{FontSize: 11, Color: subCol},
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
