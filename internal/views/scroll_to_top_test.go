package views

import (
	"fmt"
	"testing"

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
					Style:  core.Style{FlexGrow: 1, FlexShrink: 1},
					OnScroll: func(ev core.ScrollEvent) {
						if !ev.Stale {
							show.Set(ev.Offset.Y > scrollButtonThreshold)
						}
					},
					Children: items,
				},
				floatingScrollButton(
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

	// Hovering should keep an opaque background instead of turning transparent
	app.Hover("btn-test-scroll-top")
	app.Settle()
	hoveredBtn := app.Find("btn-test-scroll-top")
	if hoveredBtn == nil || len(hoveredBtn.Children) == 0 {
		t.Fatalf("expected hovered scroll-to-top button face to remain mounted")
	}
	if bg := hoveredBtn.Children[0].Style.Background; bg&0xff != 0xff {
		t.Fatalf("expected opaque hover background, got color %#08x (alpha %d)", uint32(bg), bg&0xff)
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
					Style:  core.Style{FlexGrow: 1, FlexShrink: 1},
					OnScroll: func(ev core.ScrollEvent) {
						if !ev.Stale {
							distFromBottom := ev.ContentSize.Height - ev.Size.Height - ev.Offset.Y
							show.Set(distFromBottom > scrollButtonThreshold)
						}
					},
					Children: items,
				},
				floatingScrollButton(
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
