package developer

import (
	"testing"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDeveloperPageCopyRawMessageToggle(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState)
	})

	if appState.CopyRawMessageEnabled() {
		t.Fatalf("expected CopyRawMessageEnabled to be false by default")
	}

	app.Press("switch-dev-copy-raw-message")
	if !appState.CopyRawMessageEnabled() {
		t.Fatalf("expected CopyRawMessageEnabled to be true after toggle")
	}
	if got := appState.Store.LoadDeveloperConfig().CopyRawMessageEnabled; !got {
		t.Fatalf("expected CopyRawMessageEnabled=true to be persisted")
	}

	app.Press("switch-dev-copy-raw-message")
	if appState.CopyRawMessageEnabled() {
		t.Fatalf("expected CopyRawMessageEnabled to be false after toggling back")
	}
	if got := appState.Store.LoadDeveloperConfig().CopyRawMessageEnabled; got {
		t.Fatalf("expected CopyRawMessageEnabled=false to be persisted")
	}
}
