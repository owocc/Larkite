package views

import (
	"runtime"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSidebarBottomTabsAndFiltering(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.Chats.Set([]models.ChatItem{
			{ChatID: "oc_p2p_internal", Name: "Alice", ChatMode: "p2p", External: false},
			{ChatID: "oc_p2p_external", Name: "Bob Ext", ChatMode: "p2p", External: true},
			{ChatID: "oc_group_internal", Name: "Engineering", ChatMode: "group", External: false},
			{ChatID: "oc_group_external", Name: "Partner Group", ChatMode: "group", External: true},
		})
		return MainView(cx, appState)
	})
	app.Resize(900, 640)
	app.Settle()

	tabs := app.Find("sidebar-bottom-tabs")
	if tabs == nil {
		t.Fatal("expected sidebar-bottom-tabs to exist")
	}
	if tabs.Style.CornerRadius < 999 {
		t.Fatalf("expected sidebar-bottom-tabs to be pill-shaped, got CornerRadius=%v", tabs.Style.CornerRadius)
	}
	if tabs.Style.Effects == nil || len(tabs.Style.Effects.BackdropFilters) == 0 {
		t.Fatal("expected sidebar-bottom-tabs to have backdrop blur filter")
	}
	if runtime.GOOS == "darwin" && tabs.Style.Glass != core.GlassRegular {
		t.Fatalf("expected sidebar-bottom-tabs GlassRegular on darwin, got %v", tabs.Style.Glass)
	}
	tabsY := tabs.Frame.Origin.Y
	if tabs.Parent != nil {
		tabsY += tabs.Parent.Frame.Origin.Y
	}
	if tabsY < 500 {
		t.Fatalf("expected sidebar-bottom-tabs near bottom of 640px sidebar, got Y=%v", tabsY)
	}

	for _, id := range []string{"sidebar-tab-all", "sidebar-tab-contacts", "sidebar-tab-groups", "sidebar-tab-me"} {
		if app.Find(id) == nil {
			t.Fatalf("expected %s to exist", id)
		}
	}

	// Default "全部" shows all 4 chats.
	if got := len(appState.FilteredChats()); got != 4 {
		t.Fatalf("expected 4 chats in all mode, got %d", got)
	}

	// "联系人" shows P2P + external P2P (2 chats).
	app.Press("sidebar-tab-contacts")
	app.Settle()
	if appState.FilterMode.Get() != models.ChatFilterP2P {
		t.Fatalf("expected FilterMode ChatFilterP2P, got %v", appState.FilterMode.Get())
	}
	contacts := appState.FilteredChats()
	if len(contacts) != 2 {
		t.Fatalf("expected 2 contact chats (internal + external p2p), got %d", len(contacts))
	}
	for _, c := range contacts {
		if !c.IsP2P() {
			t.Fatalf("expected only P2P chats in contacts tab, got %+v", c)
		}
	}

	// "群聊" shows group + external group (2 chats).
	app.Press("sidebar-tab-groups")
	app.Settle()
	if appState.FilterMode.Get() != models.ChatFilterGroup {
		t.Fatalf("expected FilterMode ChatFilterGroup, got %v", appState.FilterMode.Get())
	}
	groups := appState.FilteredChats()
	if len(groups) != 2 {
		t.Fatalf("expected 2 group chats (internal + external group), got %d", len(groups))
	}
	for _, c := range groups {
		if c.IsP2P() {
			t.Fatalf("expected only group chats in groups tab, got %+v", c)
		}
	}

	// "我的" shows sidebar-me-view and hides search input.
	app.Press("sidebar-tab-me")
	app.Settle()
	if app.Find("sidebar-me-view") == nil {
		t.Fatal("expected sidebar-me-view to appear when 我的 tab is selected")
	}
	if len(app.QueryMounted("sidebar-search-input")) != 0 {
		t.Fatal("expected sidebar-search-input to be hidden when 我的 tab is selected")
	}

	// Switching back to "全部" restores search input and all chats.
	app.Press("sidebar-tab-all")
	app.Settle()
	if app.Find("sidebar-search-input") == nil {
		t.Fatal("expected sidebar-search-input to return when 全部 tab is selected")
	}
	if len(app.QueryMounted("sidebar-me-view")) != 0 {
		t.Fatal("expected sidebar-me-view to be hidden when 全部 tab is selected")
	}
	if got := len(appState.FilteredChats()); got != 4 {
		t.Fatalf("expected 4 chats in all mode, got %d", got)
	}
}
