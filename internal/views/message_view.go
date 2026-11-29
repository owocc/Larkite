package views

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	_ "golang.org/x/image/webp"
)

func messageBubbleContent(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
	onAccent func() bool,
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
			return messageImageNode(cx, app, m.MessageID, imgKey, onAccent(), textCol)

		case "sticker":
			fileKey, _ := m.FileInfo()
			if fileKey == "" {
				return core.Text{
					Content:   m.ParseContent(),
					Style:     core.Style{FontSize: 13},
					StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
				}
			}
			return messageStickerNode(cx, app, m.MessageID, fileKey, textCol)

		case "media":
			fileKey, fileName := m.FileInfo()
			coverKey := m.ImageKey()
			if fileKey != "" {
				if fileName == "" {
					fileName = "视频文件.mp4"
				}
				return messageVideoNode(cx, app, m.MessageID, fileKey, coverKey, fileName, textCol)
			}
			return core.Text{
				Content:    m.ParseContent(),
				Selectable: core.SelectableOn,
				Style:      core.Style{FontSize: 13},
				StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
			}

		case "file", "audio":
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
			return messageFileCard(cx, app, m.MessageID, fileKey, fileName, false, onAccent, textCol)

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
			return messagePostNode(cx, app, m.MessageID, parsed, onAccent, textCol, colors)

		case "interactive":
			card := m.ParseInteractiveContent()
			if card == nil {
				return core.Text{
					Content:    m.ParseContent(),
					Selectable: core.SelectableOn,
					Style:      core.Style{FontSize: 13},
					StyleFunc:  func() core.Style { return core.Style{Color: textCol()} },
				}
			}
			return messageInteractiveCard(cx, app, m.MessageID, card, onAccent, textCol, colors)

		default:
			txt := m.ParseContent()
			firstURL := services.ExtractFirstURL(txt)

			var textNode core.Node
			if firstURL != "" {
				var blocks []textview.Block
				for _, line := range strings.Split(txt, "\n") {
					blocks = append(blocks, textview.Paragraph{Content: textWithLinks(line)})
				}
				textNode = textview.TextView{
					Document:   textview.Document{Blocks: blocks},
					Selectable: true,
					OpenLinks:  true,
					StyleOf:    bubbleTextViewStyleOf(cx, onAccent),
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
					linkPreviewCard(cx, app, m.MessageID, firstURL, onAccent, textCol),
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
	onAccent func() bool,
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

	children = append(children, renderPostRows(cx, app, messageID, post.Rows, onAccent, textCol)...)

	for _, att := range post.Files {
		name := att.FileName
		if name == "" {
			if att.IsFolder {
				name = "文件夹"
			} else {
				name = "附件文件"
			}
		}
		children = append(children, messageFileCard(cx, app, messageID, att.FileKey, name, att.IsFolder, onAccent, textCol))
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

func messageInteractiveCard(
	cx *core.Scope,
	app *state.AppState,
	messageID string,
	card *models.ParsedInteractive,
	onAccent func() bool,
	textCol func() core.Color,
	colors ui.Colors,
) core.Node {
	cardTextCol := func() core.Color {
		if onAccent() {
			return textCol()
		}
		return app.Theme.Text()
	}

	var cardChildren []core.Node
	if card.Title != "" {
		cardChildren = append(cardChildren, core.View{
			TestID: "msg-card-header-" + messageID,
			Style: core.Style{
				Padding: core.Symmetric(8, 12),
				Borders: core.Edges{Bottom: 1},
			},
			StyleFunc: func() core.Style {
				if onAccent() {
					tc := textCol()
					return core.Style{
						Background:   ui.Alpha(tc, 0.14),
						BorderColors: core.EdgeColors{Bottom: ui.Alpha(tc, 0.2)},
					}
				}
				return core.Style{
					Background:   app.Theme.AccentTint(),
					BorderColors: core.EdgeColors{Bottom: colors.Border()},
				}
			},
			Children: []core.Node{
				core.Text{
					TestID:     "msg-card-title-" + messageID,
					Content:    card.Title,
					Selectable: core.SelectableOn,
					Style:      core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold},
					StyleFunc: func() core.Style {
						if onAccent() {
							return core.Style{Color: textCol()}
						}
						return core.Style{Color: app.Theme.Accent()}
					},
				},
			},
		})
	}

	bodyChildren := renderPostRows(cx, app, messageID, card.Rows, onAccent, cardTextCol)
	if len(card.Actions) > 0 {
		var actionButtons []core.Node
		for _, act := range card.Actions {
			a := act
			actionButtons = append(actionButtons, ui.Button{
				Text:    a.Text,
				Variant: ui.ButtonSecondary,
				Size:    ui.SizeSmall,
				OnPress: func() {
					if a.URL != "" {
						cx.OpenURL(a.URL, nil)
					}
				},
			})
		}
		bodyChildren = append(bodyChildren, core.View{
			Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, Margin: core.Edges{Top: 4}},
			Children: actionButtons,
		})
	}

	if len(bodyChildren) > 0 {
		cardChildren = append(cardChildren, core.View{
			TestID:   "msg-card-body-" + messageID,
			Style:    core.Style{Padding: core.Symmetric(8, 12), Gap: 4},
			Children: bodyChildren,
		})
	}

	return core.View{
		TestID: "msg-card-" + messageID,
		Style: core.Style{
			MinWidth:     core.Pt(220),
			MaxWidth:     core.Pt(380),
			CornerRadius: 10,
			BorderWidth:  1,
			Overflow:     core.Hidden,
		},
		StyleFunc: func() core.Style {
			if onAccent() {
				tc := textCol()
				return core.Style{
					Background:  ui.Alpha(tc, 0.1),
					BorderColor: ui.Alpha(tc, 0.25),
				}
			}
			return core.Style{
				Background:  colors.Surface(),
				BorderColor: colors.Border(),
			}
		},
		Children: cardChildren,
	}
}

func renderPostRows(
	cx *core.Scope,
	app *state.AppState,
	messageID string,
	rows [][]models.PostElement,
	onAccent func() bool,
	textCol func() core.Color,
) []core.Node {
	var children []core.Node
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
			StyleOf:    bubbleTextViewStyleOf(cx, onAccent),
		})
		pendingBlocks = nil
	}

	for _, row := range rows {
		if len(row) == 1 && row[0].Tag == "md" {
			flushBlocks()
			mdDoc := textview.Parse(row[0].Text)
			children = append(children, textview.TextView{
				Document:   mdDoc,
				Selectable: true,
				OpenLinks:  true,
				StyleOf:    bubbleTextViewStyleOf(cx, onAccent),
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
		flushParagraph := func() {
			if len(inlines) > 0 {
				pendingBlocks = append(pendingBlocks, textview.Paragraph{Content: inlines})
				inlines = nil
			}
		}

		for _, elem := range row {
			switch elem.Tag {
			case "img":
				flushParagraph()
				flushBlocks()
				if elem.ImageKey != "" {
					children = append(children, messageImageNode(cx, app, messageID, elem.ImageKey, onAccent(), textCol))
				}
			case "media":
				flushParagraph()
				flushBlocks()
				if elem.FileKey != "" {
					children = append(children, messageVideoNode(cx, app, messageID, elem.FileKey, elem.ImageKey, "视频文件.mp4", textCol))
				}
			case "text":
				lines := strings.Split(elem.Text, "\n")
				for i, line := range lines {
					if i > 0 {
						flushParagraph()
					}
					if line != "" {
						part := elem
						part.Text = line
						inlines = append(inlines, postElemToInlines(part)...)
					} else if i > 0 && i < len(lines)-1 {
						// Preserve explicit blank lines (e.g. "\n\n") as spacing
						pendingBlocks = append(pendingBlocks, textview.Paragraph{Content: []textview.Inline{textview.Text{Text: " "}}})
					}
				}
			default:
				inlines = append(inlines, postElemToInlines(elem)...)
			}
		}
		flushParagraph()
	}
	flushBlocks()
	return children
}

func postElemToInlines(elem models.PostElement) []textview.Inline {
	switch elem.Tag {
	case "text":
		if elem.Text == "" {
			return nil
		}
		return []textview.Inline{wrapPostStyles(textview.Text{Text: elem.Text}, elem.Styles)}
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
			return []textview.Inline{textview.Text{Text: elem.Text}}
		}
		return nil
	}
}

func textWithLinks(text string) []textview.Inline {
	urls := services.ExtractURLs(text)
	if len(urls) == 0 {
		if text == "" {
			return nil
		}
		return []textview.Inline{textview.Text{Text: text}}
	}
	var out []textview.Inline
	rest := text
	for _, u := range urls {
		idx := strings.Index(rest, u)
		if idx < 0 {
			continue
		}
		if idx > 0 {
			out = append(out, textview.Text{Text: rest[:idx]})
		}
		out = append(out, textview.Link{
			URL:     u,
			Content: []textview.Inline{textview.Text{Text: u}},
		})
		rest = rest[idx+len(u):]
	}
	if rest != "" {
		out = append(out, textview.Text{Text: rest})
	}
	return out
}

func linkPreviewCard(
	cx *core.Scope,
	app *state.AppState,
	messageID, rawURL string,
	onAccent func() bool,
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
			if onAccent() {
				return textCol()
			}
			return app.Theme.Accent()
		}
		titleCol := func() core.Color {
			if onAccent() {
				return textCol()
			}
			return app.Theme.Text()
		}
		descCol := func() core.Color {
			if onAccent() {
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
				if onAccent() {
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

func bubbleTextViewStyleOf(cx *core.Scope, onAccent func() bool) func(textview.Part) core.Style {
	styles := ui.Themed(cx, func() textview.Styles {
		c := ui.ColorsOf(cx).Now()
		txtCol := c.Text
		linkCol := c.Accent
		codeBg := c.Raised
		codeCol := c.Code
		ruleCol := c.Line
		quoteCol := c.Muted
		if onAccent() {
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

const messageImageMaxWidth core.Points = 260

func imageDimensions(data []byte) core.Size {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return core.Size{}
	}
	return core.Size{Width: core.Points(cfg.Width), Height: core.Points(cfg.Height)}
}

const mediaCornerRadius core.Points = 13

func sizedMediaImage(
	data []byte,
	testID string,
	resolvedSize *core.Signal[core.Size],
) core.Image {
	natSize := imageDimensions(data)
	if natSize.Width <= 0 || natSize.Height <= 0 {
		natSize = resolvedSize.Get()
	}
	maxW := messageImageMaxWidth
	if natSize.Width > 0 && natSize.Width < maxW {
		maxW = natSize.Width
	}
	imgStyle := core.Style{
		MaxWidth:     core.Pt(maxW),
		CornerRadius: mediaCornerRadius,
	}
	if natSize.Width > 0 && natSize.Height > 0 {
		imgStyle.AspectRatio = float32(natSize.Width) / float32(natSize.Height)
	} else {
		imgStyle.Width = core.Pt(220)
		imgStyle.Height = core.Pt(150)
	}
	return core.Image{
		TestID:     testID,
		Source:     core.ImageSource{Data: data, Size: natSize},
		ResizeMode: core.Contain,
		Style:      imgStyle,
		OnLoad: func(pixels core.Size) {
			if pixels.Width > 0 && pixels.Height > 0 && resolvedSize.Get() != pixels {
				resolvedSize.Set(pixels)
			}
		},
	}
}

const stickerMaxSize core.Points = 140

func sizedStickerImage(
	data []byte,
	testID string,
	resolvedSize *core.Signal[core.Size],
) core.Image {
	natSize := imageDimensions(data)
	if natSize.Width <= 0 || natSize.Height <= 0 {
		natSize = resolvedSize.Get()
	}
	imgStyle := core.Style{
		MaxWidth:  core.Pt(stickerMaxSize),
		MaxHeight: core.Pt(stickerMaxSize),
	}
	if natSize.Width > 0 && natSize.Height > 0 {
		w, h := natSize.Width, natSize.Height
		if w > stickerMaxSize || h > stickerMaxSize {
			scale := stickerMaxSize / w
			if hScale := stickerMaxSize / h; hScale < scale {
				scale = hScale
			}
			w *= scale
			h *= scale
		}
		imgStyle.Width = core.Pt(w)
		imgStyle.Height = core.Pt(h)
	} else {
		imgStyle.Width = core.Pt(120)
		imgStyle.Height = core.Pt(120)
	}
	return core.Image{
		TestID:     testID,
		Source:     core.ImageSource{Data: data, Size: natSize},
		ResizeMode: core.Contain,
		Style:      imgStyle,
		OnLoad: func(pixels core.Size) {
			if pixels.Width > 0 && pixels.Height > 0 && resolvedSize.Get() != pixels {
				resolvedSize.Set(pixels)
			}
		},
	}
}

func messageStickerNode(
	cx *core.Scope,
	app *state.AppState,
	messageID, fileKey string,
	textCol func() core.Color,
) core.Node {
	resolvedSize := core.NewSignal(cx, core.Size{})
	app.LoadStickerResource(messageID, fileKey)

	return core.View{
		Style: core.Style{MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = app.ResourceRev.Get()
				data, errMsg, loading := app.GetCachedResource(messageID, fileKey)
				if len(data) > 0 {
					return sizedStickerImage(data, "msg-sticker-"+messageID+"-"+fileKey, resolvedSize)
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
								Content:   "表情加载失败",
								Style:     core.Style{FontSize: 12},
								StyleFunc: func() core.Style { return core.Style{Color: textCol()} },
							},
							ui.Button{
								Text:    "重试",
								Variant: ui.ButtonGhost,
								Size:    ui.SizeSmall,
								OnPress: func() { app.LoadStickerResource(messageID, fileKey) },
							},
						},
					}
				}
				if loading || len(data) == 0 {
					return core.View{
						Style: core.Style{
							Width:          core.Pt(120),
							Height:         core.Pt(120),
							CornerRadius:   12,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							Gap:            6,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: ui.Alpha(textCol(), 0.08)}
						},
						Children: []core.Node{
							ui.Spinner{Label: "加载表情"},
						},
					}
				}
				return nil
			}),
		},
	}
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
	resolvedSize := core.NewSignal(cx, core.Size{})

	// Trigger async load on mount/render if not yet cached.
	app.LoadMessageResource(messageID, imageKey, "image")

	return core.View{
		Style: core.Style{MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = app.ResourceRev.Get()
				data, errMsg, loading := app.GetCachedResource(messageID, imageKey)
				if len(data) > 0 {
					return core.View{
						Role:    core.RoleButton,
						OnPress: func(core.PressEvent) { previewOpen.Set(true) },
						Style:   core.Style{CornerRadius: mediaCornerRadius, Overflow: core.Hidden, AlignSelf: core.AlignStart, MaxWidth: core.Pct(100)},
						Children: []core.Node{
							sizedMediaImage(data, "msg-image-"+messageID+"-"+imageKey, resolvedSize),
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

func messageVideoNode(
	cx *core.Scope,
	app *state.AppState,
	messageID, fileKey, coverKey, fileName string,
	textCol func() core.Color,
) core.Node {
	downloading := core.NewSignal(cx, false)
	playerOpen := core.NewSignal(cx, false)
	videoPath := core.NewSignal(cx, app.GetCachedVideoPath(messageID, fileKey))
	playError := core.NewSignal(cx, "")
	resolvedSize := core.NewSignal(cx, core.Size{})

	if coverKey != "" {
		app.LoadMessageResource(messageID, coverKey, "image")
	}

	openOrDownload := func() {
		if downloading.Get() {
			return
		}
		if cached := app.GetCachedVideoPath(messageID, fileKey); cached != "" {
			playError.Set("")
			videoPath.Set(cached)
			playerOpen.Set(true)
			return
		}
		downloading.Set(true)
		playError.Set("")
		app.EnsureVideoCached(messageID, fileKey, fileName, func(localPath string, err error) {
			downloading.Set(false)
			if err != nil {
				app.Notify("视频缓存失败", err.Error(), ui.ToastError)
				return
			}
			videoPath.Set(localPath)
			playerOpen.Set(true)
		})
	}

	saveCachedVideo := func() {
		p := videoPath.Get()
		if p == "" {
			return
		}
		data, err := os.ReadFile(p)
		if err != nil {
			app.Notify("读取缓存视频失败", err.Error(), ui.ToastError)
			return
		}
		cx.SaveFile(core.SaveOptions{Name: fileName, Data: data}, func(saved bool, path string, saveErr error) {
			if saveErr != nil {
				app.Notify("保存失败", saveErr.Error(), ui.ToastError)
			} else if saved {
				app.Notify("保存完成", fmt.Sprintf("已保存至 %s", path), ui.ToastSuccess)
			}
		})
	}

	openExternalVideo := func() {
		p := videoPath.Get()
		if p == "" {
			return
		}
		cx.OpenFile(core.SharedFile{Path: p, Name: fileName}, func(opened bool, err error) {
			if err != nil || !opened {
				msg := "无法调用外部播放器"
				if err != nil {
					msg = err.Error()
				}
				app.Notify("外部打开失败", msg, ui.ToastError)
			}
		})
	}

	return core.View{
		Style: core.Style{MaxWidth: core.Pct(100), MinWidth: core.Pt(0), Overflow: core.Hidden},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = app.ResourceRev.Get()
				var data []byte
				if coverKey != "" {
					data, _, _ = app.GetCachedResource(messageID, coverKey)
				}
				isCached := app.GetCachedVideoPath(messageID, fileKey) != ""
				var coverNode core.Node
				if len(data) > 0 {
					coverNode = sizedMediaImage(data, "msg-video-cover-"+messageID+"-"+coverKey, resolvedSize)
				} else {
					coverNode = core.View{
						Style: core.Style{
							Width:          core.Pt(230),
							Height:         core.Pt(144),
							MaxWidth:       core.Pct(100),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyEnd,
							Padding:        core.All(10),
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: core.RGBA(0x111827, 0.78)}
						},
						Children: []core.Node{
							core.Text{
								Content:       fileName,
								MaxLines:      1,
								EllipsizeMode: core.EllipsizeTail,
								Style:         core.Style{FontSize: 11, Color: core.RGBA(0xffffff, 0.85)},
							},
						},
					}
				}
				overlayChildren := []core.Node{
					coverNode,
					core.View{
						Style: core.Style{
							Position:       core.Absolute,
							Top:            core.Pt(0),
							Right:          core.Pt(0),
							Bottom:         core.Pt(0),
							Left:           core.Pt(0),
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
							PointerEvents:  core.PointerEventsNone,
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Width:          core.Pt(46),
									Height:         core.Pt(46),
									CornerRadius:   23,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									Background:     core.RGBA(0x000000, 0.52),
								},
								Children: []core.Node{
									core.Show{
										When: downloading.Get,
										Then: func(cx *core.Scope) core.Node {
											return ui.Spinner{Label: "缓存视频中"}
										},
										Else: func(cx *core.Scope) core.Node {
											return core.Icon{
												SVG:   lucide.Play(),
												Style: core.Style{FontSize: 20, Color: core.RGB(0xffffff)},
											}
										},
									},
								},
							},
						},
					},
				}
				if isCached {
					overlayChildren = append(overlayChildren, core.View{
						Style: core.Style{
							Position:      core.Absolute,
							Top:           core.Pt(6),
							Left:          core.Pt(6),
							Padding:       core.Symmetric(2, 6),
							CornerRadius:  8,
							Background:    core.RGBA(0x000000, 0.50),
							PointerEvents: core.PointerEventsNone,
						},
						Children: []core.Node{
							core.Text{
								Content: "已缓存",
								Style:   core.Style{FontSize: 10, FontWeight: core.FontWeightMedium, Color: core.RGB(0xffffff)},
							},
						},
					})
				}
				return core.View{
					TestID:  "msg-video-trigger-" + messageID,
					Role:    core.RoleButton,
					OnPress: func(core.PressEvent) { openOrDownload() },
					Style: core.Style{
						Position:     core.Relative,
						CornerRadius: mediaCornerRadius,
						Overflow:     core.Hidden,
						AlignSelf:    core.AlignStart,
						MaxWidth:     core.Pct(100),
					},
					Children: overlayChildren,
				}
			}),
			ui.Dialog{
				Open:         playerOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { playerOpen.Set(open) },
				Title:        fileName,
				Style:        core.Style{Width: core.Pt(720), MaxWidth: core.Pct(94)},
				Children: []core.Node{
					core.Show{
						When: func() bool { return playerOpen.Get() && videoPath.Get() != "" },
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								Style: core.Style{Gap: 10},
								Children: []core.Node{
									core.Video{
										TestID:           "msg-video-player-" + messageID,
										SourceFunc:       videoPath.Get,
										Controls:         true,
										ResizeMode:       core.Contain,
										PictureInPicture: true,
										Paused:           false,
										Style: core.Style{
											Width:        core.Pct(100),
											Height:       core.Pt(420),
											CornerRadius: 10,
											Background:   core.RGB(0x000000),
										},
										OnError: func(err error) {
											if err != nil {
												playError.Set(err.Error())
											}
										},
									},
									core.Show{
										When: func() bool { return playError.Get() != "" },
										Then: func(cx *core.Scope) core.Node {
											return core.View{
												Style: core.Style{
													Direction:      core.Row,
													AlignItems:     core.AlignCenter,
													JustifyContent: core.JustifySpaceBetween,
													Padding:        core.Symmetric(8, 12),
													CornerRadius:   8,
													Gap:            8,
												},
												StyleFunc: func() core.Style {
													return core.Style{Background: app.Theme.Inset()}
												},
												Children: []core.Node{
													core.Text{
														ContentFunc: func() string { return "内置播放遇到问题：" + playError.Get() },
														Style:       core.Style{FontSize: 12, FlexShrink: 1},
														StyleFunc:   func() core.Style { return core.Style{Color: app.Theme.Danger()} },
													},
													ui.Button{
														Text:    "系统播放器打开",
														Variant: ui.ButtonSecondary,
														Size:    ui.SizeSmall,
														OnPress: openExternalVideo,
													},
												},
											}
										},
									},
								},
							}
						},
					},
				},
				Footer: func() []core.Node {
					btns := []core.Node{
						ui.Button{
							Text:    "保存视频",
							Icon:    lucide.Download,
							Variant: ui.ButtonSecondary,
							Size:    ui.SizeSmall,
							OnPress: saveCachedVideo,
						},
						ui.Button{
							Text:    "外部打开",
							Icon:    lucide.Play,
							Variant: ui.ButtonSecondary,
							Size:    ui.SizeSmall,
							OnPress: openExternalVideo,
						},
					}
					if desktop.IsAvailable(cx) {
						btns = append(btns, ui.Button{
							Text:    "打开缓存位置",
							Icon:    lucide.FolderOpen,
							Variant: ui.ButtonGhost,
							Size:    ui.SizeSmall,
							OnPress: func() {
								if p := videoPath.Get(); p != "" {
									desktop.RevealFile(cx, p, nil)
								}
							},
						})
					}
					btns = append(btns, ui.Button{
						Text:    "关闭",
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						OnPress: func() { playerOpen.Set(false) },
					})
					return btns
				}(),
			},
		},
	}
}

func messageFileCard(
	cx *core.Scope,
	app *state.AppState,
	messageID, fileKey, fileName string,
	isFolder bool,
	onAccent func() bool,
	textCol func() core.Color,
) core.Node {
	colors := ui.ColorsOf(cx)
	downloading := core.NewSignal(cx, false)

	iconCol := func() core.Color {
		if onAccent() {
			return textCol()
		}
		return colors.Accent()
	}
	subCol := func() core.Color {
		if onAccent() {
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
			if onAccent() {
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

type bubbleClusterPosition = components.BubbleClusterPosition

const (
	bubbleSingle = components.BubbleSingle
	bubbleFirst  = components.BubbleFirst
	bubbleMiddle = components.BubbleMiddle
	bubbleLast   = components.BubbleLast
)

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

func isDesktopMenuPlatform(cx *core.Scope) bool {
	os := cx.Env().OS()
	return os == core.OSMacOS || os == core.OSWindows || os == core.OSLinux
}

func copyMessageRawJSON(cx *core.Scope, app *state.AppState, item func() models.MessageItem) {
	if raw := item().RawJSON(); raw != "" {
		cx.SetClipboard(raw)
		app.Notify("已复制", "已复制原始消息内容到剪贴板", ui.ToastSuccess)
	}
}

func buildNativeMessageMenuItems(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
	isSelf bool,
) []desktop.MenuItem {
	m := item()
	var items []desktop.MenuItem
	if !m.Deleted {
		items = append(items,
			desktop.MenuItem{
				Label: "回复",
				Icon:  core.MenuIcon{SVG: lucide.Reply(), Template: true},
				OnSelect: func() {
					v := item()
					app.ReplyingTo.Set(&v)
				},
			},
			desktop.MenuItem{
				Label: "复制文本",
				Icon:  core.MenuIcon{SVG: lucide.Copy(), Template: true},
				OnSelect: func() {
					if text := item().ParseContent(); text != "" {
						cx.SetClipboard(text)
					}
				},
			},
		)
	}
	if app.CopyRawMessageEnabled() {
		items = append(items, desktop.MenuItem{
			Label: "复制原始内容",
			Icon:  core.MenuIcon{SVG: lucide.Braces(), Template: true},
			OnSelect: func() {
				copyMessageRawJSON(cx, app, item)
			},
		})
	}
	if isSelf && !m.Deleted {
		items = append(items,
			desktop.MenuItem{
				Label: "撤回",
				Icon:  core.MenuIcon{SVG: lucide.Undo2(), Template: true},
				OnSelect: func() {
					app.RecallMessage(item().MessageID)
				},
			},
			desktop.MenuItem{
				Label: "删除",
				Icon:  core.MenuIcon{SVG: lucide.Trash(), Template: true},
				OnSelect: func() {
					app.DeleteLocalMessage(item().MessageID)
				},
			},
		)
	}
	return items
}

func systemMessageRow(
	cx *core.Scope,
	app *state.AppState,
	item func() models.MessageItem,
) core.Node {
	m := item()
	var pillContextMenu func(core.ContextMenuEvent)
	if isDesktopMenuPlatform(cx) {
		pillContextMenu = func(ev core.ContextMenuEvent) {
			if !app.CopyRawMessageEnabled() {
				return
			}
			items := []desktop.MenuItem{
				{
					Label: "复制原始内容",
					Icon:  core.MenuIcon{SVG: lucide.Braces(), Template: true},
					OnSelect: func() {
						copyMessageRawJSON(cx, app, item)
					},
				},
			}
			desktop.PopupMenu(cx, items, ev.PagePosition, nil)
		}
	}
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
		OnContextMenu: pillContextMenu,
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

	content := core.Dynamic(func(cx *core.Scope) core.Node {
		if isDesktopMenuPlatform(cx) {
			return pill
		}
		return core.Show{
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
								copyMessageRawJSON(cx, app, item)
							},
						},
					},
				}
			},
			Else: func(cx *core.Scope) core.Node {
				return pill
			},
		}
	})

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
	isGroupChat := func() bool {
		c := app.SelectedChat.Get()
		return c != nil && !c.IsP2P()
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
						copyMessageRawJSON(cx, app, item)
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

	wrapContent := func(cx *core.Scope, contentNode core.Node) core.Node {
		var contentContextMenu func(core.ContextMenuEvent)
		if isDesktopMenuPlatform(cx) {
			contentContextMenu = func(ev core.ContextMenuEvent) {
				items := buildNativeMessageMenuItems(cx, app, item, isSelf)
				if len(items) == 0 {
					return
				}
				desktop.PopupMenu(cx, items, ev.PagePosition, nil)
			}
		}
		contentWithReply := core.View{
			TestID: "msg-hover-area-" + m.MessageID,
			Style:  core.Style{Position: core.Relative, MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
			StyleFunc: func() core.Style {
				if !app.BubbleMode() {
					return core.Style{FlexGrow: 1, FlexShrink: 1}
				}
				return core.Style{}
			},
			OnMouseEnter: func(core.MouseEvent) {
				hovered.Set(true)
			},
			OnMouseLeave: func(core.MouseEvent) {
				hovered.Set(false)
			},
			OnContextMenu: contentContextMenu,
			Children: []core.Node{
				contentNode,
				core.Show{
					When: func() bool { return !isSelf && !item().Deleted && hovered.Get() },
					Then: func(cx *core.Scope) core.Node {
						return core.View{
							TestID:  "msg-hover-reply-" + m.MessageID,
							NoFocus: true,
							Style: core.Style{
								Position:     core.Absolute,
								Top:          core.Pt(-10),
								CornerRadius: 12,
								Padding:      core.Edges{Top: 3, Bottom: 3, Left: 8, Right: 8},
								BorderWidth:  1,
							},
							StyleFunc: func() core.Style {
								right := core.Pt(-8)
								if !app.BubbleMode() {
									right = core.Pt(0)
								}
								return core.Style{
									Right:       right,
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

		return core.Dynamic(func(cx *core.Scope) core.Node {
			if isDesktopMenuPlatform(cx) {
				return contentWithReply
			}
			return core.Show{
				When: func() bool { return !item().Deleted || app.CopyRawMessageEnabled() },
				Then: func(cx *core.Scope) core.Node {
					return ui.ContextMenu{
						TestID:   "msg-context-menu-" + m.MessageID,
						Style:    core.Style{MaxWidth: core.Pct(100), MinWidth: core.Pt(0)},
						Trigger:  contentWithReply,
						Children: menuItems,
					}
				},
				Else: func(cx *core.Scope) core.Node {
					return contentNode
				},
			}
		})
	}

	isCard := m.MsgType == "interactive" && m.ParseInteractiveContent() != nil
	stickerKey, _ := m.FileInfo()
	isSticker := !m.Deleted && m.MsgType == "sticker" && stickerKey != ""
	isMediaBubble := !m.Deleted && (m.MsgType == "image" || m.MsgType == "media") && m.ImageKey() != ""
	padV := core.Points(8)
	padH := core.Points(12)
	if isMediaBubble || isSticker {
		padV = 1
		padH = 1
	}

	return components.MessageRow(cx, components.MessageRowProps{
		Theme:            app.Theme,
		BubbleMode:       app.BubbleMode,
		NoBubble:         isCard || isSticker,
		OverlayTime:      isMediaBubble || isSticker,
		ShowAvatar:       isGroupChat,
		IsSelf:           isSelf,
		IsGroupChat:      isGroupChat,
		ClusterPos:       posMemo.Get,
		HasTopGroupSpace: func() bool { return index() > 0 && posMemo.Get().IsFirstInGroup() },
		SenderName:       senderName,
		TimeText:         m.FormattedTime(),
		RowTestID:        "msg-row-" + m.MessageID,
		ContentTestID:    "msg-bubble-" + m.MessageID,
		ShapeTestID:      "msg-bubble-shape-" + m.MessageID,
		SenderTestID:     "msg-sender-" + m.MessageID,
		AvatarSize:       32,
		BubbleMaxPct:     80,
		BubblePadV:       padV,
		BubblePadH:       padH,
		RowGap:           8,
		RenderAvatar: func(cx *core.Scope) core.Node {
			return ui.Avatar{
				TestID: "msg-avatar-" + m.MessageID,
				Name:   senderName,
				Size:   32,
				Style:  core.Style{Overflow: core.Hidden},
			}
		},
		RenderBody: func(cx *core.Scope, textCol func() core.Color, onAccent func() bool) core.Node {
			return messageBubbleContent(cx, app, item, onAccent, textCol)
		},
		WrapContent: wrapContent,
	})
}
