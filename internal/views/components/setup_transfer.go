package components

import (
	"math"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"rsc.io/qr"
)

// IsMobileScanSupported reports whether camera QR scanning should be offered.
// Only mobile platforms (Android/iOS) with an available scanner expose scan-to-import;
// desktop platforms restrict import to text/URL input.
func IsMobileScanSupported(cx *core.Scope) bool {
	if cx == nil {
		return false
	}
	env := cx.Env()
	os := env.OS()
	return (os == core.OSAndroid || os == core.OSIOS) && env.CanScanCode()
}

// QRCodeView renders text as a crisp QR code on a white quiet-zone canvas.
func QRCodeView(text string, size core.Points) core.Node {
	if size <= 0 {
		size = 180
	}
	return core.Canvas{
		TestID: "setup-share-qr",
		Style: core.Style{
			Width:        core.Pt(size),
			Height:       core.Pt(size),
			CornerRadius: 10,
		},
		Draw: func(d *core.Drawing, canvasSize core.Size) {
			w := float32(canvasSize.Width)
			h := float32(canvasSize.Height)
			d.SetFillColor(core.RGB(0xffffff))
			d.FillRect(0, 0, w, h)

			code, err := qr.Encode(text, qr.M)
			if err != nil || code == nil || code.Size <= 0 {
				return
			}

			const quiet = 2
			total := code.Size + quiet*2
			side := float32(math.Min(float64(w), float64(h)))
			cell := side / float32(total)
			offsetX := (w - side) / 2
			offsetY := (h - side) / 2

			d.SetFillColor(core.RGB(0x111827))
			for y := 0; y < code.Size; y++ {
				for x := 0; x < code.Size; x++ {
					if code.Black(x, y) {
						px := offsetX + float32(x+quiet)*cell
						py := offsetY + float32(y+quiet)*cell
						d.FillRect(px, py, cell+0.35, cell+0.35)
					}
				}
			}
		},
	}
}

// CredentialTransferProps configures the import/share toolbar for setup and credential forms.
type CredentialTransferProps struct {
	Payload  func() models.SetupSharePayload
	OnImport func(models.SetupSharePayload)
	OnNotify func(title, message string, kind ui.ToastType)
}

// CredentialTransferBar renders import (scan on mobile, URL/JSON paste everywhere) and
// share (QR code + URL everywhere) controls for App ID / App Secret setup.
func CredentialTransferBar(cx *core.Scope, props CredentialTransferProps) core.Node {
	colors := ui.ColorsOf(cx)
	importOpen := core.NewSignal(cx, false)
	shareOpen := core.NewSignal(cx, false)
	importText := core.NewSignal(cx, "")
	importErr := core.NewSignal(cx, "")
	shareURL := core.NewSignal(cx, "")

	notify := func(title, msg string, kind ui.ToastType) {
		if props.OnNotify != nil {
			props.OnNotify(title, msg, kind)
		}
	}

	applyRawImport := func(raw string) bool {
		parsed, err := models.ParseSetupImport(raw)
		if err != nil {
			importErr.Set(err.Error())
			return false
		}
		importErr.Set("")
		if props.OnImport != nil {
			props.OnImport(parsed)
		}
		return true
	}

	hasShareableCreds := func() bool {
		if props.Payload == nil {
			return false
		}
		p := props.Payload()
		return p.AppID != "" && p.AppSecret != ""
	}

	return core.View{
		Style: core.Style{Gap: 6},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap, Gap: 8},
				Children: []core.Node{
					core.Show{
						When: func() bool { return IsMobileScanSupported(cx) },
						Then: func(cx *core.Scope) core.Node {
							return ui.Button{
								Text:    "扫码导入",
								Icon:    lucide.ScanLine,
								Variant: ui.ButtonSecondary,
								Size:    ui.SizeSmall,
								TestID:  "btn-scan-setup",
								OnPress: func() {
									cx.ScanCode(core.ScanOptions{Kinds: []core.CodeKind{core.CodeQR}}, func(code *core.ScannedCode, err error) {
										if err != nil {
											notify("扫码失败", err.Error(), ui.ToastError)
											return
										}
										if code == nil || code.Text == "" {
											return
										}
										if applyRawImport(code.Text) {
											notify("导入成功", "已通过二维码导入应用配置", ui.ToastSuccess)
										} else {
											notify("二维码无效", importErr.Get(), ui.ToastError)
										}
									})
								},
							}
						},
					},
					ui.Button{
						Text:    "导入配置",
						Icon:    lucide.Download,
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						TestID:  "btn-import-setup",
						OnPress: func() {
							importErr.Set("")
							importOpen.Set(true)
						},
					},
					ui.Button{
						Text:     "分享配置",
						Icon:     lucide.QrCode,
						Variant:  ui.ButtonGhost,
						Size:     ui.SizeSmall,
						Disabled: func() bool { return !hasShareableCreds() },
						TestID:   "btn-share-setup",
						OnPress: func() {
							if props.Payload == nil {
								return
							}
							p := props.Payload()
							if p.AppID == "" || p.AppSecret == "" {
								notify("无法分享", "请先填写 App ID 和 App Secret", ui.ToastWarning)
								return
							}
							shareURL.Set(models.EncodeSetupURL(p))
							shareOpen.Set(true)
						},
					},
				},
			},

			// Import URL / JSON Dialog
			ui.Dialog{
				Open:         importOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { importOpen.Set(open) },
				Title:        "导入应用配置",
				Description:  "粘贴 larkite://setup?... 分享链接或包含 app_id / app_secret 的 JSON",
				Children: []core.Node{
					core.View{
						Style: core.Style{Gap: 8},
						Children: []core.Node{
							ui.Input{
								Value:       importText.Get,
								OnChange:    importText.Set,
								Placeholder: "larkite://setup?brand=feishu&app_id=cli_...&app_secret=...",
								TestID:      "input-import-setup",
								Style:       core.Style{Width: core.Pct(100)},
							},
							core.Show{
								When: func() bool { return importErr.Get() != "" },
								Then: func(cx *core.Scope) core.Node {
									return core.Text{
										ContentFunc: importErr.Get,
										Style:       core.Style{FontSize: 12, Color: colors.Danger()},
									}
								},
							},
						},
					},
				},
				Footer: []core.Node{
					ui.Button{
						Text:    "取消",
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: func() { importOpen.Set(false) },
					},
					ui.Button{
						Text:    "确认导入",
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						TestID:  "btn-confirm-import-setup",
						OnPress: func() {
							if applyRawImport(importText.Get()) {
								importText.Set("")
								importOpen.Set(false)
								notify("导入成功", "已填充应用配置", ui.ToastSuccess)
							}
						},
					},
				},
			},

			// Share QR & URL Dialog
			ui.Dialog{
				Open:         shareOpen.Get,
				OnOpenChange: func(open bool, _ base.Reason) { shareOpen.Set(open) },
				Title:        "分享应用配置",
				Description:  "使用移动端扫描二维码，或复制下方配置链接快速导入",
				Children: []core.Node{
					core.View{
						Style: core.Style{AlignItems: core.AlignCenter, Gap: 12},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								return QRCodeView(shareURL.Get(), 200)
							}),
							ui.Input{
								Value:    shareURL.Get,
								Readonly: true,
								TestID:   "input-share-setup-url",
								Style:    core.Style{Width: core.Pct(100)},
							},
							core.Text{
								Content: "提示：链接与二维码包含 App Secret，请仅在可信设备间分享。",
								Style:   core.Style{FontSize: 11, Color: colors.Muted(), TextAlign: core.TextAlignCenter},
							},
						},
					},
				},
				Footer: []core.Node{
					ui.Button{
						Text:    "关闭",
						Variant: ui.ButtonSecondary,
						Size:    ui.SizeSmall,
						OnPress: func() { shareOpen.Set(false) },
					},
					ui.Button{
						Text:    "复制分享链接",
						Icon:    lucide.Copy,
						Variant: ui.ButtonPrimary,
						Size:    ui.SizeSmall,
						TestID:  "btn-copy-share-url",
						OnPress: func() {
							cx.SetClipboard(shareURL.Get())
							notify("已复制", "配置分享链接已复制到剪贴板", ui.ToastSuccess)
						},
					},
				},
			},
		},
	}
}
