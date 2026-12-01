package appearance

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestAppearancePageControlsAndPreview(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(840)},
			Children: []core.Node{
				ui.ScrollView{
					Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
					Children: []core.Node{
						Page(cx, appState, nil),
					},
				},
			},
		}
	})

	if !app.Exists("appearance-theme-preview") {
		t.Fatalf("expected appearance-theme-preview to exist")
	}
	if app.Exists("switch-chat-show-avatar") {
		t.Fatalf("expected switch-chat-show-avatar to be removed")
	}

	// Bubble Mode switch controls message alignment and live preview
	if !appState.BubbleMode() {
		t.Fatalf("expected BubbleMode to default to true")
	}
	if got := appState.ChatMessageAlignment(); got != models.MessageAlignmentLeftRight {
		t.Fatalf("expected default ChatMessageAlignment to be left_right, got %q", got)
	}
	if !app.Exists("switch-chat-bubble-mode") {
		t.Fatalf("expected switch-chat-bubble-mode to exist")
	}

	outBubble := app.Find("preview-bubble-out-1")
	inBubble := app.Find("preview-bubble-in-1")
	if outBubble == nil || inBubble == nil {
		t.Fatalf("expected preview bubbles to exist")
	}
	if outBubble.Bounds().Origin.X <= inBubble.Bounds().Origin.X {
		t.Fatalf("expected outgoing preview bubble (%v) to be right of incoming (%v) in Bubble Mode",
			outBubble.Bounds().Origin.X, inBubble.Bounds().Origin.X)
	}

	app.Press("switch-chat-bubble-mode")
	app.Settle()
	if appState.BubbleMode() {
		t.Fatalf("expected BubbleMode to become false after pressing switch")
	}
	if got := appState.ChatMessageAlignment(); got != models.MessageAlignmentLeftOnly {
		t.Fatalf("expected ChatMessageAlignment to become left_only, got %q", got)
	}
	if got := appState.Store.LoadChatStyleConfig().MessageAlignment; got != models.MessageAlignmentLeftOnly {
		t.Fatalf("expected persisted MessageAlignment to be left_only, got %q", got)
	}
	outLeft := app.Find("preview-bubble-out-1")
	inLeft := app.Find("preview-bubble-in-1")
	if outLeft.Bounds().Origin.X > inLeft.Bounds().Origin.X {
		t.Fatalf("expected outgoing preview bubble (%v) to align left when Bubble Mode is off (incoming=%v)",
			outLeft.Bounds().Origin.X, inLeft.Bounds().Origin.X)
	}

	app.Press("switch-chat-bubble-mode")
	app.Settle()
	if !appState.BubbleMode() || appState.ChatMessageAlignment() != models.MessageAlignmentLeftRight {
		t.Fatalf("expected BubbleMode to return to true / left_right")
	}

	// Inset layout switch
	if appState.InsetLayout() {
		t.Fatalf("expected InsetLayout to default to false")
	}
	if !app.Exists("switch-layout-inset") {
		t.Fatalf("expected switch-layout-inset to exist")
	}
	app.Press("switch-layout-inset")
	app.Settle()
	if !appState.InsetLayout() {
		t.Fatalf("expected InsetLayout to become true after pressing switch")
	}
	if got := appState.Store.LoadChatStyleConfig().InsetLayout; !got {
		t.Fatalf("expected persisted InsetLayout to be true")
	}

	// Theme preset + primary accent color independence
	app.Press("btn-theme-preset-" + theme.PresetTGDay)
	app.Settle()
	if got := appState.ThemePreset.Get(); got != theme.PresetTGDay {
		t.Fatalf("expected ThemePreset=%q, got %q", theme.PresetTGDay, got)
	}

	app.Press("btn-accent-green")
	app.Settle()
	if got := appState.AccentColor.Get(); got != "#4b9e48" {
		t.Fatalf("expected AccentColor=#4b9e48, got %q", got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got != "#4b9e48" {
		t.Fatalf("expected active Theme.Accent()=#4b9e48, got %q", got)
	}
	if got := appState.Store.LoadAccentColor(); got != "#4b9e48" {
		t.Fatalf("expected persisted AccentColor=#4b9e48, got %q", got)
	}

	// Switching theme preset keeps custom primary color active
	app.Press("btn-theme-preset-" + theme.PresetTGNight)
	app.Settle()
	if got := appState.ThemePreset.Get(); got != theme.PresetTGNight {
		t.Fatalf("expected ThemePreset=%q, got %q", theme.PresetTGNight, got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got != "#4b9e48" {
		t.Fatalf("expected custom accent #4b9e48 to persist across theme preset switch, got %q", got)
	}

	// Resetting to theme default accent restores theme preset accent
	app.Press("btn-accent-default")
	app.Settle()
	if got := appState.AccentColor.Get(); got != "" {
		t.Fatalf("expected AccentColor to reset to empty, got %q", got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got == "#4b9e48" {
		t.Fatalf("expected Theme.Accent() to revert to theme default, still %q", got)
	}
}

func TestAppearanceMaterialSelectOptionsByPlatform(t *testing.T) {
	for _, tc := range []struct {
		name      string
		env       core.Environment
		wantGlass bool
	}{
		{name: "macOS includes Liquid Glass", env: core.Environment{OS: core.OSMacOS}, wantGlass: true},
		{name: "iOS includes Liquid Glass", env: core.Environment{OS: core.OSIOS}, wantGlass: true},
		{name: "Android only has Solid and Blur", env: core.Environment{OS: core.OSAndroid}, wantGlass: false},
		{name: "Windows only has Solid and Blur", env: core.Environment{OS: core.OSWindows}, wantGlass: false},
		{name: "Linux only has Solid and Blur", env: core.Environment{OS: core.OSLinux}, wantGlass: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var appState *state.AppState
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				appState = state.NewAppState(cx)
				return Page(cx, appState, func() {})
			}, nsgotest.Environment(tc.env))
			app.Resize(600, 800)
			app.Settle()

			sel := app.Find("select-appearance-material")
			if sel == nil {
				t.Fatalf("[%s] expected select-appearance-material to exist", tc.name)
			}
			app.Press("select-appearance-material")
			app.Settle()

			if app.Find("select-appearance-material-0") == nil {
				t.Fatalf("[%s] expected select-appearance-material-0 (多色) to be present", tc.name)
			}
			if app.Find("select-appearance-material-1") == nil {
				t.Fatalf("[%s] expected select-appearance-material-1 to be present", tc.name)
			}
			if len(app.QueryMounted("select-appearance-material-2")) != 0 {
				t.Fatalf("[%s] expected no third material option", tc.name)
			}

			app.Press("select-appearance-material-0")
			app.Settle()
			if got := appState.GeneralConfig.Get().Material; got != "solid" {
				t.Fatalf("[%s] expected Material=solid after selecting 多色, got %q", tc.name, got)
			}
			if got := appState.Store.LoadGeneralConfig().Material; got != "solid" {
				t.Fatalf("[%s] expected persisted Material=solid, got %q", tc.name, got)
			}

			wantSecond := models.MaterialBlur
			if tc.wantGlass {
				wantSecond = models.MaterialGlass
			}
			app.Press("select-appearance-material")
			app.Settle()
			app.Press("select-appearance-material-1")
			app.Settle()
			if got := appState.GeneralConfig.Get().Material; got != wantSecond {
				t.Fatalf("[%s] expected Material=%q after selecting option 1, got %q", tc.name, wantSecond, got)
			}
			if got := appState.Store.LoadGeneralConfig().Material; got != wantSecond {
				t.Fatalf("[%s] expected persisted Material=%q, got %q", tc.name, wantSecond, got)
			}
		})
	}
}

func TestAppearanceSidebarTabLabelsDefaultAndToggle(t *testing.T) {
	for _, tc := range []struct {
		name        string
		env         core.Environment
		wantDefault bool
	}{
		{name: "Android defaults to enabled", env: core.Environment{OS: core.OSAndroid}, wantDefault: true},
		{name: "macOS defaults to disabled", env: core.Environment{OS: core.OSMacOS}, wantDefault: false},
		{name: "Windows defaults to disabled", env: core.Environment{OS: core.OSWindows}, wantDefault: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var appState *state.AppState
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				appState = state.NewAppState(cx)
				return Page(cx, appState, func() {})
			}, nsgotest.Environment(tc.env))
			app.Resize(600, 800)
			app.Settle()

			if len(app.QueryMounted("switch-sidebar-tab-labels")) == 0 {
				t.Fatalf("[%s] expected switch-sidebar-tab-labels to be mounted", tc.name)
			}
			isAndroid := tc.env.OS == core.OSAndroid
			if got := appState.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid); got != tc.wantDefault {
				t.Fatalf("[%s] expected default EffectiveSidebarTabLabels=%v, got %v", tc.name, tc.wantDefault, got)
			}

			if isAndroid {
				appState.SetSidebarTabLabels(!tc.wantDefault)
			} else {
				app.Press("switch-sidebar-tab-labels")
			}
			app.Settle()
			if got := appState.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid); got != !tc.wantDefault {
				t.Fatalf("[%s] expected toggled EffectiveSidebarTabLabels=%v, got %v", tc.name, !tc.wantDefault, got)
			}
			if got := appState.Store.LoadChatStyleConfig().EffectiveSidebarTabLabels(isAndroid); got != !tc.wantDefault {
				t.Fatalf("[%s] expected persisted EffectiveSidebarTabLabels=%v, got %v", tc.name, !tc.wantDefault, got)
			}
		})
	}
}
