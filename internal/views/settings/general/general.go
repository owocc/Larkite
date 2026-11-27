package general

import (
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/larkite/larkite/internal/views/settings/powersaving"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Page renders the General Settings subpage with nested routes such as Power Saving.
func Page(cx *core.Scope, app *state.AppState, onOpenPowerSaving func()) core.Node {
	return core.View{
		TestID: "settings-general-page",
		Style:  core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "电池与节能",
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			core.View{
				Style: core.Style{
					CornerRadius: 16,
					Overflow:     core.Hidden,
				},
				StyleFunc: func() core.Style {
					return core.Style{
						Background: app.Theme.Inset(),
					}
				},
				Children: []core.Node{
					components.NavRow(cx, app, lucide.BatteryCharging, "电池与动画", func() string {
						return powersaving.Summary(app.PowerSavingConfig.Get())
					}, "nav-settings-power-saving", onOpenPowerSaving),
				},
			},
		},
	}
}
