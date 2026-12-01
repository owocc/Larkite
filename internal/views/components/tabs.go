package components

import (
	"fmt"
	"math"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

var segmentedTabsSlide = core.Transition{
	Duration:   200 * time.Millisecond,
	Easing:     core.EaseOut,
	Properties: core.TransitionLayout | core.TransitionTransform,
}

var segmentedTabsLift = core.Transition{
	Duration:   200 * time.Millisecond,
	Easing:     core.EaseOut,
	Properties: core.TransitionTransform,
}

// SegmentedTabs wraps segmented tabs with Equal=true layout.
// When Glass is non-nil, it renders as a floating pill that reactively switches
// between macOS 26 Liquid Glass and a flat solid surface, and supports horizontal
// dragging across tabs to switch selection.
type SegmentedTabs[T comparable] struct {
	Theme        theme.Colors
	Glass        func() bool
	Material     func() models.SurfaceMaterial
	Options      []ui.Option[T]
	Value        func() T
	OnChange     func(T)
	Size         ui.Size
	Label        string
	LabelFunc    func() string
	TestID       string
	TabStyle     core.Style
	TabStyleFunc func() core.Style
	Style        core.Style
}

// Render implements core.Node.
func (t SegmentedTabs[T]) Render(cx *core.Scope) core.Node {
	if t.Glass == nil && t.Material == nil {
		return ui.Tabs[T]{
			Variant:   ui.TabsSegmented,
			Equal:     true,
			Size:      t.Size,
			Options:   t.Options,
			Value:     t.Value,
			OnChange:  t.OnChange,
			Label:     t.Label,
			LabelFunc: t.LabelFunc,
			TestID:    t.TestID,
			TabStyle:  t.TabStyle,
			Style:     t.Style,
		}
	}
	return t.renderFloating(cx)
}

func (t SegmentedTabs[T]) renderFloating(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	env := cx.Env()

	selected := func() int {
		if t.Value == nil {
			return 0
		}
		v := t.Value()
		for i, o := range t.Options {
			if o.Value == v {
				return i
			}
		}
		return -1
	}

	width := core.NewSignal(cx, core.Points(0))
	frames := make(map[T]*core.Signal[core.Bounds], len(t.Options))
	frameOf := func(value T) *core.Signal[core.Bounds] {
		if f := frames[value]; f != nil {
			return f
		}
		f := core.NewSignal(cx, core.Bounds{})
		frames[value] = f
		return f
	}

	leftOf := func(b core.Bounds) core.Points {
		if env.RTL() {
			return width.Get() - b.Origin.X - b.Size.Width
		}
		return b.Origin.X
	}

	sliding := core.NewSignal(cx, false)
	last := core.Untracked(cx, selected)
	cx.Effect(func() {
		if i := selected(); i != last {
			last = i
			sliding.Set(true)
		}
	})

	dragging := core.NewSignal(cx, false)
	dragLeft := core.NewSignal(cx, core.Points(0))
	var dragBaseLeft core.Points

	clampLeft := func(x, minL, maxL core.Points) core.Points {
		if x < minL {
			return minL
		}
		if x > maxL {
			return maxL
		}
		return x
	}

	dragBounds := func() (selIdx int, selF core.Bounds, minL, maxL core.Points, ok bool) {
		if len(t.Options) == 0 {
			return -1, core.Bounds{}, 0, 0, false
		}
		selIdx = selected()
		firstF := frameOf(t.Options[0].Value).Get()
		lastF := frameOf(t.Options[len(t.Options)-1].Value).Get()
		if selIdx >= 0 && selIdx < len(t.Options) {
			selF = frameOf(t.Options[selIdx].Value).Get()
		} else {
			selF = firstF
		}
		if selF.Size.Width <= 0 || selF.Size.Height <= 0 {
			return selIdx, selF, 0, 0, false
		}
		l0, lN := leftOf(firstF), leftOf(lastF)
		minL, maxL = min(l0, lN), max(l0, lN)
		return selIdx, selF, minL, maxL, true
	}

	onPan := func(ev core.PanEvent) {
		selIdx, selF, minL, maxL, ok := dragBounds()
		if !ok {
			if ev.Phase == core.GestureEnded || ev.Phase == core.GestureCancelled {
				dragging.Set(false)
			}
			return
		}

		switch ev.Phase {
		case core.GestureBegan:
			selL := leftOf(selF)
			if ev.Position != (core.Point{}) {
				// Subtract outer pill horizontal padding (4pt) to convert into base.Tabs local coordinates.
				pressStartX := (ev.Position.X - 4) - ev.Translation.X
				if selIdx >= 0 && pressStartX >= selL && pressStartX <= selL+selF.Size.Width {
					dragBaseLeft = selL
				} else {
					dragBaseLeft = clampLeft(pressStartX-selF.Size.Width/2, minL, maxL)
				}
			} else {
				dragBaseLeft = selL
			}
			sliding.Set(false)
			dragging.Set(true)
			dragLeft.Set(clampLeft(dragBaseLeft+ev.Translation.X, minL, maxL))

		case core.GestureChanged:
			if !dragging.Get() {
				return
			}
			dragLeft.Set(clampLeft(dragBaseLeft+ev.Translation.X, minL, maxL))

		case core.GestureEnded:
			if !dragging.Get() {
				return
			}
			curLeft := clampLeft(dragBaseLeft+ev.Translation.X, minL, maxL)
			pillCenter := curLeft + selF.Size.Width/2
			bestIdx := -1
			bestDist := math.MaxFloat64
			for i, o := range t.Options {
				if o.Disabled != nil && o.Disabled() {
					continue
				}
				f := frameOf(o.Value).Get()
				if f.Size.Width <= 0 {
					continue
				}
				c := leftOf(f) + f.Size.Width/2
				d := math.Abs(float64(c - pillCenter))
				if d < bestDist {
					bestDist = d
					bestIdx = i
				}
			}
			dragging.Set(false)
			sliding.Set(true)
			if bestIdx >= 0 && bestIdx != selIdx && t.OnChange != nil {
				t.OnChange(t.Options[bestIdx].Value)
			}

		case core.GestureCancelled:
			dragging.Set(false)
			sliding.Set(true)
		}
	}

	indicatorID := ""
	if t.TestID != "" {
		indicatorID = t.TestID + "-indicator"
	}
	indicator := core.View{
		TestID:                      indicatorID,
		PointerEvents:               core.PointerEventsNone,
		AccessibilityElementsHidden: func() bool { return true },
		OnTransitionEnd:             func() { sliding.Set(false) },
		StyleFunc: func() core.Style {
			selIdx := selected()
			if selIdx < 0 || selIdx >= len(t.Options) {
				return core.Style{Display: core.DisplayNone}
			}
			f := frameOf(t.Options[selIdx].Value).Get()
			if f.Size.Width <= 0 || f.Size.Height <= 0 {
				return core.Style{Display: core.DisplayNone}
			}
			left := leftOf(f)
			isDragging := dragging.Get()
			if isDragging {
				left = dragLeft.Get()
			}

			reduceMotion := env.ReduceMotion()
			lifted := isDragging && !reduceMotion
			mode := resolveComponentSurfaceMode(env, t.Material, t.Glass)

			s := core.Style{
				Position:     core.Absolute,
				Left:         core.Pt(left),
				Top:          core.Pt(f.Origin.Y),
				Width:        core.Pt(f.Size.Width),
				Height:       core.Pt(f.Size.Height),
				CornerRadius: f.Size.Height / 2,
			}
			if !isDragging && sliding.Get() && !reduceMotion {
				s.Transition = segmentedTabsSlide
			}

			restingAlpha := float32(0.08)
			if env.Dark() {
				restingAlpha = 0.12
			}

			switch mode {
			case SurfaceGlass:
				if lifted {
					s.ZIndex = 2
					s.BackdropFilters = []core.Filter{core.Blur(16)}
					s.GlassEffect = core.GlassClear
					s.GlassInteractive = true
					s.Transform = core.Transform{Scale: 1.40}
					s.Transition = segmentedTabsLift
				} else {
					// At rest, use a subtle translucent pill (matching Telegram's 0.12 dark / 0.08 light).
					s.Background = ui.Alpha(colors.Text(), restingAlpha)
				}
			case SurfaceBlur:
				if lifted {
					blurRadius := core.Points(16)
					if isAndroidPlatform(env) {
						blurRadius = 6
					}
					s.ZIndex = 2
					s.BackdropFilters = []core.Filter{core.Blur(blurRadius)}
					s.Background = ui.Alpha(t.Theme.Surface(), 0.72)
					s.Transform = core.Transform{Scale: 1.40}
					s.Transition = segmentedTabsLift
				} else {
					s.Background = ui.Alpha(colors.Text(), restingAlpha)
				}
			default:
				// Pure opaque solid fill on Windows, Linux, Increase Contrast, or when Liquid Glass is disabled.
				s.Background = ui.Mix(t.Theme.Surface(), t.Theme.Accent(), 0.14)
			}
			return s
		},
	}

	cfg := SizeConfigFor(env)
	height := t.Size.Height()
	if height <= 0 {
		height = cfg.SegmentedTabHeight
	}
	baseTabStyle := core.Style{
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Gap:            6,
		Height:         core.Pt(height),
		Padding:        core.Symmetric(0, 10),
		CornerRadius:   height / 2,
	}.Merge(t.TabStyle)

	tabLook := func() core.Style {
		return core.Style{
			Color:        ui.Alpha(colors.Text(), 0.6),
			Selected:     &core.Style{Color: colors.Text()},
			FocusVisible: ui.FocusRing(cx, -2),
			Disabled:     ui.Dimmed(),
		}
	}

	tabNodes := make([]core.Node, 0, len(t.Options)+1)
	tabNodes = append(tabNodes, indicator)
	for idx, opt := range t.Options {
		i := idx
		o := opt
		f := frameOf(o.Value)
		label := func() string {
			if o.LabelFunc != nil {
				return o.LabelFunc()
			}
			return o.Label
		}

		var children []core.Node
		if o.Content != nil {
			children = []core.Node{o.Content}
		} else {
			if o.Icon != nil {
				children = append(children, ui.Icon(o.Icon, 16, ui.Inherited))
			}
			if o.LabelFunc != nil || o.Label != "" {
				children = append(children, core.Text{ContentFunc: label, MaxLines: 1})
			}
		}

		tabNodes = append(tabNodes, base.Tab{
			Selected: func() bool { return selected() == i },
			Disabled: func() bool { return o.Disabled != nil && o.Disabled() },
			OnPress: func(core.PressEvent) {
				if t.OnChange != nil && core.Untracked(cx, selected) != i {
					t.OnChange(o.Value)
				}
			},
			OnLayout: f.Set,
			Style:    baseTabStyle,
			StyleFunc: func() core.Style {
				look := tabLook()
				s := look.Merge(t.TabStyle)
				if t.TabStyleFunc != nil {
					s = s.Merge(t.TabStyleFunc())
				}
				if t.TabStyle.Selected != nil {
					chosen := look.Selected.Merge(*t.TabStyle.Selected)
					s.Selected = &chosen
				}
				return s
			},
			Children:  children,
			LabelFunc: label,
			TestID:    o.TestID,
		})
	}

	listBase := core.Style{
		Direction: core.Row,
		Display:   core.DisplayGrid,
		Gap:       2,
	}

	return core.View{
		TestID:        t.TestID,
		OnPan:         onPan,
		PanActivation: core.PanActivation{ActiveOffsetX: 4, FailOffsetY: 12},
		Style:         core.Style{Padding: core.All(4), CornerRadius: 999},
		StyleFunc: func() core.Style {
			mode := resolveComponentSurfaceMode(env, t.Material, t.Glass)
			s := FloatingSurfaceStyle(FloatingSurfaceOptions{
				Theme:        t.Theme,
				Glass:        mode == SurfaceGlass,
				Mode:         &mode,
				Dark:         env.Dark(),
				Android:      isAndroidPlatform(env),
				CornerRadius: 999,
				Shadows: []core.BoxShadow{
					{Offset: core.Point{Y: 2}, Blur: 12, Color: t.Theme.ShadowSubtle()},
				},
			})
			return s.Merge(t.Style)
		},
		Children: []core.Node{
			base.Tabs{
				Label:     t.Label,
				LabelFunc: t.LabelFunc,
				OnLayout:  func(b core.Bounds) { width.Set(b.Size.Width) },
				Style:     listBase,
				StyleFunc: func() core.Style {
					return core.Style{
						GridTemplateColumns: core.GridTracks(fmt.Sprintf("repeat(%d, minmax(0, 1fr))", max(1, len(t.Options)))),
					}
				},
				Children: tabNodes,
			},
		},
	}
}
