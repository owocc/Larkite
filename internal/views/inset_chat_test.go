package views

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func assertFloatingChatStyle(t *testing.T, app *nsgotest.App, mode string, material models.SurfaceMaterial) {
	t.Helper()

	pane := app.Find("chat-pane")
	header := app.Find("chat-header")
	scroll := app.Find("chat-message-scroll")
	composer := app.Find("chat-composer")
	wallpaper := app.Find("chat-wallpaper-layer")
	msgLayer := app.Find("chat-message-layer")
	blurLayer := app.Find("chat-blur-layer")
	chromeLayer := app.Find("chat-chrome-layer")
	if pane == nil || header == nil || scroll == nil || composer == nil ||
		wallpaper == nil || msgLayer == nil || blurLayer == nil || chromeLayer == nil {
		t.Fatalf("expected chat views and layers to exist (pane=%v header=%v scroll=%v composer=%v wallpaper=%v msgLayer=%v blurLayer=%v chromeLayer=%v)",
			pane != nil, header != nil, scroll != nil, composer != nil,
			wallpaper != nil, msgLayer != nil, blurLayer != nil, chromeLayer != nil)
	}
	// Verify stacking order: wallpaper (1) < messages & blur (2) < chrome header/input (3).
	parent := chromeLayer.Parent
	idxOf := func(v *nsgotest.View) int {
		for i, c := range parent.Children {
			if c == v {
				return i
			}
		}
		return -1
	}
	if !(idxOf(wallpaper) < idxOf(msgLayer) && idxOf(msgLayer) < idxOf(blurLayer) && idxOf(blurLayer) < idxOf(chromeLayer)) {
		t.Fatalf("[%s] unexpected layer order: wallpaper=%d msgLayer=%d blurLayer=%d chromeLayer=%d",
			mode, idxOf(wallpaper), idxOf(msgLayer), idxOf(blurLayer), idxOf(chromeLayer))
	}

	// Header has no background and floats over the top of the pane.
	if header.Style.Background != 0 {
		t.Fatalf("[%s] expected chat-header to have no background, got %#08x", mode, uint32(header.Style.Background))
	}
	if header.Frame.Origin.Y != 8 {
		t.Fatalf("[%s] expected chat-header Origin.Y (%v) to float at top (8)", mode, header.Frame.Origin.Y)
	}

	// Header pills have full-pill corners, and Liquid Glass, translucent blur, or solid opaque fill.
	for _, id := range []string{"chat-header-title", "chat-header-actions"} {
		pill := app.Find(id)
		if pill == nil {
			t.Fatalf("[%s] expected %s to exist", mode, id)
		}
		switch material {
		case models.MaterialGlass:
			if pill.Style.Effects == nil || len(pill.Style.Effects.BackdropFilters) == 0 {
				t.Fatalf("[%s] expected %s to have backdrop blur filter when Liquid Glass is enabled", mode, id)
			}
			if pill.Style.Glass != core.GlassRegular {
				t.Fatalf("[%s] expected %s Glass = GlassRegular, got %v", mode, id, pill.Style.Glass)
			}
			if pill.Style.Background != 0 {
				t.Fatalf("[%s] expected %s to have no background overlay when Liquid Glass is enabled, got %#08x", mode, id, uint32(pill.Style.Background))
			}
		case models.MaterialBlur:
			if pill.Style.Effects == nil || len(pill.Style.Effects.BackdropFilters) == 0 {
				t.Fatalf("[%s] expected %s to have backdrop blur filter in blur mode", mode, id)
			}
			if pill.Style.Glass != core.GlassNone {
				t.Fatalf("[%s] expected %s Glass = GlassNone in blur mode, got %v", mode, id, pill.Style.Glass)
			}
		default:
			if pill.Style.Effects != nil && len(pill.Style.Effects.BackdropFilters) > 0 {
				t.Fatalf("[%s] expected %s to have no backdrop blur filter when Liquid Glass is disabled", mode, id)
			}
			if pill.Style.Glass != core.GlassNone {
				t.Fatalf("[%s] expected %s Glass = GlassNone when Liquid Glass is disabled, got %v", mode, id, pill.Style.Glass)
			}
			if pill.Style.Background&0xff != 0xff {
				t.Fatalf("[%s] expected %s to have solid opaque background when Liquid Glass is disabled, got %#08x", mode, id, uint32(pill.Style.Background))
			}
		}
		if pill.Style.CornerRadius < 999 {
			t.Fatalf("[%s] expected %s to be full pill (CornerRadius >= 999), got %v", mode, id, pill.Style.CornerRadius)
		}
	}

	// Message scroll list spans the full height of the window/pane.
	if scroll.Frame.Size.Height != pane.Frame.Size.Height || pane.Frame.Size.Height != 640 {
		t.Fatalf("[%s] expected chat-message-scroll height (%v) and pane height (%v) to match window height (640)",
			mode, scroll.Frame.Size.Height, pane.Frame.Size.Height)
	}

	// Progressive blur overlays span 100% of the window width (900) with no background color.
	for _, blurID := range []string{"chat-top-progressive-blur", "chat-bottom-progressive-blur"} {
		blurView := app.Find(blurID)
		if blurView == nil {
			t.Fatalf("[%s] expected %s to exist", mode, blurID)
		}
		if blurView.Frame.Size.Width != 900 || blurView.Frame.Origin.X != 0 {
			t.Fatalf("[%s] expected %s to span full window width (X=0, Width=900), got X=%v Width=%v",
				mode, blurID, blurView.Frame.Origin.X, blurView.Frame.Size.Width)
		}
		if blurView.Style.Background != 0 {
			t.Fatalf("[%s] expected %s to have no background color, got %#08x", mode, blurID, uint32(blurView.Style.Background))
		}
		if blurView.Style.Effects == nil || len(blurView.Style.Effects.BackdropFilters) == 0 || blurView.Style.Effects.Mask == nil {
			t.Fatalf("[%s] expected %s to have BackdropFilters and gradient Mask for progressive blur", mode, blurID)
		}
	}

	// Composer floats over the bottom of the scroll list as a full pill.
	composerY := composer.Frame.Origin.Y
	for p := composer.Parent; p != nil && p != chromeLayer; p = p.Parent {
		composerY += p.Frame.Origin.Y
	}
	if composerY+composer.Frame.Size.Height > scroll.Frame.Size.Height {
		t.Fatalf("[%s] expected floating composer (bottom=%v) to sit inside scroll height (%v)",
			mode, composerY+composer.Frame.Size.Height, scroll.Frame.Size.Height)
	}
	if composerY < scroll.Frame.Size.Height-120 {
		t.Fatalf("[%s] expected floating composer near bottom of chat, got Y=%v", mode, composerY)
	}
	if composer.Style.CornerRadius < 999 {
		t.Fatalf("[%s] expected floating composer to be full pill (CornerRadius >= 999), got %v", mode, composer.Style.CornerRadius)
	}
	switch material {
	case models.MaterialGlass:
		if composer.Style.Glass != core.GlassRegular {
			t.Fatalf("[%s] expected floating composer Glass = GlassRegular, got %v", mode, composer.Style.Glass)
		}
		if composer.Style.Effects == nil || len(composer.Style.Effects.BackdropFilters) == 0 {
			t.Fatalf("[%s] expected floating composer to have backdrop blur filter", mode)
		}
		if composer.Style.Background != 0 {
			t.Fatalf("[%s] expected floating composer to have no background overlay, got %#08x", mode, uint32(composer.Style.Background))
		}
	case models.MaterialBlur:
		if composer.Style.Glass != core.GlassNone {
			t.Fatalf("[%s] expected floating composer Glass = GlassNone in blur mode, got %v", mode, composer.Style.Glass)
		}
		if composer.Style.Effects == nil || len(composer.Style.Effects.BackdropFilters) == 0 {
			t.Fatalf("[%s] expected floating composer to have backdrop blur filter in blur mode", mode)
		}
	default:
		if composer.Style.Glass != core.GlassNone {
			t.Fatalf("[%s] expected floating composer Glass = GlassNone when Liquid Glass is disabled, got %v", mode, composer.Style.Glass)
		}
		if composer.Style.Effects != nil && len(composer.Style.Effects.BackdropFilters) > 0 {
			t.Fatalf("[%s] expected floating composer to have no backdrop blur filter when Liquid Glass is disabled", mode)
		}
		if composer.Style.Background&0xff != 0xff {
			t.Fatalf("[%s] expected floating composer to have solid opaque background when Liquid Glass is disabled, got %#08x", mode, uint32(composer.Style.Background))
		}
	}
}

func TestWorkspaceFloatingStyleInInsetAndPlainModes(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_test_inset",
			Name:     "NSGo",
			ChatMode: "group",
		})
		appState.Messages.Set([]models.MessageItem{
			{
				MessageID: "om_1",
				MsgType:   "text",
				Body:      &models.MessageBody{Content: `{"text":"Hello inset"}`},
			},
		})
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))
	app.Resize(900, 640)
	app.Settle()

	assertFloatingChatStyle(t, app, "inset", appState.SurfaceMaterial())
	if insetSidebar := app.Find("inset-sidebar-card"); insetSidebar == nil || insetSidebar.Style.CornerRadius != 14 {
		t.Fatalf("expected inset-sidebar-card with CornerRadius 14")
	}

	// Switching to plain (non-inset) mode keeps the same floating chat style & full-width progressive blur.
	appState.SetInsetLayout(false)
	app.Settle()

	assertFloatingChatStyle(t, app, "plain", appState.SurfaceMaterial())
	if plainSidebar := app.Find("plain-sidebar-card"); plainSidebar == nil || plainSidebar.Style.CornerRadius != 0 {
		t.Fatalf("expected plain-sidebar-card with CornerRadius 0")
	}

	// Disabling Liquid Glass switches floating chrome to solid opaque surfaces without blur.
	appState.SetLiquidGlass(false)
	app.Settle()

	assertFloatingChatStyle(t, app, "solid", models.MaterialSolid)
}

func TestCompactSinglePanelBreakpoint(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))
	// Below 650pt breakpoint: single-panel compact mode.
	app.Resize(520, 640)
	app.Settle()

	sidebar := app.Find("inset-sidebar-card")
	if sidebar == nil {
		t.Fatalf("expected inset-sidebar-card to be visible when no chat is selected in compact mode")
	}
	if sidebar.Frame.Size.Width < 480 {
		t.Fatalf("expected compact sidebar to fill window width (~504), got %v", sidebar.Frame.Size.Width)
	}
	if app.Exists("chat-pane") {
		t.Fatalf("expected chat-pane to be hidden when showing list in compact mode")
	}
	if app.Exists("btn-compact-back") {
		t.Fatalf("expected btn-compact-back not to exist when showing list")
	}

	// Selecting a chat switches to detail-only view with a back button in header.
	appState.SelectedChat.Set(&models.ChatItem{
		ChatID:   "oc_compact_1",
		Name:     "Compact Chat",
		ChatMode: "group",
	})
	app.Settle()

	if app.Exists("inset-sidebar-card") {
		t.Fatalf("expected inset-sidebar-card to be hidden when chat detail is active in compact mode")
	}
	pane := app.Find("chat-pane")
	if pane == nil || pane.Frame.Size.Width != 520 {
		t.Fatalf("expected chat-pane to span full 520pt width in compact mode, got %+v", pane)
	}
	backBtn := app.Find("btn-compact-back")
	if backBtn == nil {
		t.Fatalf("expected btn-compact-back in chat header in compact mode")
	}

	// Clicking the back button returns to the chat list.
	app.Press("btn-compact-back")
	app.Settle()

	if appState.SelectedChat.Get() != nil {
		t.Fatalf("expected SelectedChat to be nil after pressing back button")
	}
	if !app.Exists("inset-sidebar-card") {
		t.Fatalf("expected inset-sidebar-card to reappear after pressing back button")
	}
	if app.Exists("chat-pane") {
		t.Fatalf("expected chat-pane to hide after returning to list")
	}

	// Switching to "我的" tab in compact mode shows the Settings menu list first, not the detail panel.
	app.Press("sidebar-tab-me")
	app.Settle()

	if !app.Exists("sidebar-me-view") {
		t.Fatalf("expected sidebar-me-view to be visible when opening Me tab in compact mode")
	}
	if app.Exists("settings-right-panel") {
		t.Fatalf("expected settings-right-panel to remain hidden until a settings item is selected")
	}

	// Selecting a settings category enters the detail panel with a single unified back button.
	app.Press("nav-settings-general")
	app.Settle()

	if !app.Exists("settings-right-panel") {
		t.Fatalf("expected settings-right-panel to open after selecting a category")
	}
	if app.Exists("inset-sidebar-card") {
		t.Fatalf("expected inset-sidebar-card to hide while viewing settings detail in compact mode")
	}
	if !app.Exists("btn-settings-back") {
		t.Fatalf("expected unified btn-settings-back in settings detail header")
	}

	// Pressing the unified back button returns to the "我的" settings list.
	app.Press("btn-settings-back")
	app.Settle()

	if !app.Exists("sidebar-me-view") {
		t.Fatalf("expected sidebar-me-view to reappear after pressing btn-settings-back")
	}
	if app.Exists("settings-right-panel") {
		t.Fatalf("expected settings-right-panel to hide after returning to Me menu")
	}
}

func TestChatEdgeFadeOnNonApplePlatforms(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  core.Environment
		w, h core.Points
	}{
		{name: "Android", env: core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}, w: 412, h: 840},
		{name: "Windows", env: core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, w: 900, h: 640},
		{name: "Linux", env: core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}, w: 900, h: 640},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var appState *state.AppState
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				appState = state.NewAppState(cx)
				chat := &models.ChatItem{ChatID: "oc_fade", Name: "Fade Chat", ChatMode: "group"}
				appState.Chats.Set([]models.ChatItem{*chat})
				appState.SelectedChat.Set(chat)
				return MainView(cx, appState)
			}, nsgotest.Environment(tc.env))
			app.Resize(tc.w, tc.h)
			app.Settle()

			for _, id := range []string{"chat-top-progressive-blur", "chat-bottom-progressive-blur"} {
				v := app.Find(id)
				if v == nil {
					t.Fatalf("[%s] expected %s to exist", tc.name, id)
				}
				if v.Style.Effects == nil || len(v.Style.Effects.Gradients) == 0 {
					t.Fatalf("[%s] expected %s to use gradient fade", tc.name, id)
				}
				stops := v.Style.Effects.Gradients[0].Stops
				lastColor := stops[len(stops)-1].Color
				if lastColor != appState.Theme.Background() {
					t.Fatalf("[%s] expected %s final gradient stop to be 100%% of Background (%#08x), got %#08x",
						tc.name, id, uint32(appState.Theme.Background()), uint32(lastColor))
				}
				if len(v.Style.Effects.BackdropFilters) > 0 || v.Style.Effects.Mask != nil {
					t.Fatalf("[%s] expected %s to disable progressive blur (no BackdropFilters or Mask), got Filters=%v Mask=%v",
						tc.name, id, v.Style.Effects.BackdropFilters, v.Style.Effects.Mask)
				}
			}

			composer := app.Find("chat-composer")
			if composer == nil {
				t.Fatalf("[%s] expected chat-composer to exist", tc.name)
			}
			wantMinH := float32(40)
			if tc.env.OS == core.OSAndroid {
				wantMinH = 48
			}
			if composer.Frame.Size.Height != core.Points(wantMinH) {
				t.Fatalf("[%s] expected chat-composer height=%v, got %v", tc.name, wantMinH, composer.Frame.Size.Height)
			}
		})
	}
}

func TestCompactModeNoSidebarSelectionHighlight(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_sel", Name: "Selected Chat", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))

	// Wide mode: selected chat row has SidebarSelected background.
	app.Resize(900, 640)
	app.Settle()
	wideRow := app.Find("chat-row-oc_sel")
	if wideRow == nil || wideRow.Style.Background != appState.Theme.SidebarSelected() {
		t.Fatalf("expected wide mode chat-row-oc_sel to have SidebarSelected background, got %+v", wideRow)
	}

	// Compact mode: back to list -> selected chat row has no SidebarSelected highlight.
	app.Resize(412, 840)
	app.Settle()
	app.Press("btn-compact-back")
	app.Settle()
	compactRow := app.Find("chat-row-oc_sel")
	if compactRow == nil {
		t.Fatal("expected chat-row-oc_sel to exist in compact list")
	}
	if compactRow.Style.Background == appState.Theme.SidebarSelected() {
		t.Fatalf("expected compact mode chat-row-oc_sel not to have SidebarSelected highlight")
	}

	// Compact Me tab: nav-settings-general has no SidebarSelected highlight.
	app.Press("sidebar-tab-me")
	app.Settle()
	navRow := app.Find("nav-settings-general")
	if navRow == nil {
		t.Fatal("expected nav-settings-general to exist in compact Me tab")
	}
	if navRow.Style.Background == appState.Theme.SidebarSelected() {
		t.Fatalf("expected compact mode nav-settings-general not to have SidebarSelected highlight")
	}
}

func TestCompactChatHeaderTitleFillsRemainingWidth(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		chat := models.ChatItem{ChatID: "oc_hdr", Name: "Hi", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))

	// Wide mode: chat-header-title wraps its content and leaves space before actions.
	app.Resize(900, 640)
	app.Settle()
	wideTitle := app.Find("chat-header-title")
	wideActions := app.Find("chat-header-actions")
	if wideTitle == nil || wideActions == nil {
		t.Fatalf("expected chat-header-title and chat-header-actions in wide mode")
	}
	wideGap := wideActions.Frame.Origin.X - (wideTitle.Frame.Origin.X + wideTitle.Frame.Size.Width)
	if wideGap <= 40 {
		t.Fatalf("expected wide mode chat-header-title to hug content (gap=%v > 40)", wideGap)
	}

	// Compact mode (< 650pt): chat-header-title expands to occupy remaining header width.
	app.Resize(412, 840)
	app.Settle()
	compactTitle := app.Find("chat-header-title")
	compactActions := app.Find("chat-header-actions")
	if compactTitle == nil || compactActions == nil {
		t.Fatalf("expected chat-header-title and chat-header-actions in compact mode")
	}
	compactGap := compactActions.Frame.Origin.X - (compactTitle.Frame.Origin.X + compactTitle.Frame.Size.Width)
	if compactGap < 9 || compactGap > 11 {
		t.Fatalf("expected compact mode chat-header-title to fill remaining header width up to actions gap (~10pt), got gap=%v (title=%+v actions=%+v)",
			compactGap, compactTitle.Frame, compactActions.Frame)
	}
	avatar := app.Find("chat-header-avatar")
	if avatar == nil {
		t.Fatalf("expected chat-header-avatar to exist")
	}
	if avatar.Frame.Size.Width != 32 || avatar.Frame.Size.Height != 32 {
		t.Fatalf("expected chat-header-avatar to be 32x32 (HeaderPillHeight - 8), got %+v", avatar.Frame.Size)
	}
	if compactTitle.Frame.Size.Height != compactActions.Frame.Size.Height {
		t.Fatalf("expected chat-header-title height (%v) to match chat-header-actions height (%v)",
			compactTitle.Frame.Size.Height, compactActions.Frame.Size.Height)
	}

	// Resizing back to wide mode restores content-hugging width.
	app.Resize(900, 640)
	app.Settle()
	wideTitleAgain := app.Find("chat-header-title")
	wideActionsAgain := app.Find("chat-header-actions")
	if wideTitleAgain == nil || wideActionsAgain == nil {
		t.Fatalf("expected chat-header-title and chat-header-actions after resize back to wide")
	}
	wideGapAgain := wideActionsAgain.Frame.Origin.X - (wideTitleAgain.Frame.Origin.X + wideTitleAgain.Frame.Size.Width)
	if wideGapAgain <= 40 {
		t.Fatalf("expected wide mode chat-header-title to restore content width (gap=%v > 40)", wideGapAgain)
	}
}

func TestChatHeaderMoreMenuUsesNativeMenu(t *testing.T) {
	// Desktop (macOS): uses native OS PopupMenu via desktop.PopupMenu.
	var desktopState *state.AppState
	desktopApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		desktopState = state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_menu", Name: "Menu Chat", ChatMode: "group"}
		desktopState.Chats.Set([]models.ChatItem{chat})
		desktopState.SelectedChat.Set(&chat)
		return MainView(cx, desktopState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	desktopApp.Resize(900, 640)
	desktopApp.Settle()

	desktopApp.Press("btn-chat-more-menu")
	desktopApp.Settle()

	if len(desktopApp.PopupMenu) != 2 ||
		desktopApp.PopupMenu[0].Label != "查看详情" ||
		desktopApp.PopupMenu[1].Label != "刷新消息" {
		t.Fatalf("expected native desktop PopupMenu with 查看详情 & 刷新消息, got %+v", desktopApp.PopupMenu)
	}
	if desktopApp.PopupMenu[0].Icon.Empty() {
		t.Fatalf("expected 查看详情 native menu item to have user-id icon")
	}
	desktopApp.ChoosePopup("查看详情")
	desktopApp.Settle()

	if !desktopState.ShowInspector.Get() || !desktopApp.Exists("chat-detail-overlay") {
		t.Fatalf("expected choosing 查看详情 in native PopupMenu to open chat-detail-overlay")
	}
	if overlay := desktopApp.Find("chat-detail-overlay"); overlay == nil || overlay.Props.WindowDrag != core.WindowDragOff {
		t.Fatalf("expected chat-detail-overlay to set WindowDragOff so underlying chat-header WindowDragOn does not swallow back button clicks, got %+v", overlay)
	}

	// Clicking back button on overlay returns to chat.
	desktopApp.Press("btn-chat-detail-back")
	desktopApp.Settle()
	if desktopState.ShowInspector.Get() || desktopApp.Exists("chat-detail-overlay") {
		t.Fatalf("expected btn-chat-detail-back to close chat-detail-overlay")
	}

	// Clicking chat-header-title also opens chat-detail-overlay.
	desktopApp.Press("chat-header-title")
	desktopApp.Settle()
	if !desktopState.ShowInspector.Get() || !desktopApp.Exists("chat-detail-overlay") {
		t.Fatalf("expected pressing chat-header-title to open chat-detail-overlay")
	}

	// Detail overlay hides raw JSON card, removes top-right more button, and shows quick actions.
	if desktopApp.Exists("btn-chat-detail-more") {
		t.Fatalf("expected btn-chat-detail-more to be removed from chat-detail-overlay header")
	}
	for _, id := range []string{
		"btn-chat-detail-action-mute",
		"btn-chat-detail-action-search",
		"btn-chat-detail-action-block",
		"btn-chat-detail-action-more",
	} {
		if !desktopApp.Exists(id) {
			t.Fatalf("expected quick action button %s in chat-detail-overlay", id)
		}
	}
	for _, txt := range desktopApp.Texts() {
		if txt == "原始 OpenAPI JSON" {
			t.Fatalf("expected 原始 OpenAPI JSON to be hidden from chat-detail-overlay")
		}
	}

	// With developer mode disabled, clicking in-page 更多 only has 复制 Chat ID.
	desktopApp.Press("btn-chat-detail-action-more")
	desktopApp.Settle()
	if len(desktopApp.PopupMenu) != 1 || desktopApp.PopupMenu[0].Label != "复制 Chat ID" {
		t.Fatalf("expected only 复制 Chat ID when developer mode is disabled, got %+v", desktopApp.PopupMenu)
	}
	desktopApp.ClosePopup()
	desktopApp.Settle()

	// Enabling developer mode adds 复制原始 JSON to the in-page 更多 menu.
	devCfg := desktopState.DeveloperConfig.Get()
	devCfg.Enabled = true
	desktopState.UpdateDeveloperConfig(devCfg)
	desktopApp.Settle()

	desktopApp.Press("btn-chat-detail-action-more")
	desktopApp.Settle()
	if len(desktopApp.PopupMenu) != 2 || desktopApp.PopupMenu[1].Label != "复制原始 JSON" {
		t.Fatalf("expected 复制原始 JSON when developer mode is enabled, got %+v", desktopApp.PopupMenu)
	}
	desktopApp.ChoosePopup("复制原始 JSON")
	desktopApp.Settle()
	if desktopApp.Clipboard == "" {
		t.Fatalf("expected choosing 复制原始 JSON to copy chat JSON to clipboard")
	}

	// Mobile (Android): uses ui.Menu sheet/popup.
	var mobileState *state.AppState
	mobileApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		mobileState = state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_menu_m", Name: "Mobile Menu", ChatMode: "group"}
		mobileState.Chats.Set([]models.ChatItem{chat})
		mobileState.SelectedChat.Set(&chat)
		return MainView(cx, mobileState)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	mobileApp.Resize(412, 840)
	mobileApp.Settle()

	mobileApp.Press("btn-chat-more-menu")
	mobileApp.Settle()

	if !mobileApp.Exists("chat-menu-details") || !mobileApp.Exists("chat-menu-refresh") {
		t.Fatalf("expected chat-menu-details and chat-menu-refresh in mobile ui.Menu")
	}

	mobileApp.Press("chat-menu-details")
	mobileApp.Settle()

	if !mobileState.ShowInspector.Get() {
		t.Fatalf("expected pressing chat-menu-details to open inspector on mobile")
	}
}

func TestThreeColumnCardLayoutsIndependent(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_three_col",
			Name:     "Three Column Test",
			ChatMode: "group",
		})
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))
	app.Resize(1100, 640)
	app.Settle()

	// Default: sidebar and center area are plain.
	if app.Find("plain-sidebar-card") == nil {
		t.Fatalf("expected plain-sidebar-card by default")
	}
	if app.Find("chat-message-area") == nil || app.Exists("chat-message-card") {
		t.Fatalf("expected chat-message-area without chat-message-card by default")
	}

	// Enable center area card only + open right emoji panel (plain).
	appState.SetCenterInsetLayout(true)
	appState.RightPanelMode.Set("emoji")
	appState.ShowInspector.Set(true)
	app.Settle()

	plainSidebar := app.Find("plain-sidebar-card")
	centerCard := app.Find("chat-message-card")
	plainRight := app.Find("plain-right-panel-card")
	emojiPanel := app.Find("telegram-emoji-panel")
	if emojiPanel == nil {
		t.Fatalf("expected telegram-emoji-panel inside right panel")
	}
	if emojiPanel.Frame.Origin.Y != plainRight.Frame.Origin.Y {
		t.Fatalf("expected right panel to have no top title bar (emojiPanel Y=%v, plainRight Y=%v)", emojiPanel.Frame.Origin.Y, plainRight.Frame.Origin.Y)
	}
	if plainSidebar == nil || plainSidebar.Style.CornerRadius != 0 || plainSidebar.Style.BorderWidth != 0 || plainSidebar.Style.Borders != (core.Edges{}) {
		t.Fatalf("expected plain-sidebar-card with CornerRadius 0 and hidden borders when center card is enabled")
	}
	if plainSidebar.Style.Background != 0 {
		t.Fatalf("expected plain-sidebar-card to have no background when sidebar card is off, got %#08x", uint32(plainSidebar.Style.Background))
	}
	if centerCard == nil || centerCard.Style.CornerRadius != 14 || centerCard.Style.BorderWidth != 0 || centerCard.Style.Background == 0 {
		t.Fatalf("expected chat-message-card with CornerRadius 14, no border, and card background")
	}
	if plainRight == nil || plainRight.Style.CornerRadius != 0 || plainRight.Style.BorderWidth != 0 || plainRight.Style.Borders != (core.Edges{}) {
		t.Fatalf("expected plain-right-panel-card with CornerRadius 0 and hidden borders when center card is enabled")
	}
	if plainRight.Style.Background != 0 {
		t.Fatalf("expected plain-right-panel-card to have no background when right card is off, got %#08x", uint32(plainRight.Style.Background))
	}
	if gap := plainRight.Frame.Origin.X - (centerCard.Frame.Origin.X + centerCard.Frame.Size.Width); gap != 8 {
		t.Fatalf("expected 8pt gap between center card and plain right panel, got %v", gap)
	}

	// Enable sidebar card & right panel card too:
	// - card panels have no borders and add Surface background
	// - center + right panel combine into a single unified card panel with 0 internal gap
	appState.SetInsetLayout(true)
	appState.SetRightPanelInsetLayout(true)
	app.Settle()

	insetSidebar := app.Find("inset-sidebar-card")
	combinedCard := app.Find("combined-center-right-card")
	centerCard = app.Find("chat-message-card")
	insetRight := app.Find("inset-right-panel-card")
	if insetSidebar == nil || insetSidebar.Style.CornerRadius != 14 || insetSidebar.Style.BorderWidth != 0 || insetSidebar.Style.Borders != (core.Edges{}) || insetSidebar.Style.Background == 0 {
		t.Fatalf("expected inset-sidebar-card with CornerRadius 14, no border, and card background")
	}
	if combinedCard == nil || combinedCard.Style.CornerRadius != 14 || combinedCard.Style.BorderWidth != 0 || combinedCard.Style.Borders != (core.Edges{}) || combinedCard.Style.Background == 0 {
		t.Fatalf("expected combined-center-right-card with CornerRadius 14, no border, and card background, got card=%v radius=%v borderWidth=%v borders=%+v bg=%#08x",
			combinedCard != nil, combinedCard.Style.CornerRadius, combinedCard.Style.BorderWidth, combinedCard.Style.Borders, uint32(combinedCard.Style.Background))
	}
	if centerCard == nil || insetRight == nil {
		t.Fatalf("expected chat-message-card and inset-right-panel-card inside combined card")
	}
	if insetRight.Style.Borders != (core.Edges{Left: 1}) || insetRight.Style.Background == 0 {
		t.Fatalf("expected inset-right-panel-card to have left divider border and card background when combined with center card, got borders=%+v", insetRight.Style.Borders)
	}
	if gap1 := combinedCard.Frame.Origin.X - (insetSidebar.Frame.Origin.X + insetSidebar.Frame.Size.Width); gap1 != 8 {
		t.Fatalf("expected 8pt gap between sidebar card and combined card, got %v", gap1)
	}
	if gap2 := insetRight.Frame.Origin.X - (centerCard.Frame.Origin.X + centerCard.Frame.Size.Width); gap2 != 0 {
		t.Fatalf("expected 0pt gap between center and right panel inside combined card, got %v", gap2)
	}

	// Updating unified panel corner radius updates sidebar & combined card live.
	appState.SetPanelCornerRadius(20)
	app.Settle()
	if got := app.Find("inset-sidebar-card").Style.CornerRadius; got != 20 {
		t.Fatalf("expected inset-sidebar-card CornerRadius 20, got %v", got)
	}
	if got := app.Find("combined-center-right-card").Style.CornerRadius; got != 20 {
		t.Fatalf("expected combined-center-right-card CornerRadius 20, got %v", got)
	}

	// Switching to Settings ("我的" tab) uses the same center card setting and corner radius.
	app.Press("sidebar-tab-me")
	app.Settle()
	settingsCard := app.Find("settings-center-card")
	if settingsCard == nil || settingsCard.Style.CornerRadius != 20 {
		t.Fatalf("expected settings-center-card with CornerRadius 20 when CenterInsetLayout is true")
	}
	appState.SetCenterInsetLayout(false)
	app.Settle()
	if settingsPlain := app.Find("settings-center-area"); settingsPlain == nil || settingsPlain.Style.CornerRadius != 0 {
		t.Fatalf("expected settings-center-area with CornerRadius 0 when CenterInsetLayout is false")
	}
}

func TestSwitchingChatClosesChatDetailOverlay(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		chat1 := models.ChatItem{ChatID: "oc_detail_1", Name: "Chat One", ChatMode: "group"}
		chat2 := models.ChatItem{ChatID: "oc_detail_2", Name: "Chat Two", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat1, chat2})
		appState.SelectedChat.Set(&chat1)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Resize(900, 640)
	app.Settle()

	app.Press("chat-header-title")
	app.Settle()
	if !appState.ShowInspector.Get() || !app.Exists("chat-detail-overlay") {
		t.Fatalf("expected chat-detail-overlay to be open after pressing chat-header-title")
	}

	app.Press("chat-row-oc_detail_2")
	app.Settle()

	if appState.ShowInspector.Get() || app.Exists("chat-detail-overlay") {
		t.Fatalf("expected chat-detail-overlay to close after switching to another chat item in sidebar")
	}
	if sel := appState.SelectedChat.Get(); sel == nil || sel.ChatID != "oc_detail_2" {
		t.Fatalf("expected SelectedChat to switch to oc_detail_2, got %+v", sel)
	}
}
