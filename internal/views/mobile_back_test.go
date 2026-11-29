package views

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMobileSystemBackNavigation(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return LoginView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	// Open settings -> nested credentials add page
	app.Press("id:btn-open-settings")
	app.Press("id:nav-settings-credentials")
	app.Press("id:btn-add-credential")
	app.Find("id:btn-save-credential")

	// First system back pops nested add-credential page back to credentials list
	app.Key("Escape")
	app.Find("id:btn-add-credential")

	// Second system back pops credentials list back to account hub
	app.Key("Escape")
	app.Find("id:settings-account-hub-page")

	// Third system back closes settings back to login view
	app.Key("Escape")
	app.Find("id:btn-oauth-login")
}

func TestMainViewMobileBackFromChatDetail(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_test_chat",
			Name:     "测试会话",
			ChatMode: "group",
		})
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	app.Settle()
	if appState.SelectedChat.Get() == nil {
		t.Fatal("expected SelectedChat to be set initially")
	}

	// System back in compact mobile mode returns from chat detail to chat list
	app.Key("Escape")
	app.Settle()
	if appState.SelectedChat.Get() != nil {
		t.Fatalf("expected SelectedChat to be cleared on system back, got %+v", appState.SelectedChat.Get())
	}
}

func TestMainViewAndroidTopSafeArea(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:    core.OSAndroid,
		Idiom: core.IdiomPhone,
	}))
	app.Settle()
	app.SetEnvironment(core.Environment{
		OS:       core.OSAndroid,
		Idiom:    core.IdiomPhone,
		SafeArea: core.Edges{Top: 44, Bottom: 34},
	})
	app.Settle()
	if appState.SelectedChat.Get() != nil {
		t.Fatalf("expected SelectedChat to stay nil on mobile startup, got %+v", appState.SelectedChat.Get())
	}
	app.Find("id:plain-sidebar-card")
	app.Find("id:sidebar-header-title")
}
