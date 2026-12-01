package developer

import (
	"fmt"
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

	if appState.DeveloperModeEnabled() {
		t.Fatalf("expected DeveloperModeEnabled to be false by default")
	}
	app.Press("switch-dev-mode-enabled")
	if !appState.DeveloperModeEnabled() {
		t.Fatalf("expected DeveloperModeEnabled to be true after toggle")
	}
	if got := appState.Store.LoadDeveloperConfig().Enabled; !got {
		t.Fatalf("expected DeveloperConfig.Enabled=true to be persisted")
	}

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

	app.Press("switch-dev-mode-enabled")
	if appState.DeveloperModeEnabled() {
		t.Fatalf("expected DeveloperModeEnabled to be false after toggling back")
	}
	if got := appState.Store.LoadDeveloperConfig().Enabled; got {
		t.Fatalf("expected DeveloperConfig.Enabled=false to be persisted")
	}

	app.Press("switch-dev-copy-raw-message")
	if appState.CopyRawMessageEnabled() {
		t.Fatalf("expected CopyRawMessageEnabled to be false after toggling back")
	}
	if got := appState.Store.LoadDeveloperConfig().CopyRawMessageEnabled; got {
		t.Fatalf("expected CopyRawMessageEnabled=false to be persisted")
	}
}

func TestDeveloperPageOpenAPIConsoleNavigation(t *testing.T) {
	opened := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		return Page(cx, appState, func() { opened = true })
	})

	app.Press("nav-dev-openapi")
	if !opened {
		t.Fatalf("expected pressing nav-dev-openapi to invoke open console callback")
	}
}

func TestOpenAPIPageRenders(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		return OpenAPIPage(cx, appState)
	})

	if app.Find("developer-openapi-page") == nil {
		t.Fatalf("expected developer-openapi-page to render")
	}
	if app.Find("btn-openapi-send") == nil {
		t.Fatalf("expected btn-openapi-send to render")
	}
}

func TestDeveloperPageLogControlsRequireDeveloperMode(t *testing.T) {
	var appState *state.AppState
	var actionLogs []string

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetActionLogger(func(format string, args ...any) {
			actionLogs = append(actionLogs, fmt.Sprintf(format, args...))
		})
		return Page(cx, appState)
	})

	// Defaults: both network and action logs are off and suppressed.
	if appState.NetworkLogEnabled() || appState.ActionLogEnabled() {
		t.Fatalf("expected network and action logs to be disabled by default")
	}
	if appState.Client.NetworkLogEnabled() {
		t.Fatalf("expected FeishuClient network logging to be disabled by default")
	}
	appState.LogAction("should not emit")
	if len(actionLogs) != 0 {
		t.Fatalf("expected no action logs by default, got %v", actionLogs)
	}

	// Log toggles should be disabled while developer mode is off.
	if sw := app.Find("switch-dev-network-log"); sw == nil || !sw.Props.Disabled {
		t.Fatalf("expected switch-dev-network-log to be disabled while developer mode is off, got %+v", sw)
	}
	if sw := app.Find("switch-dev-action-log"); sw == nil || !sw.Props.Disabled {
		t.Fatalf("expected switch-dev-action-log to be disabled while developer mode is off, got %+v", sw)
	}
	if cfg := appState.Store.LoadDeveloperConfig(); cfg.NetworkLogEnabled || cfg.ActionLogEnabled {
		t.Fatalf("expected persisted log flags to remain false when developer mode is disabled, got %+v", cfg)
	}

	// Enable developer mode, then toggle network and action logs independently.
	app.Press("switch-dev-mode-enabled")
	app.Settle()

	if sw := app.Find("switch-dev-network-log"); sw == nil || sw.Props.Disabled {
		t.Fatalf("expected switch-dev-network-log to be enabled once developer mode is on, got %+v", sw)
	}
	if sw := app.Find("switch-dev-action-log"); sw == nil || sw.Props.Disabled {
		t.Fatalf("expected switch-dev-action-log to be enabled once developer mode is on, got %+v", sw)
	}

	app.Press("switch-dev-network-log")
	if !appState.NetworkLogEnabled() || !appState.Client.NetworkLogEnabled() {
		t.Fatalf("expected network log to be enabled after toggling in developer mode")
	}
	if appState.ActionLogEnabled() {
		t.Fatalf("expected action log to remain disabled when only network log is toggled")
	}

	app.Press("switch-dev-action-log")
	if !appState.ActionLogEnabled() {
		t.Fatalf("expected action log to be enabled after toggling in developer mode")
	}
	if cfg := appState.Store.LoadDeveloperConfig(); !cfg.NetworkLogEnabled || !cfg.ActionLogEnabled {
		t.Fatalf("expected both log flags to be persisted, got %+v", cfg)
	}

	appState.LogAction("action %d", 1)
	if len(actionLogs) != 1 || actionLogs[0] != "action 1" {
		t.Fatalf("expected action log to emit when enabled, got %v", actionLogs)
	}

	// Turning developer mode off suppresses both network and action logging.
	app.Press("switch-dev-mode-enabled")
	app.Settle()
	if appState.NetworkLogEnabled() || appState.ActionLogEnabled() || appState.Client.NetworkLogEnabled() {
		t.Fatalf("expected all logs to be suppressed when developer mode is turned off")
	}
	appState.LogAction("should not emit 2")
	if len(actionLogs) != 1 {
		t.Fatalf("expected no additional action logs after disabling developer mode, got %v", actionLogs)
	}
}
