package general

import (
	"testing"

	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestGeneralPageNavigationAndNoMaterialSwitch(t *testing.T) {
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

	if len(app.QueryMounted("switch-general-liquid-glass")) != 0 {
		t.Fatal("expected switch-general-liquid-glass to be removed from general settings")
	}
}

func TestGeneralPageAndroidPredictiveBackToggle(t *testing.T) {
	var deskState *state.AppState
	desk := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		deskState = state.NewAppState(cx)
		return Page(cx, deskState, func() {}, func() {})
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	if len(desk.QueryMounted("switch-general-predictive-back")) != 0 {
		t.Fatal("expected switch-general-predictive-back to be hidden on non-Android platforms")
	}

	var androidState *state.AppState
	androidApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		androidState = state.NewAppState(cx)
		return Page(cx, androidState, func() {}, func() {})
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	if len(androidApp.QueryMounted("switch-general-predictive-back")) == 0 {
		t.Fatal("expected switch-general-predictive-back on Android")
	}
	if !androidState.PredictiveBackEnabled() {
		t.Fatal("expected PredictiveBack to default to enabled")
	}

	androidState.SetPredictiveBack(false)
	androidApp.Settle()
	if androidState.PredictiveBackEnabled() {
		t.Fatal("expected PredictiveBack to be disabled")
	}
	if androidState.Store.LoadGeneralConfig().EffectivePredictiveBack() {
		t.Fatal("expected PredictiveBack=false to be persisted")
	}
}
