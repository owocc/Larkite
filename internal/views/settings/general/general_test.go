package general

import (
	"runtime"
	"testing"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestGeneralPageLiquidGlassToggle(t *testing.T) {
	var appState *state.AppState
	openedPower := false
	openedNetwork := false

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState, func() { openedPower = true }, func() { openedNetwork = true })
	})

	if app.Find("settings-general-page") == nil {
		t.Fatal("expected settings-general-page to render")
	}

	app.Press("nav-settings-power-saving")
	app.Press("nav-settings-network")
	if !openedPower || !openedNetwork {
		t.Fatalf("expected nested navigation callbacks to fire (power=%v network=%v)", openedPower, openedNetwork)
	}

	if runtime.GOOS != "darwin" {
		if len(app.QueryMounted("switch-general-liquid-glass")) != 0 {
			t.Fatal("expected switch-general-liquid-glass to be hidden on non-darwin platforms")
		}
		if appState.LiquidGlassEnabled() {
			t.Fatal("expected LiquidGlassEnabled() to be false on non-darwin platforms")
		}
		return
	}

	if app.Find("switch-general-liquid-glass") == nil {
		t.Fatal("expected switch-general-liquid-glass on darwin")
	}
	if !appState.GeneralConfig.Get().LiquidGlass || !appState.LiquidGlassEnabled() {
		t.Fatal("expected Liquid Glass to default to enabled on darwin")
	}

	app.Press("switch-general-liquid-glass")
	app.Settle()
	if appState.GeneralConfig.Get().LiquidGlass || appState.LiquidGlassEnabled() {
		t.Fatal("expected Liquid Glass to be disabled after pressing switch")
	}
	if appState.Store.LoadGeneralConfig().LiquidGlass {
		t.Fatal("expected LiquidGlass=false to be persisted")
	}

	app.Press("switch-general-liquid-glass")
	app.Settle()
	if !appState.GeneralConfig.Get().LiquidGlass || !appState.LiquidGlassEnabled() {
		t.Fatal("expected Liquid Glass to be re-enabled after pressing switch again")
	}
	if !appState.Store.LoadGeneralConfig().LiquidGlass {
		t.Fatal("expected LiquidGlass=true to be persisted")
	}
}
