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
	openedPolling := false

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState, func() { openedPower = true }, func() { openedNetwork = true }, func() { openedPolling = true })
	})

	if app.Find("settings-general-page") == nil {
		t.Fatal("expected settings-general-page to render")
	}

	app.Press("nav-settings-power-saving")
	app.Press("nav-settings-network")
	app.Press("nav-settings-polling")
	if !openedPower || !openedNetwork || !openedPolling {
		t.Fatalf("expected nested navigation callbacks to fire (power=%v network=%v polling=%v)", openedPower, openedNetwork, openedPolling)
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

func TestGeneralPagePrivacyModeToggles(t *testing.T) {
	var appState *state.AppState
	openedPrivacy := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState, func() {}, func() {}, func() {}, func() { openedPrivacy = true })
	})

	if len(app.QueryMounted("switch-general-privacy-mode")) == 0 {
		t.Fatal("expected switch-general-privacy-mode to render")
	}
	if len(app.QueryMounted("nav-settings-privacy")) == 0 {
		t.Fatal("expected nav-settings-privacy to render")
	}
	app.Press("nav-settings-privacy")
	if !openedPrivacy {
		t.Fatal("expected pressing nav-settings-privacy to open privacy subpage")
	}

	var privacyState *state.AppState
	privacyApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		privacyState = state.NewAppState(cx)
		return PrivacyPage(cx, privacyState)
	})

	if privacyApp.Find("settings-privacy-page") == nil {
		t.Fatal("expected settings-privacy-page to render")
	}
	if len(privacyApp.QueryMounted("switch-privacy-mode")) == 0 {
		t.Fatal("expected switch-privacy-mode to render on privacy subpage")
	}
	if len(privacyApp.QueryMounted("switch-general-privacy-hide-messages")) != 0 ||
		len(privacyApp.QueryMounted("switch-general-privacy-hide-avatars")) != 0 ||
		len(privacyApp.QueryMounted("switch-general-privacy-hide-message-images")) != 0 {
		t.Fatal("expected privacy sub-options to be hidden when privacy mode is off")
	}
	if privacyState.PrivacyModeEnabled() || privacyState.PrivacyHideMessagesEnabled() || privacyState.PrivacyHideAvatarsEnabled() || privacyState.PrivacyHideMessageImagesEnabled() {
		t.Fatal("expected privacy mode and all hiding options to default to disabled")
	}

	privacyState.SetPrivacyMode(true)
	privacyApp.Settle()

	if len(privacyApp.QueryMounted("switch-general-privacy-hide-messages")) == 0 ||
		len(privacyApp.QueryMounted("switch-general-privacy-hide-avatars")) == 0 ||
		len(privacyApp.QueryMounted("switch-general-privacy-hide-message-images")) == 0 {
		t.Fatal("expected all privacy sub-options to appear when privacy mode is enabled")
	}
	if !privacyState.PrivacyModeEnabled() {
		t.Fatal("expected PrivacyModeEnabled to be true")
	}
	if privacyState.PrivacyHideMessagesEnabled() || privacyState.PrivacyHideAvatarsEnabled() || privacyState.PrivacyHideMessageImagesEnabled() {
		t.Fatal("expected sub-options to remain false until toggled")
	}
	if got := privacyState.MaskPrivacyName("张三"); got != "•••" {
		t.Fatalf("expected MaskPrivacyName to mask name, got %q", got)
	}
	if got := privacyState.MaskPrivacyMessage("Secret message"); got != "Secret message" {
		t.Fatalf("expected MaskPrivacyMessage to keep message when hide-messages is off, got %q", got)
	}

	privacyState.SetPrivacyHideMessages(true)
	privacyState.SetPrivacyHideAvatars(true)
	privacyState.SetPrivacyHideMessageImages(true)
	privacyApp.Settle()

	if !privacyState.PrivacyHideMessagesEnabled() || !privacyState.PrivacyHideAvatarsEnabled() || !privacyState.PrivacyHideMessageImagesEnabled() {
		t.Fatal("expected all privacy sub-options to be active")
	}
	if got := privacyState.MaskPrivacyMessage("Secret"); got != "••••••" {
		t.Fatalf("expected MaskPrivacyMessage to mask message, got %q", got)
	}
	if got := privacyState.MaskPrivacyAvatarName("Alice"); got != "•••••" {
		t.Fatalf("expected MaskPrivacyAvatarName to mask initials, got %q", got)
	}
	if src := privacyState.PrivacyAvatarSource("https://example.com/a.png"); !src.Empty() {
		t.Fatal("expected PrivacyAvatarSource to return empty ImageSource when PrivacyHideAvatars is active")
	}

	persisted := privacyState.Store.LoadGeneralConfig()
	if !persisted.PrivacyMode || !persisted.PrivacyHideMessages || !persisted.PrivacyHideAvatars || !persisted.PrivacyHideMessageImages {
		t.Fatalf("expected privacy settings to be persisted, got %+v", persisted)
	}

	// Turning privacy mode off should disable all effective hiding while preserving sub-options.
	privacyState.SetPrivacyMode(false)
	privacyApp.Settle()
	if privacyState.PrivacyHideMessagesEnabled() || privacyState.PrivacyHideAvatarsEnabled() || privacyState.PrivacyHideMessageImagesEnabled() {
		t.Fatal("expected all effective hiding options to be false when PrivacyMode is off")
	}
	if got := privacyState.MaskPrivacyName("张三"); got != "张三" {
		t.Fatalf("expected MaskPrivacyName to return original name when PrivacyMode is off, got %q", got)
	}
	if got := privacyState.MaskPrivacyMessage("Secret"); got != "Secret" {
		t.Fatalf("expected MaskPrivacyMessage to return original message when PrivacyMode is off, got %q", got)
	}
	if src := privacyState.PrivacyAvatarSource("https://example.com/a.png"); src.Empty() {
		t.Fatal("expected PrivacyAvatarSource to return real ImageSource when PrivacyMode is off")
	}
}
