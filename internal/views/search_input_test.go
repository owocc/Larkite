package views

import (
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
