package views

import (
	"runtime"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func assertFloatingChatStyle(t *testing.T, app *nsgotest.App, mode string) {
	t.Helper()

	pane := app.Find("chat-pane")
	header := app.Find("chat-header")
	scroll := app.Find("chat-message-scroll")
	composer := app.Find("chat-composer")
	wallpaper := app.Find("chat-wallpaper-layer")
	msgLayer := app.Find("chat-message-layer")
	blurLayer := app.Find("chat-blur-layer")
	chromeLayer := app.Find("chat-chrome-layer")
	if pane == nil || header == nil || scroll == nil || composer == nil ||
		wallpaper == nil || msgLayer == nil || blurLayer == nil || chromeLayer == nil {
		t.Fatalf("expected chat views and layers to exist (pane=%v header=%v scroll=%v composer=%v wallpaper=%v msgLayer=%v blurLayer=%v chromeLayer=%v)",
			pane != nil, header != nil, scroll != nil, composer != nil,
			wallpaper != nil, msgLayer != nil, blurLayer != nil, chromeLayer != nil)
	}
	// Verify stacking order: wallpaper (1) < messages & blur (2) < chrome header/input (3).
	parent := chromeLayer.Parent
	idxOf := func(v *nsgotest.View) int {
		for i, c := range parent.Children {
			if c == v {
				return i
			}
		}
		return -1
	}
	if !(idxOf(wallpaper) < idxOf(msgLayer) && idxOf(msgLayer) < idxOf(blurLayer) && idxOf(blurLayer) < idxOf(chromeLayer)) {
		t.Fatalf("[%s] unexpected layer order: wallpaper=%d msgLayer=%d blurLayer=%d chromeLayer=%d",
			mode, idxOf(wallpaper), idxOf(msgLayer), idxOf(blurLayer), idxOf(chromeLayer))
	}

	// Header has no background and floats over the top of the pane.
	if header.Style.Background != 0 {
		t.Fatalf("[%s] expected chat-header to have no background, got %#08x", mode, uint32(header.Style.Background))
	}
	if header.Frame.Origin.Y != 8 {
		t.Fatalf("[%s] expected chat-header Origin.Y (%v) to float at top (8)", mode, header.Frame.Origin.Y)
	}

	// Header pills have backdrop blur, full-pill corners, and macOS-only Liquid Glass.
	for _, id := range []string{"chat-header-title", "chat-header-actions"} {
		pill := app.Find(id)
		if pill == nil {
			t.Fatalf("[%s] expected %s to exist", mode, id)
		}
		if pill.Style.Effects == nil || len(pill.Style.Effects.BackdropFilters) == 0 {
			t.Fatalf("[%s] expected %s to have backdrop blur filter", mode, id)
		}
		wantGlass := core.GlassNone
		if runtime.GOOS == "darwin" {
			wantGlass = core.GlassRegular
		}
		if pill.Style.Glass != wantGlass {
			t.Fatalf("[%s] expected %s Glass = %v on %s, got %v", mode, id, wantGlass, runtime.GOOS, pill.Style.Glass)
		}
		if pill.Style.CornerRadius < 999 {
			t.Fatalf("[%s] expected %s to be full pill (CornerRadius >= 999), got %v", mode, id, pill.Style.CornerRadius)
		}
	}

	// Message scroll list spans the full height of the window/pane.
	if scroll.Frame.Size.Height != pane.Frame.Size.Height || pane.Frame.Size.Height != 640 {
		t.Fatalf("[%s] expected chat-message-scroll height (%v) and pane height (%v) to match window height (640)",
			mode, scroll.Frame.Size.Height, pane.Frame.Size.Height)
	}

	// Progressive blur overlays span 100% of the window width (900) with no background color.
	for _, blurID := range []string{"chat-top-progressive-blur", "chat-bottom-progressive-blur"} {
		blurView := app.Find(blurID)
		if blurView == nil {
			t.Fatalf("[%s] expected %s to exist", mode, blurID)
		}
		if blurView.Frame.Size.Width != 900 || blurView.Frame.Origin.X != 0 {
			t.Fatalf("[%s] expected %s to span full window width (X=0, Width=900), got X=%v Width=%v",
				mode, blurID, blurView.Frame.Origin.X, blurView.Frame.Size.Width)
		}
		if blurView.Style.Background != 0 {
			t.Fatalf("[%s] expected %s to have no background color, got %#08x", mode, blurID, uint32(blurView.Style.Background))
		}
		if blurView.Style.Effects == nil || len(blurView.Style.Effects.BackdropFilters) == 0 || blurView.Style.Effects.Mask == nil {
			t.Fatalf("[%s] expected %s to have BackdropFilters and gradient Mask for progressive blur", mode, blurID)
		}
	}

	// Composer floats over the bottom of the scroll list as a full pill.
	composerY := composer.Frame.Origin.Y
	if composer.Parent != nil && composer.Parent != chromeLayer {
		composerY += composer.Parent.Frame.Origin.Y
	}
	if composerY+composer.Frame.Size.Height > scroll.Frame.Size.Height {
		t.Fatalf("[%s] expected floating composer (bottom=%v) to sit inside scroll height (%v)",
			mode, composerY+composer.Frame.Size.Height, scroll.Frame.Size.Height)
	}
	if composerY < scroll.Frame.Size.Height-120 {
		t.Fatalf("[%s] expected floating composer near bottom of chat, got Y=%v", mode, composerY)
	}
	if composer.Style.CornerRadius < 999 {
		t.Fatalf("[%s] expected floating composer to be full pill (CornerRadius >= 999), got %v", mode, composer.Style.CornerRadius)
	}
	if runtime.GOOS == "darwin" {
		if composer.Style.Glass != core.GlassRegular {
			t.Fatalf("[%s] expected floating composer Glass = GlassRegular on darwin, got %v", mode, composer.Style.Glass)
		}
		if composer.Style.Background != 0 {
			t.Fatalf("[%s] expected floating composer to have no background overlay on darwin, got %#08x", mode, uint32(composer.Style.Background))
		}
	} else if composer.Style.Background == 0 {
		t.Fatalf("[%s] expected floating composer to have fallback background color on %s", mode, runtime.GOOS)
	}
}

func TestWorkspaceFloatingStyleInInsetAndPlainModes(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetInsetLayout(true)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_test_inset",
			Name:     "NSGo",
			ChatMode: "group",
		})
		appState.Messages.Set([]models.MessageItem{
			{
				MessageID: "om_1",
				MsgType:   "text",
				Body:      &models.MessageBody{Content: `{"text":"Hello inset"}`},
			},
		})
		return MainView(cx, appState)
	})
	app.Resize(900, 640)
	app.Settle()

	assertFloatingChatStyle(t, app, "inset")
	if insetSidebar := app.Find("inset-sidebar-card"); insetSidebar == nil || insetSidebar.Style.CornerRadius != 14 {
		t.Fatalf("expected inset-sidebar-card with CornerRadius 14")
	}

	// Switching to plain (non-inset) mode keeps the same floating chat style & full-width progressive blur.
	appState.SetInsetLayout(false)
	app.Settle()

	assertFloatingChatStyle(t, app, "plain")
	if plainSidebar := app.Find("plain-sidebar-card"); plainSidebar == nil || plainSidebar.Style.CornerRadius != 0 {
		t.Fatalf("expected plain-sidebar-card with CornerRadius 0")
	}
}
