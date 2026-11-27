package appearance

import (
	"testing"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAppearanceChatStyleShowAvatarSwitch(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(780)},
			Children: []core.Node{
				Page(cx, appState, nil),
			},
		}
	})

	if !appState.ShowChatAvatar() {
		t.Fatalf("expected ShowChatAvatar to default to true")
	}
	if !app.Exists("switch-chat-show-avatar") {
		t.Fatalf("expected switch-chat-show-avatar to exist")
	}

	app.Press("switch-chat-show-avatar")
	app.Settle()
	if appState.ShowChatAvatar() {
		t.Fatalf("expected ShowChatAvatar to become false after pressing switch")
	}
	if got := appState.Store.LoadChatStyleConfig().ShowAvatar; got {
		t.Fatalf("expected persisted ShowAvatar to be false")
	}

	app.Press("switch-chat-show-avatar")
	app.Settle()
	if !appState.ShowChatAvatar() {
		t.Fatalf("expected ShowChatAvatar to become true after pressing switch again")
	}
	if got := appState.Store.LoadChatStyleConfig().ShowAvatar; !got {
		t.Fatalf("expected persisted ShowAvatar to be true")
	}
}
