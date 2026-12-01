package state

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"

	_ "golang.org/x/image/webp"
)

const (
	blurMaxDimension = 320
	blurBoxRadius    = 10
	blurBoxPasses    = 3
)

// preblurImageToPNG decodes a raster image, downscales it to at most 320px on
// its longest side, applies a fast 3-pass separable box blur in premultiplied
// RGBA space, and encodes the result as PNG bytes for zero-cost frame rendering.
func preblurImageToPNG(srcBytes []byte) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(srcBytes))
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	if sw <= 0 || sh <= 0 {
		return srcBytes, nil
	}

	dw, dh := sw, sh
	if sw > blurMaxDimension || sh > blurMaxDimension {
		if sw >= sh {
			dw = blurMaxDimension
			dh = max(1, sh*blurMaxDimension/sw)
		} else {
			dh = blurMaxDimension
			dw = max(1, sw*blurMaxDimension/sh)
		}
	}

	rgba := downscaleToRGBA(src, dw, dh)
	tmp := image.NewRGBA(rgba.Bounds())
	for range blurBoxPasses {
		boxBlurH(rgba, tmp, blurBoxRadius)
		boxBlurV(tmp, rgba, blurBoxRadius)
	}

	var out bytes.Buffer
	if err := png.Encode(&out, rgba); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func downscaleToRGBA(src image.Image, dw, dh int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == dw && sh == dh {
		draw.Draw(dst, dst.Bounds(), src, sb.Min, draw.Src)
		return dst
	}

	for y := range dh {
		sy := sb.Min.Y + y*sh/dh
		for x := range dw {
			sx := sb.Min.X + x*sw/dw
			r, g, b, a := src.At(sx, sy).RGBA()
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			})
		}
	}
	return dst
}

func boxBlurH(src, dst *image.RGBA, radius int) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	win := 2*radius + 1

	for y := range h {
		var sr, sg, sb, sa int
		rowOff := y * src.Stride
		for i := -radius; i <= radius; i++ {
			cx := min(max(i, 0), w-1)
			off := rowOff + cx*4
			sr += int(src.Pix[off+0])
			sg += int(src.Pix[off+1])
			sb += int(src.Pix[off+2])
			sa += int(src.Pix[off+3])
		}
		for x := range w {
			doff := y*dst.Stride + x*4
			dst.Pix[doff+0] = uint8(sr / win)
			dst.Pix[doff+1] = uint8(sg / win)
			dst.Pix[doff+2] = uint8(sb / win)
			dst.Pix[doff+3] = uint8(sa / win)

			leftX := max(x-radius, 0)
			rightX := min(x+radius+1, w-1)
			lOff := rowOff + leftX*4
			rOff := rowOff + rightX*4
			sr += int(src.Pix[rOff+0]) - int(src.Pix[lOff+0])
			sg += int(src.Pix[rOff+1]) - int(src.Pix[lOff+1])
			sb += int(src.Pix[rOff+2]) - int(src.Pix[lOff+2])
			sa += int(src.Pix[rOff+3]) - int(src.Pix[lOff+3])
		}
	}
}

func boxBlurV(src, dst *image.RGBA, radius int) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	win := 2*radius + 1

	for x := range w {
		var sr, sg, sb, sa int
		colOff := x * 4
		for i := -radius; i <= radius; i++ {
			cy := min(max(i, 0), h-1)
			off := cy*src.Stride + colOff
			sr += int(src.Pix[off+0])
			sg += int(src.Pix[off+1])
			sb += int(src.Pix[off+2])
			sa += int(src.Pix[off+3])
		}
		for y := range h {
			doff := y*dst.Stride + colOff
			dst.Pix[doff+0] = uint8(sr / win)
			dst.Pix[doff+1] = uint8(sg / win)
			dst.Pix[doff+2] = uint8(sb / win)
			dst.Pix[doff+3] = uint8(sa / win)

			topY := max(y-radius, 0)
			botY := min(y+radius+1, h-1)
			tOff := topY*src.Stride + colOff
			bOff := botY*src.Stride + colOff
			sr += int(src.Pix[bOff+0]) - int(src.Pix[tOff+0])
			sg += int(src.Pix[bOff+1]) - int(src.Pix[tOff+1])
			sb += int(src.Pix[bOff+2]) - int(src.Pix[tOff+2])
			sa += int(src.Pix[bOff+3]) - int(src.Pix[tOff+3])
		}
	}
}
