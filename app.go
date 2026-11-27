// Command Larkite is a cross-platform Feishu/Lark client built with NSGo.
package main

import (
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

// Root is the application's root component.
func Root(cx *core.Scope) core.Node {
	cx.SetTitle("Larkite")
	app := state.NewAppState(cx)

	return core.Show{
		When: func() bool {
			return !app.IsLoggedIn() || app.IsAddingAccount.Get()
		},
		Then: func(cx *core.Scope) core.Node {
			return views.LoginView(cx, app)
		},
		Else: func(cx *core.Scope) core.Node {
			return views.MainView(cx, app)
		},
	}
}

func main() {
	nsgo.Run(Root)
}
