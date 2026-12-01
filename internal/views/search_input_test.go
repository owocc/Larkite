package views

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestSearchInputPillAndClear(t *testing.T) {
	var query *core.Signal[string]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		query = core.NewSignal(cx, "")
		return core.View{
			Style: core.Style{Width: core.Pt(260), Padding: core.All(10)},
			Children: []core.Node{
				searchInput{
					Value:       query.Get,
					OnChange:    query.Set,
					Placeholder: "Search",
					TestID:      "search-field",
				},
			},
		}
	})

	field := app.Find("search-field")
	if field == nil || field.Parent == nil {
		t.Fatalf("expected search-field and its pill container to mount")
	}
	if field.Parent.Style.CornerRadius != 9999 {
		t.Fatalf("pill CornerRadius = %v, want 9999", field.Parent.Style.CornerRadius)
	}
	if field.Parent.Style.BorderWidth != 0 || field.Parent.Style.Borders != (core.Edges{}) {
		t.Fatalf("expected search-field pill to have no border, got BorderWidth=%v Borders=%+v", field.Parent.Style.BorderWidth, field.Parent.Style.Borders)
	}
	if field.Parent.Frame.Size.Height != 32 {
		t.Fatalf("pill height = %v, want 32", field.Parent.Frame.Size.Height)
	}
	if app.Exists("search-field-clear") {
		t.Fatalf("expected clear button to be hidden when query is empty")
	}

	app.Type("search-field", "hello")
	if got := query.Get(); got != "hello" {
		t.Fatalf("query = %q, want %q", got, "hello")
	}

	clearBtn := app.Find("search-field-clear")
	if clearBtn == nil {
		t.Fatalf("expected clear button to appear when query is non-empty")
	}

	app.Press("search-field-clear")
	if got := query.Get(); got != "" {
		t.Fatalf("query after clear = %q, want empty", got)
	}
	if app.Exists("search-field-clear") {
		t.Fatalf("expected clear button to hide after clearing")
	}
}

func TestEmojiPanelSearchClickableInSidebarShell(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		return ui.SidebarShell{
			RightOpen: open.Get,
			Right: []core.Node{
				telegramEmojiPanel(cx, nil),
			},
		}
	}, nsgotest.Size(1024, 700))

	field := app.Find("emoji-search-input")
	if field == nil {
		t.Fatalf("expected emoji-search-input to mount\n%s", app.Dump())
	}
	t.Logf("emoji-search-input frame: %+v, parent frame: %+v", field.Frame, field.Parent.Frame)
	app.Press("emoji-search-input")
	app.Type("emoji-search-input", "grin")
	if !app.Exists("emoji-search-input-clear") {
		t.Fatalf("expected emoji-search-input-clear after typing\n%s", app.Dump())
	}
}

func TestEmojiPanelSystemEmojiSearchAndPick(t *testing.T) {
	picked := ""
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(300), Height: core.Pt(500)},
			Children: []core.Node{
				telegramEmojiPanel(cx, func(g string) { picked = g }),
			},
		}
	}, nsgotest.Size(400, 600))

	app.Press("emoji-search-input")
	app.Type("emoji-search-input", "火")
	if !app.Exists("emoji-cell-search-r0-0") {
		t.Fatalf("expected emoji-cell-search-r0-0 after Chinese search\n%s", app.Dump())
	}
	app.Press("emoji-cell-search-r0-0")
	if picked != "🔥" {
		t.Fatalf("picked = %q, want %q", picked, "🔥")
	}

	app.Press("emoji-search-input-clear")
	picked = ""
	app.Press("emoji-search-input")
	app.Type("emoji-search-input", "grin")
	if !app.Exists("emoji-cell-search-r0-0") {
		t.Fatalf("expected emoji-cell-search-r0-0 after English search\n%s", app.Dump())
	}
	app.Press("emoji-cell-search-r0-0")
	if picked == "" {
		t.Fatalf("expected non-empty emoji pick after English search")
	}
}

func TestEmojiPanelNoSystemLabelAndScrollableCategories(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(220), Height: core.Pt(480)},
			Children: []core.Node{
				telegramEmojiPanel(cx, nil),
			},
		}
	}, nsgotest.Size(300, 600))

	if strings.Contains(app.Dump(), "系统表情") {
		t.Fatalf("expected 系统表情 text to be removed from emoji panel\n%s", app.Dump())
	}

	scrollNode := app.Find("emoji-category-scroll")
	if scrollNode == nil {
		t.Fatalf("expected emoji-category-scroll to mount\n%s", app.Dump())
	}
	if scrollNode.Frame.Size.Width <= 0 || scrollNode.Frame.Size.Width > 220 {
		t.Fatalf("expected emoji-category-scroll width to fit container <=220, got %v", scrollNode.Frame.Size.Width)
	}

	// Verify category bar can scroll horizontally and last category ("旗帜") is reachable.
	app.Scroll("emoji-category-scroll", 200)
	app.Settle()
	if flagBtn := app.Find("旗帜"); flagBtn == nil {
		t.Fatalf("expected 旗帜 category button in scrollable category bar\n%s", app.Dump())
	}
	app.Press("旗帜")
	app.Settle()
	if !app.Exists("emoji-cell-flags-r0-0") {
		t.Fatalf("expected flags emoji grid after pressing 旗帜 category\n%s", app.Dump())
	}
}

func TestEmojiPanelAdaptiveHeight(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(308), AlignItems: core.AlignStretch},
			Children: []core.Node{
				telegramEmojiPanelWithOptions(cx, emojiPanelOptions{
					AdaptiveHeight: true,
					MaxListHeight:  280,
				}, nil),
			},
		}
	}, nsgotest.Size(400, 700))

	panel := app.Find("telegram-emoji-panel")
	if panel == nil {
		t.Fatalf("expected telegram-emoji-panel to mount\n%s", app.Dump())
	}
	fullHeight := panel.Frame.Size.Height
	if fullHeight <= 280 {
		t.Fatalf("expected full adaptive emoji panel height > 280, got %v", fullHeight)
	}

	// Narrow search ("火" -> 1 header + 1 row) should shrink the panel height.
	app.Press("emoji-search-input")
	app.Type("emoji-search-input", "火")
	app.Settle()

	panel = app.Find("telegram-emoji-panel")
	if panel == nil {
		t.Fatalf("expected telegram-emoji-panel after search")
	}
	searchHeight := panel.Frame.Size.Height
	if searchHeight >= fullHeight {
		t.Fatalf("expected adaptive panel height to shrink for narrow search (%v >= %v)", searchHeight, fullHeight)
	}
	if searchHeight <= 0 {
		t.Fatalf("expected positive adaptive panel height, got %v", searchHeight)
	}
}
