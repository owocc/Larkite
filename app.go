// Command Larkite is a cross-platform Feishu/Lark client built with NSGo.
package main

import (
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/larkite/larkite/internal/views"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Root is the main window's root component.
func Root(cx *core.Scope) core.Node {
	cx.SetTitle("Larkite")
	cx.SetTheme(theme.New())
	app := state.NewAppState(cx)

	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1},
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
