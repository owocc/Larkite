package components

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

// BubbleClusterPosition describes a message bubble's position within a consecutive
// sender cluster, controlling corner rounding and tail visibility.
type BubbleClusterPosition uint8

const (
	BubbleSingle BubbleClusterPosition = iota
	BubbleFirst
	BubbleMiddle
	BubbleLast
)

// HasTail reports whether a bubble at this cluster position renders a speech tail.
func (p BubbleClusterPosition) HasTail() bool {
	return p == BubbleSingle || p == BubbleLast
}

// IsFirstInGroup reports whether this bubble starts a new sender cluster.
func (p BubbleClusterPosition) IsFirstInGroup() bool {
	return p == BubbleSingle || p == BubbleFirst
}

const (
	BubbleTailWidth   float32 = 6
	BubbleTailHeight  float32 = 6
	BubbleLargeRadius float32 = 14
	BubbleSmallRadius float32 = 5
)

// BubbleContentPadding returns inner content padding with extra room on the tail side.
func BubbleContentPadding(tailOnRight bool, v, h core.Points) core.Edges {
	if tailOnRight {
		return core.Edges{Top: v, Bottom: v, Left: h, Right: h + core.Points(BubbleTailWidth)}
	}
	return core.Edges{Top: v, Bottom: v, Left: h + core.Points(BubbleTailWidth), Right: h}
}

// DrawChatBubble renders a Telegram-style speech bubble with adaptive corner radii
// and an optional bottom-corner tail on either the right or left side.
func DrawChatBubble(
	d *core.Drawing,
	size core.Size,
	tailOnRight bool,
	pos BubbleClusterPosition,
	fill core.Color,
	border core.Color,
	hasBorder bool,
) {
	w := float32(size.Width)
	h := float32(size.Height)
	if w <= BubbleTailWidth+4 || h <= 4 {
		return
	}

	inset := float32(0)
	if hasBorder {
		inset = 0.5
	}
	minX := inset
	maxX := w - inset
	minY := inset
	maxY := h - inset

	maxR := min((maxX-minX-BubbleTailWidth)/2, (maxY-minY)/2)
	rLarge := min(BubbleLargeRadius, maxR)
	rSmall := min(BubbleSmallRadius, maxR)
	hasTail := pos.HasTail()

	d.BeginPath()
	if tailOnRight {
		bMinX := minX
		bMaxX := maxX - BubbleTailWidth
		rTL := rLarge
		rBL := rLarge
		rTR := rLarge
		if pos == BubbleMiddle || pos == BubbleLast {
			rTR = rSmall
		}
		rBR := rLarge
		if pos == BubbleFirst || pos == BubbleMiddle {
			rBR = rSmall
		}

		d.MoveTo(bMinX+rTL, minY)
		d.LineTo(bMaxX-rTR, minY)
		d.Arc(bMaxX-rTR, minY+rTR, rTR, -math.Pi/2, 0, false)

		if hasTail {
			tailStartY := max(minY+rTR, maxY-BubbleTailHeight-4)
			tailBaseX := max(bMinX+rBL, bMaxX-12)
			d.LineTo(bMaxX, tailStartY)
			d.CubicTo(bMaxX, maxY-2.5, maxX-2.5, maxY-0.5, maxX, maxY)
			d.CubicTo(maxX-2.5, maxY, bMaxX-5, maxY, tailBaseX, maxY)
		} else {
			d.LineTo(bMaxX, maxY-rBR)
			d.Arc(bMaxX-rBR, maxY-rBR, rBR, 0, math.Pi/2, false)
		}

		d.LineTo(bMinX+rBL, maxY)
		d.Arc(bMinX+rBL, maxY-rBL, rBL, math.Pi/2, math.Pi, false)
		d.LineTo(bMinX, minY+rTL)
		d.Arc(bMinX+rTL, minY+rTL, rTL, math.Pi, 3*math.Pi/2, false)
	} else {
		bMinX := minX + BubbleTailWidth
		bMaxX := maxX
		rTR := rLarge
		rBR := rLarge
		rTL := rLarge
		if pos == BubbleMiddle || pos == BubbleLast {
			rTL = rSmall
		}
		rBL := rLarge
		if pos == BubbleFirst || pos == BubbleMiddle {
			rBL = rSmall
		}

		d.MoveTo(bMinX+rTL, minY)
		d.LineTo(bMaxX-rTR, minY)
		d.Arc(bMaxX-rTR, minY+rTR, rTR, -math.Pi/2, 0, false)
		d.LineTo(bMaxX, maxY-rBR)
		d.Arc(bMaxX-rBR, maxY-rBR, rBR, 0, math.Pi/2, false)

		if hasTail {
			tailBaseX := min(bMaxX-rBR, bMinX+12)
			tailEndY := max(minY+rTL, maxY-BubbleTailHeight-4)
			d.LineTo(tailBaseX, maxY)
			d.CubicTo(bMinX+5, maxY, minX+2.5, maxY, minX, maxY)
			d.CubicTo(minX+2.5, maxY-0.5, bMinX, maxY-2.5, bMinX, tailEndY)
		} else {
			d.LineTo(bMinX+rBL, maxY)
			d.Arc(bMinX+rBL, maxY-rBL, rBL, math.Pi/2, math.Pi, false)
		}

		d.LineTo(bMinX, minY+rTL)
		d.Arc(bMinX+rTL, minY+rTL, rTL, math.Pi, 3*math.Pi/2, false)
	}
	d.ClosePath()

	d.SetFillColor(fill)
	d.Fill()
	if hasBorder {
		d.SetStrokeColor(border)
		d.SetLineWidth(1)
		d.Stroke()
	}
}
