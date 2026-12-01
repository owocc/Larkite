package views

import (
	"fmt"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestScrollToTopButtonVisibilityAndPress(t *testing.T) {
	var scrollRef core.Ref

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show := core.NewSignal(cx, false)
		items := make([]core.Node, 40)
		for i := range items {
			items[i] = core.Text{
				Content: fmt.Sprintf("Item %d", i),
				Style:   core.Style{Height: core.Pt(32)},
			}
		}

		return core.View{
			Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)},
			Children: []core.Node{
				ui.ScrollView{
					Ref:    &scrollRef,
					TestID: "test-scroll",
					Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
					OnScroll: func(ev core.ScrollEvent) {
						if !ev.Stale {
							show.Set(ev.Offset.Y > scrollButtonThreshold)
						}
					},
					Children: items,
				},
				floatingScrollButton(
					nil,
					show.Get,
					func() bool { return true },
					lucide.ChevronUp,
					"滚动到顶部",
					"btn-test-scroll-top",
					func() { scrollRef.ScrollTo(core.Point{X: 0, Y: 0}, true) },
				),
			},
		}
	})

	if app.Exists("btn-test-scroll-top") {
		t.Fatalf("expected scroll-to-top button to be hidden initially")
	}

	// Small scroll should keep the button hidden
	app.Scroll("test-scroll", 100)
	app.Settle()
	if app.Exists("btn-test-scroll-top") {
		t.Fatalf("expected scroll-to-top button to remain hidden for small scroll")
	}

	// Scrolling past threshold should reveal the button
	app.Scroll("test-scroll", 300)
	app.Settle()
	btn := app.Find("btn-test-scroll-top")
	if btn == nil {
		t.Fatalf("expected scroll-to-top button to appear after scrolling past threshold")
	}

	// Hovering should keep an opaque pill background behind the button
	app.Hover("btn-test-scroll-top")
	app.Settle()
	hoveredPill := app.Find("btn-test-scroll-top-pill")
	if hoveredPill == nil {
		t.Fatalf("expected hovered scroll-to-top pill to remain mounted")
	}
	if bg := hoveredPill.Style.Background; bg&0xff != 0xff {
		t.Fatalf("expected opaque hover pill background, got color %#08x (alpha %d)", uint32(bg), bg&0xff)
	}

	// Pressing the button scrolls back to top and hides the button
	app.Press("btn-test-scroll-top")
	app.Settle()
	if app.Exists("btn-test-scroll-top") {
		t.Fatalf("expected scroll-to-top button to hide after scrolling back to top")
	}
}

func TestScrollToBottomButtonVisibilityAndPress(t *testing.T) {
	var scrollRef core.Ref

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		show := core.NewSignal(cx, false)
		items := make([]core.Node, 40)
		for i := range items {
			items[i] = core.Text{
				Content: fmt.Sprintf("Msg %d", i),
				Style:   core.Style{Height: core.Pt(32)},
			}
		}

		return core.View{
			Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)},
			Children: []core.Node{
				ui.ScrollView{
					Ref:    &scrollRef,
					TestID: "test-msg-scroll",
					Style:  core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
					OnScroll: func(ev core.ScrollEvent) {
						if !ev.Stale {
							distFromBottom := ev.ContentSize.Height - ev.Size.Height - ev.Offset.Y
							show.Set(distFromBottom > scrollButtonThreshold)
						}
					},
					Children: items,
				},
				floatingScrollButton(
					nil,
					show.Get,
					func() bool { return false },
					lucide.ChevronDown,
					"滚动到底部",
					"btn-test-scroll-bottom",
					func() { scrollRef.ScrollToEnd(false) },
				),
			},
		}
	})

	// Scroll to bottom first
	app.Scroll("test-msg-scroll", 1500)
	app.Settle()
	if app.Exists("btn-test-scroll-bottom") {
		t.Fatalf("expected scroll-to-bottom button to be hidden at bottom")
	}

	// Scroll up past threshold from bottom -> button appears
	app.Scroll("test-msg-scroll", -300)
	app.Settle()
	if btn := app.Find("btn-test-scroll-bottom"); btn == nil {
		t.Fatalf("expected scroll-to-bottom button to appear after scrolling up")
	}

	// Pressing the button scrolls back to bottom and hides the button
	app.Press("btn-test-scroll-bottom")
	app.Settle()
	if app.Exists("btn-test-scroll-bottom") {
		t.Fatalf("expected scroll-to-bottom button to hide after scrolling back to bottom")
	}
}

func TestChatMessagePaneAutoScrollsToBottomOnLoadAndSwitch(t *testing.T) {
	base := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	makeMsgs := func(prefix string, count int) []models.MessageItem {
		out := make([]models.MessageItem, count)
		for i := range count {
			out[i] = testMessage(fmt.Sprintf("%s-%d", prefix, i), "u1", fmt.Sprintf("Message %s %d", prefix, i), base.Add(time.Duration(i)*time.Minute))
		}
		return out
	}

	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SelectedChat.Set(&models.ChatItem{ChatID: "c1", Name: "Chat 1"})
		appState.IsLoadingMessages.Set(true)
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(400)},
			Children: []core.Node{
				chatDetailContent(cx, appState, func() string { return "self" }, func() bool { return false }),
			},
		}
	})

	// Finish initial loading: core.Show switches from spinner to chat-message-scroll
	appState.Messages.Set(makeMsgs("c1", 25))
	appState.IsLoadingMessages.Set(false)
	app.Settle()

	scroll := app.Find("chat-message-scroll")
	content := app.Find("chat-message-content")
	if scroll == nil || content == nil {
		t.Fatalf("expected chat-message-scroll and chat-message-content to be mounted")
	}
	maxY := content.Bounds().Size.Height - scroll.Bounds().Size.Height
	if maxY <= 0 {
		t.Fatalf("expected scrollable content height > viewport height, got maxY=%v", maxY)
	}
	if scroll.Offset.Y < maxY-2 {
		t.Fatalf("expected initial load to scroll to bottom (scroll.Offset.Y=%v, want >= %v)", scroll.Offset.Y, maxY-2)
	}

	// Scroll up, then switch to another chat with more messages -> should scroll to new bottom
	app.Scroll("chat-message-scroll", -200)
	app.Settle()

	appState.SelectedChat.Set(&models.ChatItem{ChatID: "c2", Name: "Chat 2"})
	appState.Messages.Set(makeMsgs("c2", 35))
	app.Settle()

	scroll = app.Find("chat-message-scroll")
	content = app.Find("chat-message-content")
	maxY2 := content.Bounds().Size.Height - scroll.Bounds().Size.Height
	if scroll.Offset.Y < maxY2-2 {
		t.Fatalf("expected chat switch to scroll to bottom (scroll.Offset.Y=%v, want >= %v)", scroll.Offset.Y, maxY2-2)
	}
}
