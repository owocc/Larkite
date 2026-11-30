package views

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSidebarDragResizeAndIconOnlyCollapse(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		appState.Chats.Set([]models.ChatItem{
			{ChatID: "oc_1", Name: "Alice", ChatMode: "p2p"},
			{ChatID: "oc_2", Name: "Engineering", ChatMode: "group"},
		})
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID: "oc_1", Name: "Alice", ChatMode: "p2p",
		})
		return MainView(cx, appState)
	})
	app.Resize(900, 640)
	app.Settle()

	sidebar := app.Find("inset-sidebar-card")
	if sidebar == nil {
		t.Fatal("expected inset-sidebar-card to exist")
	}
	if sidebar.Frame.Size.Width != models.DefaultSidebarWidth {
		t.Fatalf("expected default sidebar width %v, got %v", models.DefaultSidebarWidth, sidebar.Frame.Size.Width)
	}
	chromeLayer := app.Find("chat-chrome-layer")
	if chromeLayer == nil || chromeLayer.Frame.Origin.X != models.DefaultSidebarWidth+8 {
		t.Fatalf("expected chat-chrome-layer Origin.X=%v, got %+v", models.DefaultSidebarWidth+8, chromeLayer)
	}
	if row := app.Find("chat-row-oc_1"); row == nil || row.Style.CornerRadius != 14 {
		t.Fatalf("expected chat-row-oc_1 to have Telegram-style CornerRadius 14, got %+v", row)
	}

	// Dragging right widens the sidebar and shifts chat-chrome-layer.
	app.Pan("sidebar-resize-handle", core.Point{X: 70})
	app.Settle()
	if got := appState.SidebarWidth.Get(); got != 360 {
		t.Fatalf("expected SidebarWidth 360 after dragging +70, got %v", got)
	}
	if appState.SidebarCollapsed.Get() {
		t.Fatal("expected sidebar not to be collapsed after widening")
	}
	if got := app.Find("inset-sidebar-card").Frame.Size.Width; got != 360 {
		t.Fatalf("expected inset-sidebar-card width 360, got %v", got)
	}
	if got := app.Find("chat-chrome-layer").Frame.Origin.X; got != 368 {
		t.Fatalf("expected chat-chrome-layer Origin.X 368, got %v", got)
	}

	// Dragging left to ~200 (above threshold 150, below MinSidebarWidth 220) clamps to MinSidebarWidth.
	app.Pan("sidebar-resize-handle", core.Point{X: -160})
	app.Settle()
	if got := appState.SidebarWidth.Get(); got != models.MinSidebarWidth {
		t.Fatalf("expected SidebarWidth clamped to %v, got %v", models.MinSidebarWidth, got)
	}
	if appState.SidebarCollapsed.Get() {
		t.Fatal("expected sidebar not to collapse above threshold")
	}
	if got := app.Find("inset-sidebar-card").Frame.Size.Width; got != models.MinSidebarWidth {
		t.Fatalf("expected inset-sidebar-card width %v, got %v", models.MinSidebarWidth, got)
	}

	// Dragging left past threshold (220 - 100 = 120 <= 150) collapses to icon-only mode (84pt).
	app.Pan("sidebar-resize-handle", core.Point{X: -100})
	app.Settle()
	if !appState.SidebarCollapsed.Get() {
		t.Fatal("expected sidebar to collapse to icon-only mode below threshold")
	}
	if got := app.Find("inset-sidebar-card").Frame.Size.Width; got != models.CollapsedSidebarWidth {
		t.Fatalf("expected collapsed sidebar width %v, got %v", models.CollapsedSidebarWidth, got)
	}
	if got := app.Find("chat-chrome-layer").Frame.Origin.X; got != models.CollapsedSidebarWidth+8 {
		t.Fatalf("expected chat-chrome-layer Origin.X=%v when collapsed, got %v", models.CollapsedSidebarWidth+8, got)
	}
	if row := app.Find("chat-row-oc_1"); row == nil || row.Style.CornerRadius != 14 || row.Frame.Size.Width != 54 {
		t.Fatalf("expected collapsed chat-row-oc_1 to be 54pt wide with CornerRadius 14, got %+v", row)
	}

	// Expanded-only chrome (title, plus button, search input, bottom tabs) are hidden in icon-only mode.
	for _, hiddenID := range []string{"sidebar-header-title", "btn-sidebar-plus", "sidebar-search-input", "sidebar-bottom-tabs"} {
		if len(app.QueryMounted(hiddenID)) != 0 {
			t.Fatalf("expected %s to be hidden in icon-only mode", hiddenID)
		}
	}

	// Persisted config reflects collapsed state.
	if !appState.GeneralConfig.Get().SidebarCollapsed {
		t.Fatal("expected GeneralConfig.SidebarCollapsed to be persisted as true")
	}

	// Dragging right from collapsed mode past threshold (84 + 160 = 244 >= 150) expands back.
	app.Pan("sidebar-resize-handle", core.Point{X: 160})
	app.Settle()
	if appState.SidebarCollapsed.Get() {
		t.Fatal("expected sidebar to expand when dragged past threshold")
	}
	if got := app.Find("inset-sidebar-card").Frame.Size.Width; got != 244 {
		t.Fatalf("expected expanded sidebar width 244, got %v", got)
	}
	for _, visibleID := range []string{"sidebar-header-title", "btn-sidebar-plus", "sidebar-search-input", "sidebar-bottom-tabs"} {
		if app.Find(visibleID) == nil {
			t.Fatalf("expected %s to be visible again after expanding", visibleID)
		}
	}

	// Plain (non-inset) mode also respects sidebar width and icon-only collapse.
	appState.SetInsetLayout(false)
	app.Settle()
	app.Pan("sidebar-resize-handle", core.Point{X: -120})
	app.Settle()
	if !appState.SidebarCollapsed.Get() {
		t.Fatal("expected plain mode sidebar to collapse below threshold")
	}
	if got := app.Find("plain-sidebar-card").Frame.Size.Width; got != models.CollapsedSidebarWidth {
		t.Fatalf("expected plain-sidebar-card width %v when collapsed, got %v", models.CollapsedSidebarWidth, got)
	}
	if got := app.Find("chat-chrome-layer").Frame.Origin.X; got != models.CollapsedSidebarWidth {
		t.Fatalf("expected plain mode chat-chrome-layer Origin.X=%v when collapsed, got %v", models.CollapsedSidebarWidth, got)
	}
}
