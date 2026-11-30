package components

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCredentialTransferBarDesktopVsMobile(t *testing.T) {
	renderBar := func(cx *core.Scope) core.Node {
		return CredentialTransferBar(cx, CredentialTransferProps{
			Payload: func() models.SetupSharePayload {
				return models.SetupSharePayload{
					Brand:     models.BrandFeishu,
					AppID:     "cli_test123",
					AppSecret: "sec_test456",
				}
			},
		})
	}

	// Desktop: scan button must NOT be shown, import & share buttons must be shown.
	desk := nsgotest.Start(t, renderBar, nsgotest.Environment(core.Environment{
		OS:       core.OSMacOS,
		Idiom:    core.IdiomDesktop,
		ScanCode: true,
	}))
	desk.Find("id:btn-import-setup")
	desk.Find("id:btn-share-setup")
	if desk.Query("id:btn-scan-setup") != nil {
		t.Fatalf("desktop should not show btn-scan-setup")
	}

	// Share dialog on desktop shows QR code and URL.
	desk.Press("id:btn-share-setup")
	desk.Find("id:setup-share-qr")
	desk.Find("id:input-share-setup-url")
	desk.Find("id:btn-copy-share-url")

	// Mobile with scanner: scan button MUST be shown.
	mob := nsgotest.Start(t, renderBar, nsgotest.Environment(core.Environment{
		OS:       core.OSAndroid,
		Idiom:    core.IdiomPhone,
		ScanCode: true,
	}))
	mob.Find("id:btn-scan-setup")
	mob.Find("id:btn-import-setup")
	mob.Find("id:btn-share-setup")
}
