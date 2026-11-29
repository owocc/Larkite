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

func TestMobileChatTopSafePadding(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		chat := models.ChatItem{ChatID: "oc_mobile_pad", Name: "Mobile Chat", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		appState.Messages.Set([]models.MessageItem{
			{
				MessageID: "om_1",
				MsgType:   "text",
				Sender:    &models.MessageSender{ID: "ou_other", SenderName: "Alice"},
				Body:      &models.MessageBody{Content: `{"text":"Hello mobile"}`},
			},
		})
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{
		OS:       core.OSAndroid,
		Idiom:    core.IdiomPhone,
		SafeArea: core.Edges{Top: 44, Bottom: 34},
	}))
	app.Resize(412, 840)
	app.Settle()

	header := app.Find("chat-header")
	content := app.Find("chat-message-content")
	if header == nil || content == nil {
		t.Fatalf("expected chat-header (%v) and chat-message-content (%v) to exist", header != nil, content != nil)
	}
	headerBottom := header.Frame.Origin.Y + header.Frame.Size.Height
	if len(content.Children) == 0 {
		t.Fatalf("expected message child inside chat-message-content")
	}
	firstMsg := content.Children[len(content.Children)-1]
	if firstMsg.Frame.Origin.Y < headerBottom+12 {
		t.Fatalf("expected first message Origin.Y (%v) >= headerBottom+12 (%v)",
			firstMsg.Frame.Origin.Y, headerBottom+12)
	}
}
