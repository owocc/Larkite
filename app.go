// Command Larkite is a cross-platform Feishu/Lark client built with NSGo.
package main

import (
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views"
	"github.com/larkite/larkite/internal/views/components"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Root is the main window's root component.
func Root(cx *core.Scope) core.Node {
	cx.SetTitle("Larkite")
	cx.SetTheme(theme.New())
	app := state.NewAppState(cx)

	cx.Effect(func() {
		isDark := false
		switch app.ThemeMode.Get() {
		case services.ThemeDark:
			isDark = true
		case services.ThemeSystem:
			isDark = cx.Env().Dark()
		}
		switch app.ThemePreset.Get() {
		case "telegram-night", "telegram-tinted":
			isDark = true
		}
		fg := core.StatusBarDark
		if isDark {
			fg = core.StatusBarLight
		}
		cx.SetStatusBar(core.StatusBarSetting{
			Foreground: fg,
			Hidden:     core.ToggleOff,
			Immersive:  core.ToggleOff,
		})
	})

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
		StyleFunc: func() core.Style {
			bottomEnv := core.EnvSafeArea
			if cx.Env().KeyboardHeight() > 0 {
				bottomEnv = core.EnvKeyboard
			}
			return core.Style{
				Background: app.Theme.Background(),
				PaddingEnv: core.EnvEdges{
					Left:   core.EnvSafeArea,
					Right:  core.EnvSafeArea,
					Bottom: bottomEnv,
				},
			}
		},
		Children: []core.Node{
			core.Show{
				When: func() bool {
					return !app.IsLoggedIn() || app.IsAddingAccount.Get()
				},
				Then: func(cx *core.Scope) core.Node {
					return views.LoginView(cx, app)
				},
				Else: func(cx *core.Scope) core.Node {
					return views.MainView(cx, app)
				},
			},
			components.MediaPreviewOverlay(
				cx,
				app.Theme,
				app.LiquidGlassEnabled,
				app.SurfaceMaterial,
				app.ActiveMediaPreview.Get,
				app.CloseMediaPreview,
				func(item *models.MediaPreview) {
					app.DownloadPreviewItem(cx, item)
				},
			),
			ui.Toasts{Toaster: app.Toaster, Placement: ui.ToastTop},
		},
	}
}

// App initializes the multi-window NSGo application and opens the main window.
func App(app *core.Scope) {
	nsgo.SetMainView(app, Root)
}

func main() {
	nsgo.Run(
		App,
		nsgo.WindowSize(1024, 700),
		nsgo.WindowConstraints(core.WindowConstraints{
			MinWidth:  380,
			MinHeight: 550,
		}),
	)
}
