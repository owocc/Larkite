package views

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/base/textview"
)

const (
	softWrapMinTokenRunes = 16
	softWrapPunctRunes    = 6
	softWrapMaxChunkRunes = 16
)

// softWrapText inserts zero-width spaces into long unspaced non-CJK tokens
// (such as JSON payloads, URLs, or hashes) so Pango word-wrapping can always
// break them inside narrow message bubbles without clipping.
// Normal words, short tokens, and CJK text are returned unchanged.
func softWrapText(s string) string {
	if s == "" {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))

	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if isSoftWrapBoundary(r) {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}

		start := i
		runes := 0
		for i < len(s) {
			r, size = utf8.DecodeRuneInString(s[i:])
			if isSoftWrapBoundary(r) {
				break
			}
			i += size
			runes++
		}

		token := s[start:i]
		if runes <= softWrapMinTokenRunes {
			b.WriteString(token)
			continue
		}
		writeSoftWrappedToken(&b, token)
	}

	return b.String()
}

func writeSoftWrappedToken(b *strings.Builder, token string) {
	chunkLen := 0
	for i := 0; i < len(token); {
		r, size := utf8.DecodeRuneInString(token[i:])
		b.WriteString(token[i : i+size])
		i += size
		chunkLen++

		if i >= len(token) {
			break
		}
		next, _ := utf8.DecodeRuneInString(token[i:])
		if isNonBreakingJoiner(r) || isNonBreakingFollower(next) {
			continue
		}

		if (isBreakablePunct(r) && chunkLen >= softWrapPunctRunes) || chunkLen >= softWrapMaxChunkRunes {
			b.WriteRune('\u200b')
			chunkLen = 0
		}
	}
}

func isSoftWrapBoundary(r rune) bool {
	return unicode.IsSpace(r) ||
		r == '\u200b' ||
		unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r)
}

func isNonBreakingJoiner(r rune) bool {
	return r == '\u200d'
}

func isNonBreakingFollower(r rune) bool {
	return r == '\u200d' ||
		unicode.Is(unicode.Mn, r) ||
		unicode.Is(unicode.Mc, r) ||
		unicode.Is(unicode.Me, r) ||
		unicode.Is(unicode.Variation_Selector, r)
}

func isBreakablePunct(r rune) bool {
	switch r {
	case ',', ':', ';', '/', '\\', '?', '&', '=', '+', '-', '_', '.', '|', '~',
		'{', '}', '[', ']', '(', ')', '<', '>', '"', '\'':
		return true
	default:
		return false
	}
}

func softWrapDocument(doc textview.Document) textview.Document {
	doc.Blocks = softWrapBlocks(doc.Blocks)
	if len(doc.Footnotes) > 0 {
		footnotes := make([]textview.Footnote, len(doc.Footnotes))
		for i, fn := range doc.Footnotes {
			fn.Children = softWrapBlocks(fn.Children)
			footnotes[i] = fn
		}
		doc.Footnotes = footnotes
	}
	return doc
}

func softWrapBlocks(blocks []textview.Block) []textview.Block {
	if len(blocks) == 0 {
		return blocks
	}
	out := make([]textview.Block, len(blocks))
	for i, blk := range blocks {
		switch b := blk.(type) {
		case textview.Paragraph:
			b.Content = softWrapInlines(b.Content)
			out[i] = b
		case textview.Heading:
			b.Content = softWrapInlines(b.Content)
			out[i] = b
		case textview.Blockquote:
			b.Children = softWrapBlocks(b.Children)
			out[i] = b
		case textview.List:
			items := make([]textview.ListItem, len(b.Items))
			for j, it := range b.Items {
				it.Children = softWrapBlocks(it.Children)
				items[j] = it
			}
			b.Items = items
			out[i] = b
		case textview.Details:
			b.Summary = softWrapInlines(b.Summary)
			b.Children = softWrapBlocks(b.Children)
			out[i] = b
		case textview.Table:
			b.Head = softWrapTableCells(b.Head)
			if len(b.Rows) > 0 {
				rows := make([][]textview.TableCell, len(b.Rows))
				for r, row := range b.Rows {
					rows[r] = softWrapTableCells(row)
				}
				b.Rows = rows
			}
			out[i] = b
		default:
			out[i] = blk
		}
	}
	return out
}

func softWrapTableCells(cells []textview.TableCell) []textview.TableCell {
	if len(cells) == 0 {
		return cells
	}
	out := make([]textview.TableCell, len(cells))
	for i, c := range cells {
		c.Content = softWrapInlines(c.Content)
		out[i] = c
	}
	return out
}

func softWrapInlines(inlines []textview.Inline) []textview.Inline {
	if len(inlines) == 0 {
		return inlines
	}
	out := make([]textview.Inline, len(inlines))
	for i, inl := range inlines {
		switch v := inl.(type) {
		case textview.Text:
			v.Text = softWrapText(v.Text)
			out[i] = v
		case textview.Strong:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Emphasis:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Strikethrough:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Underline:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Mark:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Superscript:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Subscript:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Small:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Link:
			v.Content = softWrapInlines(v.Content)
			out[i] = v
		case textview.Code:
			v.Code = softWrapText(v.Code)
			out[i] = v
		default:
			out[i] = inl
		}
	}
	return out
}
