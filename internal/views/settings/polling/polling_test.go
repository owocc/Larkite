package polling

import (
	"testing"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestPollingPageIntervalConfiguration(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState)
	})

	if app.Find("settings-polling-page") == nil {
		t.Fatal("expected settings-polling-page to render")
	}

	// Select 15s active interval, 120s background interval, 60s chat-list interval, and 5 inactive chats.
	app.Press("polling-active-15")
	app.Press("polling-bg-120")
	app.Press("polling-chatlist-60")
	app.Press("polling-inactive-5")
	app.Settle()

	cfg := appState.PollingConfig.Get()
	if cfg.ActiveIntervalSeconds != 15 || cfg.BackgroundIntervalSeconds != 120 || cfg.ChatListIntervalSeconds != 60 || cfg.CheckTopInactiveChats != 5 {
		t.Fatalf("unexpected PollingConfig: %+v", cfg)
	}
	if Summary(cfg) != "每 15 秒" {
		t.Fatalf("Summary() = %q, want 每 15 秒", Summary(cfg))
	}

	// Toggle automatic polling off.
	app.Press("switch-polling-enabled")
	app.Settle()
	if appState.PollingConfig.Get().Enabled {
		t.Fatal("expected polling to be disabled after toggle")
	}
	if Summary(appState.PollingConfig.Get()) != "已关闭" {
		t.Fatalf("Summary() when disabled = %q, want 已关闭", Summary(appState.PollingConfig.Get()))
	}
	if appState.Store.LoadPollingConfig().Enabled {
		t.Fatal("expected Enabled=false to be persisted")
	}
}
