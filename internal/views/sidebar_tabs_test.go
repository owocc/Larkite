package views

import (
	"fmt"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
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
	switch appState.SurfaceMaterial() {
	case models.MaterialGlass:
		if tabs.Style.Effects == nil || len(tabs.Style.Effects.BackdropFilters) == 0 {
			t.Fatal("expected sidebar-bottom-tabs to have backdrop blur filter when Liquid Glass is enabled")
		}
		if tabs.Style.Glass != core.GlassRegular {
			t.Fatalf("expected sidebar-bottom-tabs GlassRegular when Liquid Glass is enabled, got %v", tabs.Style.Glass)
		}
	case models.MaterialBlur:
		if tabs.Style.Effects == nil || len(tabs.Style.Effects.BackdropFilters) == 0 {
			t.Fatal("expected sidebar-bottom-tabs to have backdrop blur filter in blur mode")
		}
		if tabs.Style.Glass != core.GlassNone {
			t.Fatalf("expected sidebar-bottom-tabs GlassNone in blur mode, got %v", tabs.Style.Glass)
		}
	default:
		if tabs.Style.Glass != core.GlassNone {
			t.Fatalf("expected sidebar-bottom-tabs GlassNone when Liquid Glass is disabled, got %v", tabs.Style.Glass)
		}
		if tabs.Style.Background&0xff != 0xff {
			t.Fatalf("expected sidebar-bottom-tabs solid opaque background when Liquid Glass is disabled, got %#08x", uint32(tabs.Style.Background))
		}
	}
	tabsY := tabs.Frame.Origin.Y
	if tabs.Parent != nil {
		tabsY += tabs.Parent.Frame.Origin.Y
	}
	if tabsY < 500 {
		t.Fatalf("expected sidebar-bottom-tabs near bottom of 640px sidebar, got Y=%v", tabsY)
	}

	fade := app.Find("sidebar-bottom-edge-fade")
	if fade == nil || fade.Style.Effects == nil || len(fade.Style.Effects.Gradients) == 0 || len(fade.Style.Effects.Gradients[0].Stops) < 4 {
		t.Fatalf("expected sidebar-bottom-edge-fade with multi-stop progressive gradient, got %+v", fade)
	}
	if len(fade.Style.Effects.BackdropFilters) > 0 {
		t.Fatal("expected sidebar-bottom-edge-fade to use pure color gradient without NSVisualEffectView backdrop blur")
	}

	for _, id := range []string{"sidebar-tab-all", "sidebar-tab-contacts", "sidebar-tab-groups", "sidebar-tab-me", "sidebar-header-title", "btn-sidebar-plus"} {
		if app.Find(id) == nil {
			t.Fatalf("expected %s to exist", id)
		}
	}
	if got := app.Find("sidebar-header-title").Text; got != "全部" {
		t.Fatalf("expected initial sidebar-header-title 全部, got %q", got)
	}

	// Default "全部" shows all 4 chats.
	if got := len(appState.FilteredChats()); got != 4 {
		t.Fatalf("expected 4 chats in all mode, got %d", got)
	}

	// "联系人" shows P2P + external P2P (2 chats).
	app.Press("sidebar-tab-contacts")
	app.Settle()
	if got := app.Find("sidebar-header-title").Text; got != "联系人" {
		t.Fatalf("expected sidebar-header-title 联系人, got %q", got)
	}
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

	// "我的" shows sidebar-me-view with all settings menus, hides search input, and shows settings in the right panel.
	app.Press("sidebar-tab-me")
	app.Settle()
	if app.Find("sidebar-me-view") == nil {
		t.Fatal("expected sidebar-me-view to appear when 我的 tab is selected")
	}
	if app.Find("settings-right-panel") == nil {
		t.Fatal("expected settings-right-panel to appear on the right when 我的 tab is selected")
	}
	for _, navID := range []string{
		"nav-settings-account",
		"nav-settings-general",
		"nav-settings-appearance",
		"nav-settings-developer",
	} {
		if app.Find(navID) == nil {
			t.Fatalf("expected %s in sidebar-me-view", navID)
		}
	}
	if len(app.QueryMounted("sidebar-search-input")) != 0 {
		t.Fatal("expected sidebar-search-input to be hidden when 我的 tab is selected")
	}
	if len(app.QueryMounted("settings-dialog")) != 0 {
		t.Fatal("expected no settings-dialog popup modal")
	}

	// Default Account category shows Account Management and App Credentials entries.
	if app.Find("settings-account-hub-page") == nil {
		t.Fatal("expected settings-account-hub-page by default when 我的 tab is selected")
	}
	if app.Find("nav-settings-account-manage") == nil {
		t.Fatal("expected nav-settings-account-manage inside settings-account-hub-page")
	}
	if app.Find("nav-settings-credentials") == nil {
		t.Fatal("expected nav-settings-credentials inside settings-account-hub-page")
	}
	app.Press("nav-settings-account-manage")
	app.Settle()
	if got := app.Find("settings-dialog-title").Text; got != "账号管理" {
		t.Fatalf("expected right panel title 账号管理, got %q", got)
	}
	app.Press("btn-settings-back")
	app.Settle()
	if app.Find("settings-account-hub-page") == nil {
		t.Fatal("expected btn-settings-back to pop back to settings-account-hub-page")
	}

	// Clicking the profile header card directly opens Account Management ("账号管理").
	if app.Find("btn-settings-profile-card") == nil {
		t.Fatal("expected btn-settings-profile-card in sidebar-me-view")
	}
	app.Press("btn-settings-profile-card")
	app.Settle()
	if got := app.Find("settings-dialog-title").Text; got != "账号管理" {
		t.Fatalf("expected right panel title 账号管理 after clicking profile card, got %q", got)
	}

	// Selecting General Settings shows power saving and network entries, and pushing them shows back button + title in right header.
	app.Press("nav-settings-general")
	app.Settle()
	if app.Find("settings-general-page") == nil {
		t.Fatal("expected settings-general-page in right panel after selecting nav-settings-general")
	}
	if app.Find("nav-settings-network") == nil {
		t.Fatal("expected nav-settings-network inside settings-general-page")
	}
	app.Press("nav-settings-power-saving")
	app.Settle()
	if app.Find("switch-power-chat-animations") == nil {
		t.Fatal("expected power saving controls in right panel after selecting nav-settings-power-saving")
	}
	if app.Find("btn-settings-back") == nil {
		t.Fatal("expected btn-settings-back in right panel header on nested power saving page")
	}
	if got := app.Find("settings-dialog-title").Text; got != "电池与动画" {
		t.Fatalf("expected right panel title 电池与动画, got %q", got)
	}
	app.Press("btn-settings-back")
	app.Settle()
	if app.Find("settings-general-page") == nil {
		t.Fatal("expected btn-settings-back to pop back to settings-general-page")
	}

	app.Press("nav-settings-network")
	app.Settle()
	if app.Find("btn-settings-back") == nil {
		t.Fatal("expected btn-settings-back in right panel header on nested network page")
	}
	if got := app.Find("settings-dialog-title").Text; got != "网络与代理" {
		t.Fatalf("expected right panel title 网络与代理, got %q", got)
	}
	app.Press("btn-settings-back")
	app.Settle()
	if app.Find("settings-general-page") == nil {
		t.Fatal("expected btn-settings-back to pop back to settings-general-page")
	}

	// Switching back to "全部" restores search input, chat pane, and hides settings-right-panel.
	app.Press("sidebar-tab-all")
	app.Settle()
	if app.Find("sidebar-search-input") == nil {
		t.Fatal("expected sidebar-search-input to return when 全部 tab is selected")
	}
	if len(app.QueryMounted("sidebar-me-view")) != 0 {
		t.Fatal("expected sidebar-me-view to be hidden when 全部 tab is selected")
	}
	if len(app.QueryMounted("settings-right-panel")) != 0 {
		t.Fatal("expected settings-right-panel to be hidden when 全部 tab is selected")
	}
	if got := len(appState.FilteredChats()); got != 4 {
		t.Fatalf("expected 4 chats in all mode, got %d", got)
	}

	// Switching theme updates unselected sidebar tab icon draw ops dynamically.
	appState.ApplyTheme(services.ThemeDark)
	app.Settle()
	contactsTab := app.Find("sidebar-tab-contacts")
	if contactsTab == nil || len(contactsTab.Children) == 0 || len(contactsTab.Children[0].Ops) == 0 {
		t.Fatalf("expected sidebar-tab-contacts to have drawn icon child")
	}
	darkOps := fmt.Sprintf("%+v", contactsTab.Children[0].Ops)

	appState.ApplyTheme(services.ThemeLight)
	app.Settle()
	contactsTab = app.Find("sidebar-tab-contacts")
	if contactsTab == nil || len(contactsTab.Children) == 0 || len(contactsTab.Children[0].Ops) == 0 {
		t.Fatalf("expected sidebar-tab-contacts to have drawn icon child")
	}
	lightOps := fmt.Sprintf("%+v", contactsTab.Children[0].Ops)
	if darkOps == lightOps {
		t.Fatalf("expected sidebar tab icon draw ops to update on theme switch, stayed %s", lightOps)
	}

	// Disabling Liquid Glass updates sidebar-bottom-tabs and its current item indicator reactively to solid surfaces.
	appState.SetLiquidGlass(false)
	app.Settle()
	solidTabs := app.Find("sidebar-bottom-tabs")
	if solidTabs == nil {
		t.Fatal("expected sidebar-bottom-tabs to remain mounted after toggling Liquid Glass off")
	}
	if solidTabs.Style.Glass != core.GlassNone {
		t.Fatalf("expected sidebar-bottom-tabs GlassNone when Liquid Glass is disabled, got %v", solidTabs.Style.Glass)
	}
	if solidTabs.Style.Effects != nil && len(solidTabs.Style.Effects.BackdropFilters) > 0 {
		t.Fatal("expected sidebar-bottom-tabs to have no backdrop blur filter when Liquid Glass is disabled")
	}
	if solidTabs.Style.Background&0xff != 0xff {
		t.Fatalf("expected sidebar-bottom-tabs solid opaque background, got %#08x", uint32(solidTabs.Style.Background))
	}
	if len(solidTabs.Children) == 0 || len(solidTabs.Children[0].Children) == 0 {
		t.Fatal("expected sidebar-bottom-tabs indicator child to exist")
	}
	solidIndicator := solidTabs.Children[0].Children[0]
	if solidIndicator.Style.Glass != core.GlassNone || solidIndicator.Style.GlassInteractive {
		t.Fatalf("expected current item indicator GlassNone and !GlassInteractive, got Glass=%v Interactive=%v",
			solidIndicator.Style.Glass, solidIndicator.Style.GlassInteractive)
	}
	if solidIndicator.Style.Effects != nil && (len(solidIndicator.Style.Effects.BackdropFilters) > 0 || len(solidIndicator.Style.Effects.Shadows) > 0) {
		t.Fatalf("expected current item indicator to have no blur or shadows when Liquid Glass is disabled, got %+v", solidIndicator.Style.Effects)
	}
	if solidIndicator.Style.Background&0xff != 0xff {
		t.Fatalf("expected current item indicator solid opaque background, got %#08x", uint32(solidIndicator.Style.Background))
	}

	// Dragging right on sidebar-bottom-tabs from "all" switches to "contacts".
	app.Pan("sidebar-bottom-tabs", core.Point{X: 12}, core.Point{X: 70})
	app.Settle()
	if appState.FilterMode.Get() != models.ChatFilterP2P {
		t.Fatalf("expected dragging right from 全部 to select 联系人 (ChatFilterP2P), got %v", appState.FilterMode.Get())
	}
}

func TestAndroidSidebarTabsShowCurrentLabel(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))
	app.Resize(412, 840)
	app.Settle()

	var findTextView func(v *nsgotest.View, target string) *nsgotest.View
	findTextView = func(v *nsgotest.View, target string) *nsgotest.View {
		if v == nil {
			return nil
		}
		if v.Text == target {
			return v
		}
		for _, c := range v.Children {
			if found := findTextView(c, target); found != nil {
				return found
			}
		}
		return nil
	}

	tabAll := app.Find("sidebar-tab-all")
	tabContacts := app.Find("sidebar-tab-contacts")
	allLabel := findTextView(tabAll, "全部")
	contactsLabel := findTextView(tabContacts, "联系人")
	if allLabel == nil {
		t.Fatalf("expected active Android tab sidebar-tab-all to show label 全部")
	}
	if contactsLabel == nil {
		t.Fatalf("expected inactive Android tab sidebar-tab-contacts to also show label 联系人")
	}
	if allLabel.TextStyle.Font.Weight != core.FontWeightBold {
		t.Fatalf("expected active Android tab label to be bold, got %v", allLabel.TextStyle.Font.Weight)
	}
	if contactsLabel.TextStyle.Font.Weight == core.FontWeightBold {
		t.Fatalf("expected inactive Android tab label not to be bold, got %v", contactsLabel.TextStyle.Font.Weight)
	}

	app.Press("sidebar-tab-contacts")
	app.Settle()

	tabAll = app.Find("sidebar-tab-all")
	tabContacts = app.Find("sidebar-tab-contacts")
	allLabel = findTextView(tabAll, "全部")
	contactsLabel = findTextView(tabContacts, "联系人")
	if allLabel == nil || allLabel.TextStyle.Font.Weight == core.FontWeightBold {
		t.Fatalf("expected deselected Android tab label 全部 to remain visible without bold, got %+v", allLabel)
	}
	if contactsLabel == nil || contactsLabel.TextStyle.Font.Weight != core.FontWeightBold {
		t.Fatalf("expected selected Android tab label 联系人 to be bold, got %+v", contactsLabel)
	}

	// Narrow sidebar/tabs (< 200pt) hides labels automatically.
	app.Resize(210, 840)
	app.Settle()
	if findTextView(app.Find("sidebar-tab-contacts"), "联系人") != nil {
		t.Fatalf("expected Android tab label 联系人 to hide when tabs width < 200")
	}

	// Expanding back restores labels.
	app.Resize(412, 840)
	app.Settle()
	if findTextView(app.Find("sidebar-tab-contacts"), "联系人") == nil {
		t.Fatalf("expected Android tab label 联系人 to reappear when width >= 200")
	}
}
