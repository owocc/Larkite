package components

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDownscaleImageFitSize(t *testing.T) {
	// Small image (200x150) inside 800x600 viewport must NOT be upscaled.
	small := DownscaleImageFitSize(200, 150, 800, 600)
	if small.Width != 200 || small.Height != 150 {
		t.Fatalf("small image upscaled: got %.1fx%.1f, want 200x150", small.Width, small.Height)
	}

	// Large landscape image (4000x2000) inside 800x600 viewport scales down to 800x400.
	large := DownscaleImageFitSize(4000, 2000, 800, 600)
	if large.Width != 800 || large.Height != 400 {
		t.Fatalf("large landscape image fit: got %.1fx%.1f, want 800x400", large.Width, large.Height)
	}

	// Tall portrait image (1000x3000) inside 800x600 viewport scales down to 200x600.
	tall := DownscaleImageFitSize(1000, 3000, 800, 600)
	if tall.Width != 200 || tall.Height != 600 {
		t.Fatalf("tall portrait image fit: got %.1fx%.1f, want 200x600", tall.Width, tall.Height)
	}
}

func TestMediaPreviewOverlayDesktopAndMobile(t *testing.T) {
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 1600, 900)))

	for _, tc := range []struct {
		name string
		w, h core.Points
		env  core.Environment
	}{
		{"desktop", 1024, 700, core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}},
		{"mobile", 390, 844, core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var active *core.Signal[*models.MediaPreview]
			downloaded := false

			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				active = core.NewSignal(cx, &models.MediaPreview{
					Kind:      models.PreviewKindImage,
					MessageID: "om_1",
					FileKey:   "img_1",
					FileName:  "photo.png",
					Data:      pngBuf.Bytes(),
				})
				return core.View{
					Style: core.Style{Width: core.Pt(tc.w), Height: core.Pt(tc.h)},
					Children: []core.Node{
						MediaPreviewOverlay(
							cx,
							theme.Of(cx),
							func() bool { return false },
							func() models.SurfaceMaterial { return models.MaterialSolid },
							active.Get,
							func() { active.Set(nil) },
							func(_ *models.MediaPreview) { downloaded = true },
						),
					},
				}
			}, nsgotest.Size(tc.w, tc.h), nsgotest.Environment(tc.env))

			if app.Find("media-preview-overlay") == nil {
				t.Fatal("expected media-preview-overlay to render")
			}
			img := app.Find("media-preview-image")
			if img == nil {
				t.Fatal("expected media-preview-image to render")
			}
			if b := img.Bounds(); b.Size.Width > tc.w || b.Size.Height > tc.h {
				t.Fatalf("image %.1fx%.1f exceeded viewport %.1fx%.1f", b.Size.Width, b.Size.Height, tc.w, tc.h)
			}

			// Switch to text file preview.
			active.Set(&models.MediaPreview{
				Kind:        models.PreviewKindText,
				MessageID:   "om_2",
				FileKey:     "fk_txt",
				FileName:    "notes.md",
				TextContent: "# Hello Larkite",
			})
			app.Settle()
			if app.Find("media-preview-text") == nil {
				t.Fatal("expected media-preview-text to render")
			}

			// Switch to unsupported format -> shows download button.
			active.Set(&models.MediaPreview{
				Kind:      models.PreviewKindUnsupported,
				MessageID: "om_3",
				FileKey:   "fk_zip",
				FileName:  "archive.zip",
			})
			app.Settle()
			if app.Find("media-preview-unsupported") == nil {
				t.Fatal("expected media-preview-unsupported to render")
			}
			app.Press("btn-media-preview-unsupported-download")
			if !downloaded {
				t.Fatal("expected download callback to fire for unsupported format")
			}

			// Close via top-right FloatingIconButton.
			app.Press("btn-media-preview-close")
			app.Settle()
			if active.Get() != nil {
				t.Fatal("expected ActiveMediaPreview to be cleared on close")
			}
		})
	}
}
