package components

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	_ "golang.org/x/image/webp"
)

// DownscaleImageFitSize computes a display size that scales down images larger than
// (availW, availH) while keeping smaller images at their natural size (never upscaling).
func DownscaleImageFitSize(natW, natH, availW, availH core.Points) core.Size {
	if availW <= 0 {
		availW = 320
	}
	if availH <= 0 {
		availH = 320
	}
	if natW <= 0 || natH <= 0 {
		return core.Size{Width: min(availW, 480), Height: min(availH, 360)}
	}
	scale := float32(1)
	if wScale := float32(availW / natW); wScale < scale {
		scale = wScale
	}
	if hScale := float32(availH / natH); hScale < scale {
		scale = hScale
	}
	if scale <= 0 {
		scale = 1
	}
	return core.Size{
		Width:  core.Points(float32(natW) * scale),
		Height: core.Points(float32(natH) * scale),
	}
}

func decodeImageDimensions(data []byte) core.Size {
	if len(data) == 0 {
		return core.Size{}
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return core.Size{}
	}
	return core.Size{Width: core.Points(cfg.Width), Height: core.Points(cfg.Height)}
}

// MediaPreviewOverlay renders a minimalist, full-window (desktop) and safe-area-adapted (mobile)
// media preview overlay with an 80% black backdrop, top-right close button, downscale-fit image
// rendering, in-app video playback, text file preview, and download fallback for unsupported formats.
func MediaPreviewOverlay(
	cx *core.Scope,
	t theme.Colors,
	glass func() bool,
	material func() models.SurfaceMaterial,
	preview func() *models.MediaPreview,
	onClose func(),
	onDownload func(*models.MediaPreview),
) core.Node {
	resolvedSize := core.NewSignal(cx, core.Size{})
	videoErr := core.NewSignal(cx, "")
	lastKey := ""

	cx.OnKey("escape", func() {
		if preview() != nil && onClose != nil {
			onClose()
		}
	})

	return core.Show{
		When: func() bool { return preview() != nil },
		Then: func(cx *core.Scope) core.Node {
			return core.View{
				TestID:  "media-preview-overlay",
				NoFocus: true,
				OnPress: func(core.PressEvent) {
					if onClose != nil {
						onClose()
					}
				},
				Style: core.Style{
					Position:       core.Absolute,
					Top:            core.Pt(0),
					Right:          core.Pt(0),
					Bottom:         core.Pt(0),
					Left:           core.Pt(0),
					ZIndex:         900,
					Background:     core.RGBA(0x000000, 0.80),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						item := preview()
						if item == nil {
							return nil
						}
						key := item.MessageID + ":" + item.FileKey + ":" + item.LocalPath
						if key != lastKey {
							lastKey = key
							resolvedSize.Set(core.Size{})
							videoErr.Set("")
						}

						env := cx.Env()
						win := env.Window()
						safe := env.SafeArea()
						isMobile := env.Idiom() == core.IdiomPhone || (win.Width > 0 && win.Width < 650)

						topOffset := max(core.Points(16), safe.Top+10)
						bottomOffset := max(core.Points(20), safe.Bottom+12)
						sidePad := core.Points(48)
						vertPad := core.Points(64)
						if isMobile {
							sidePad = 14
							vertPad = topOffset + 48
						}

						winW := win.Width
						if winW <= 0 {
							winW = 900
						}
						winH := win.Height
						if winH <= 0 {
							winH = 680
						}
						availW := max(core.Points(200), winW-sidePad*2)
						availH := max(core.Points(200), winH-vertPad-bottomOffset)

						var body core.Node
						switch {
						case item.Loading:
							body = core.View{
								TestID: "media-preview-loading",
								Style: core.Style{
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									Gap:            10,
									Padding:        core.All(24),
									CornerRadius:   14,
									Background:     core.RGBA(0x18181b, 0.72),
								},
								Children: []core.Node{
									ui.Spinner{Label: "正在加载预览"},
									core.Text{
										Content: "正在加载...",
										Style:   core.Style{FontSize: 13, Color: core.RGBA(0xffffff, 0.85)},
									},
								},
							}

						case item.Error != "":
							body = unsupportedPreviewCard(item.FileName, "加载失败："+item.Error, onDownload != nil, func() {
								if onDownload != nil {
									onDownload(item)
								}
							})

						case item.Kind == models.PreviewKindImage && len(item.Data) > 0:
							nat := decodeImageDimensions(item.Data)
							if nat.Width <= 0 || nat.Height <= 0 {
								nat = resolvedSize.Get()
							}
							fit := DownscaleImageFitSize(nat.Width, nat.Height, availW, availH)
							body = core.View{
								NoFocus: true,
								OnPress: func(core.PressEvent) {}, // Prevent backdrop close when tapping image
								Style: core.Style{
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
									CornerRadius:   6,
									Overflow:       core.Hidden,
								},
								Children: []core.Node{
									core.Image{
										TestID:     "media-preview-image",
										Source:     core.ImageSource{Data: item.Data, Size: nat},
										ResizeMode: core.Contain,
										Style: core.Style{
											Width:        core.Pt(fit.Width),
											Height:       core.Pt(fit.Height),
											CornerRadius: 6,
										},
										OnLoad: func(pixels core.Size) {
											if pixels.Width > 0 && pixels.Height > 0 && resolvedSize.Get() != pixels {
												resolvedSize.Set(pixels)
											}
										},
									},
								},
							}

						case item.Kind == models.PreviewKindVideo && item.LocalPath != "":
							vidW := availW
							if !isMobile && vidW > 960 {
								vidW = 960
							}
							vidH := min(availH, vidW*9/16)
							if isMobile {
								vidH = min(availH, winH*0.62)
							}
							if vidH < 220 {
								vidH = min(availH, 240)
							}
							body = core.View{
								NoFocus: true,
								OnPress: func(core.PressEvent) {},
								Style: core.Style{
									Width:        core.Pt(vidW),
									Gap:          10,
									AlignItems:   core.AlignCenter,
									CornerRadius: 10,
								},
								Children: []core.Node{
									core.Video{
										TestID:           "media-preview-video",
										Source:           item.LocalPath,
										Controls:         true,
										ResizeMode:       core.Contain,
										PictureInPicture: true,
										Paused:           false,
										Style: core.Style{
											Width:        core.Pt(vidW),
											Height:       core.Pt(vidH),
											CornerRadius: 10,
											Background:   core.RGB(0x000000),
										},
										OnError: func(err error) {
											if err != nil {
												videoErr.Set(err.Error())
											}
										},
									},
									core.Show{
										When: func() bool { return videoErr.Get() != "" },
										Then: func(cx *core.Scope) core.Node {
											return unsupportedPreviewCard(item.FileName, "视频解码失败："+videoErr.Get(), onDownload != nil, func() {
												if onDownload != nil {
													onDownload(item)
												}
											})
										},
									},
								},
							}

						case item.Kind == models.PreviewKindText:
							cardW := min(availW, 760)
							cardH := min(availH, 580)
							if isMobile {
								cardH = availH
							}
							body = core.View{
								TestID:  "media-preview-text",
								NoFocus: true,
								OnPress: func(core.PressEvent) {},
								Style: core.Style{
									Width:        core.Pt(cardW),
									Height:       core.Pt(cardH),
									CornerRadius: 14,
									Background:   core.RGBA(0x18181b, 0.92),
									BorderWidth:  1,
									BorderColor:  core.RGBA(0xffffff, 0.12),
									Overflow:     core.Hidden,
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Padding:     core.Symmetric(10, 16),
											Borders:     core.Edges{Bottom: 1},
											BorderColor: core.RGBA(0xffffff, 0.10),
										},
										Children: []core.Node{
											core.Text{
												Content:       item.FileName,
												MaxLines:      1,
												EllipsizeMode: core.EllipsizeTail,
												Style:         core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold, Color: core.RGB(0xffffff)},
											},
										},
									},
									ui.ScrollView{
										Style:        core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)},
										ContentStyle: core.Style{Padding: core.All(16)},
										Children: []core.Node{
											core.Text{
												Content:    item.TextContent,
												Selectable: core.SelectableOn,
												Style:      core.Style{FontFamily: ui.Mono, FontSize: 12, LineHeight: 18, Color: core.RGBA(0xffffff, 0.90)},
											},
										},
									},
								},
							}

						default:
							body = unsupportedPreviewCard(item.FileName, "暂不支持在应用内预览此文件格式", onDownload != nil, func() {
								if onDownload != nil {
									onDownload(item)
								}
							})
						}

						var topRightBtns []core.Node
						if onDownload != nil && !item.Loading && item.Kind != models.PreviewKindUnsupported {
							topRightBtns = append(topRightBtns, FloatingIconButton{
								Theme:    t,
								Glass:    glass,
								Material: material,
								Icon:     lucide.Download,
								Label:    "下载",
								TestID:   "btn-media-preview-download",
								OnPress:  func() { onDownload(item) },
							})
						}
						topRightBtns = append(topRightBtns, FloatingIconButton{
							Theme:    t,
							Glass:    glass,
							Material: material,
							Icon:     lucide.X,
							Label:    "关闭预览",
							TestID:   "btn-media-preview-close",
							OnPress: func() {
								if onClose != nil {
									onClose()
								}
							},
						})

						return core.View{
							Style: core.Style{
								Width:          core.Pct(100),
								Height:         core.Pct(100),
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Padding:        core.Edges{Top: vertPad, Bottom: bottomOffset, Left: sidePad, Right: sidePad},
								Position:       core.Relative,
							},
							Children: []core.Node{
								body,
								core.View{
									Style: core.Style{
										Position:  core.Absolute,
										Top:       core.Pt(topOffset),
										Right:     core.Pt(16),
										Direction: core.Row,
										Gap:       8,
										ZIndex:    10,
									},
									Children: topRightBtns,
								},
							},
						}
					}),
				},
			}
		},
	}
}

func unsupportedPreviewCard(fileName, subtitle string, canDownload bool, onDownload func()) core.Node {
	if fileName == "" {
		fileName = "未知文件"
	}
	children := []core.Node{
		core.View{
			Style: core.Style{
				Width:          core.Pt(56),
				Height:         core.Pt(56),
				CornerRadius:   16,
				Background:     core.RGBA(0xffffff, 0.10),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			Children: []core.Node{
				core.Icon{
					SVG:   lucide.FileText(),
					Style: core.Style{FontSize: 26, Color: core.RGB(0xffffff)},
				},
			},
		},
		core.Text{
			Content:       fileName,
			MaxLines:      2,
			EllipsizeMode: core.EllipsizeTail,
			Style:         core.Style{FontSize: 15, FontWeight: core.FontWeightSemibold, Color: core.RGB(0xffffff), TextAlign: core.TextAlignCenter},
		},
		core.Text{
			Content: subtitle,
			Style:   core.Style{FontSize: 12, Color: core.RGBA(0xffffff, 0.68), TextAlign: core.TextAlignCenter},
		},
	}
	if canDownload {
		children = append(children, ui.Button{
			Text:    "下载文件",
			Icon:    lucide.Download,
			Variant: ui.ButtonPrimary,
			Size:    ui.SizeDefault,
			TestID:  "btn-media-preview-unsupported-download",
			OnPress: onDownload,
		})
	}
	return core.View{
		TestID:  "media-preview-unsupported",
		NoFocus: true,
		OnPress: func(core.PressEvent) {},
		Style: core.Style{
			Width:          core.Pt(300),
			MaxWidth:       core.Pct(90),
			Padding:        core.Symmetric(28, 24),
			CornerRadius:   18,
			Background:     core.RGBA(0x18181b, 0.92),
			BorderWidth:    1,
			BorderColor:    core.RGBA(0xffffff, 0.12),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            12,
		},
		Children: children,
	}
}
