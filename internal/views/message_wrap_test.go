package views

import (
	"strings"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSoftWrapText(t *testing.T) {
	t.Run("preserves normal words, short tokens, and CJK text", func(t *testing.T) {
		cases := []string{
			"",
			"hello world",
			"告警级别:P0\n发生时间:2026-11-30 14:55:02",
			"这是一段正常的中文消息，包含标点符号和短英文单词 configuration。",
			"payment.go:1701 APPLY_SUCCESS",
		}
		for _, tc := range cases {
			if got := softWrapText(tc); got != tc {
				t.Fatalf("softWrapText(%q) = %q, want unchanged", tc, got)
			}
		}
	})

	t.Run("inserts zero-width spaces into long unspaced JSON and tokens", func(t *testing.T) {
		jsonLine := `[{"frictionType3DS":"","openId":"","ip":"103.151.173.218","cardType":"","eci":"","paymentTypeCode":"","ua":"Mozilla/5.0"}]`
		got := softWrapText(jsonLine)
		if !strings.Contains(got, "\u200b") {
			t.Fatalf("expected zero-width spaces in long JSON line, got %q", got)
		}
		if strings.ReplaceAll(got, "\u200b", "") != jsonLine {
			t.Fatalf("stripping zero-width spaces did not round-trip original text")
		}
		for _, seg := range strings.Split(got, "\u200b") {
			if len([]rune(seg)) > softWrapMaxChunkRunes {
				t.Fatalf("segment %q exceeds max chunk runes %d", seg, softWrapMaxChunkRunes)
			}
		}
	})

	t.Run("does not split ZWJ emoji sequences", func(t *testing.T) {
		zwj := strings.Repeat("👨\u200d👩\u200d👧\u200d👦", 5)
		got := softWrapText(zwj)
		if strings.Contains(got, "👨\u200b") || strings.Contains(got, "\u200d\u200b") {
			t.Fatalf("softWrapText broke inside ZWJ sequence: %q", got)
		}
		if strings.ReplaceAll(got, "\u200b", "") != zwj {
			t.Fatalf("stripping zero-width spaces did not round-trip ZWJ text")
		}
	})
}

func TestSoftWrapDocument(t *testing.T) {
	longToken := strings.Repeat("a", 40)
	longURL := "https://example.com/" + strings.Repeat("segment/", 6)
	doc := textview.Document{
		Blocks: []textview.Block{
			textview.Paragraph{Content: []textview.Inline{
				textview.Link{URL: longURL, Content: []textview.Inline{textview.Text{Text: longURL}}},
			}},
			textview.CodeBlock{Language: "json", Code: `{"key":"` + longToken + `"}`},
		},
	}

	wrapped := softWrapDocument(doc)
	p := wrapped.Blocks[0].(textview.Paragraph)
	link := p.Content[0].(textview.Link)
	if link.URL != longURL {
		t.Fatalf("expected Link.URL to remain unchanged, got %q", link.URL)
	}
	linkText := link.Content[0].(textview.Text).Text
	if !strings.Contains(linkText, "\u200b") {
		t.Fatalf("expected link display text to include soft-wrap breaks, got %q", linkText)
	}

	cb := wrapped.Blocks[1].(textview.CodeBlock)
	if strings.Contains(cb.Code, "\u200b") {
		t.Fatalf("expected CodeBlock to remain unchanged, got %q", cb.Code)
	}
}

func TestMessageBubbleLongUnspacedTextWraps(t *testing.T) {
	base := time.Date(2026, 12, 1, 13, 45, 0, 0, time.Local)
	longPayload := `[{"frictionType3DS":"","openId":"","ip":"103.151.173.218","cardType":"","eci":"","paymentTypeCode":"","ua":"Mozilla/5.0","userID":"885689","payAmount":"76"}]`

	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.Messages.Set([]models.MessageItem{
			testMessage("short", "u1", "短消息", base),
			testMessage("long", "u1", longPayload, base.Add(time.Minute)),
		})
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(700), Gap: 6},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	shortBounds := app.Find("msg-bubble-short").Bounds()
	longBounds := app.Find("msg-bubble-long").Bounds()

	if longBounds.Size.Width > 420*0.8+1 {
		t.Fatalf("expected wrapped bubble width (%v) <= 80%% of container (336)", longBounds.Size.Width)
	}
	if longBounds.Size.Height <= shortBounds.Size.Height {
		t.Fatalf("expected wrapped long message height (%v) > short message height (%v)", longBounds.Size.Height, shortBounds.Size.Height)
	}
}
