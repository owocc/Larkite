package credentials

import (
	"strings"

	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/settings/components"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Summary returns a masked summary of the configured AppID for the root settings row.
func Summary(appID string) string {
	id := strings.TrimSpace(appID)
	if id == "" {
		return "未配置"
	}
	if len(id) <= 8 {
		return id
	}
	return id[:6] + "..." + id[len(id)-3:]
}

// Page renders the Feishu App Credentials settings subpage.
func Page(cx *core.Scope, app *state.AppState) core.Node {
	cfg := app.Config.Get()

	draftAppID := core.NewSignal(cx, cfg.AppID)
	draftSecret := core.NewSignal(cx, cfg.AppSecret)
	draftRedirect := core.NewSignal(cx, cfg.RedirectURI)

	return core.View{
		Style: core.Style{Padding: core.All(18), Gap: 12},
		Children: []core.Node{
			core.Text{
				Content:   "配置飞书开放平台自建应用凭证与 OAuth 回调地址",
				Style:     core.Style{FontSize: 12},
				StyleFunc: func() core.Style { return core.Style{Color: app.Theme.Muted()} },
			},
			components.LabeledField(cx, app, "App ID", "cli_xxxxxxxxxx", false, draftAppID),
			components.LabeledField(cx, app, "App Secret", "应用密钥", true, draftSecret),
			components.LabeledField(cx, app, "Redirect URI", "http://127.0.0.1:8989/callback", false, draftRedirect),
			core.View{
				Style: core.Style{Direction: core.Row, JustifyContent: core.JustifyEnd, Gap: 8, Padding: core.Edges{Top: 6}},
				Children: []core.Node{
					ui.Button{
						Text:    "复制回调地址",
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: func() {
							cx.SetClipboard(draftRedirect.Get())
							app.Notify("已复制", draftRedirect.Get(), ui.ToastSuccess)
						},
					},
					ui.Button{
						Text:    "保存凭证",
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						OnPress: func() {
							next := app.Config.Get()
							next.AppID = strings.TrimSpace(draftAppID.Get())
							next.AppSecret = strings.TrimSpace(draftSecret.Get())
							next.RedirectURI = strings.TrimSpace(draftRedirect.Get())
							app.SaveConfig(next)
							app.Notify("已保存", "应用凭证配置已更新", ui.ToastSuccess)
						},
					},
				},
			},
		},
	}
}
