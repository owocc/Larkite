package notifications

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestNotificationsPageTogglesAndSoundSelection(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState)
	}, nsgotest.Size(680, 2000), nsgotest.Environment(core.Environment{
		OS:    core.OSMacOS,
		Idiom: core.IdiomDesktop,
	}))

	if app.Find("settings-notifications-page") == nil {
		t.Fatal("expected settings-notifications-page to render")
	}
	if app.Find("btn-notification-test") == nil {
		t.Fatal("expected btn-notification-test to render")
	}

	// Select Aurora sound tone.
	app.Press("notif-sound-opt-aurora")
	app.Settle()
	if got := appState.NotificationConfig.Get().SoundTone; got != models.SoundToneAurora {
		t.Fatalf("SoundTone = %q, want %q", got, models.SoundToneAurora)
	}

	// Select None (silent) tone -> disables sound automatically.
	app.Press("notif-sound-opt-none")
	app.Settle()
	cfg := appState.NotificationConfig.Get()
	if cfg.SoundTone != models.SoundToneNone || cfg.SoundEnabled {
		t.Fatalf("expected SoundTone=none & SoundEnabled=false, got tone=%q enabled=%v", cfg.SoundTone, cfg.SoundEnabled)
	}

	// Select Pop tone -> re-enables sound.
	app.Press("notif-sound-opt-pop")
	app.Settle()
	cfg = appState.NotificationConfig.Get()
	if cfg.SoundTone != models.SoundTonePop || !cfg.SoundEnabled {
		t.Fatalf("expected SoundTone=pop & SoundEnabled=true, got tone=%q enabled=%v", cfg.SoundTone, cfg.SoundEnabled)
	}

	// Toggle preview privacy & verify persistence.
	app.Press("switch-notif-show-preview")
	app.Settle()
	if appState.NotificationConfig.Get().ShowMessagePreview {
		t.Fatal("expected ShowMessagePreview to toggle off")
	}
	if appState.Store.LoadNotificationConfig().ShowMessagePreview {
		t.Fatal("expected ShowMessagePreview=false to be persisted")
	}

	// Clicking test notification button must not panic in headless environment.
	app.Press("btn-notification-test")
	app.Settle()
}
