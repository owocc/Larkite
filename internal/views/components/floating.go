package components

import (
	"runtime"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// SurfaceMode describes the resolved floating material tier for the current platform and accessibility settings.
type SurfaceMode uint8

const (
	// SurfaceSolid renders an opaque solid surface (Windows, Linux, Increase Contrast, or Liquid Glass disabled).
	SurfaceSolid SurfaceMode = iota
	// SurfaceBlur renders a translucent blurred surface (macOS/iOS < 26 fallback when Liquid Glass is requested).
	SurfaceBlur
	// SurfaceGlass renders native Apple Liquid Glass (macOS/iOS 26+ when enabled and Increase Contrast is off).
	SurfaceGlass
)

// ResolveSurfaceMode determines the effective floating surface tier from the user preference,
// target OS/version, and system accessibility settings (Increase Contrast).
func ResolveSurfaceMode(env *core.Env, glassRequested bool) SurfaceMode {
	if !glassRequested {
		return SurfaceSolid
	}
	if env == nil {
		if runtime.GOOS == "darwin" {
			return SurfaceGlass
		}
		return SurfaceSolid
	}
	if env.IncreaseContrast() {
		return SurfaceSolid
	}
	os := env.OS()
	if os == "" {
		// Unspecified in headless tests without Environment option: mirror runtime.GOOS.
		if runtime.GOOS == "darwin" {
			return SurfaceGlass
		}
		return SurfaceSolid
	}
	if os != core.OSMacOS && os != core.OSIOS {
		return SurfaceSolid
	}
	if env.OSVersion().AtLeast(26, 0) {
		return SurfaceGlass
	}
	return SurfaceBlur
}

// ResolveSurfaceModeForMaterial resolves the floating surface tier from a unified
// SurfaceMaterial preference, platform capabilities, and accessibility settings.
func ResolveSurfaceModeForMaterial(env *core.Env, material models.SurfaceMaterial) SurfaceMode {
	if env != nil && env.IncreaseContrast() {
		return SurfaceSolid
	}
	switch material {
	case models.MaterialSolid:
		return SurfaceSolid
	case models.MaterialBlur:
		return SurfaceBlur
	case models.MaterialGlass:
		if !IsApplePlatform(env) {
			return SurfaceBlur
		}
		if env != nil && env.OS() != "" && !env.OSVersion().AtLeast(26, 0) {
			return SurfaceBlur
		}
		return SurfaceGlass
	default:
		if IsApplePlatform(env) {
			return ResolveSurfaceMode(env, true)
		}
		return SurfaceBlur
	}
}

func resolveComponentSurfaceMode(env *core.Env, materialFn func() models.SurfaceMaterial, glassFn func() bool) SurfaceMode {
	if materialFn != nil {
		return ResolveSurfaceModeForMaterial(env, materialFn())
	}
	return ResolveSurfaceMode(env, glassFn != nil && glassFn())
}

// FloatingSurfaceOptions configures adaptive Liquid Glass vs blur vs solid surface styling.
type FloatingSurfaceOptions struct {
	Theme           theme.Colors
	Glass           bool
	Mode            *SurfaceMode
	Dark            bool
	Android         bool
	CornerRadius    core.Points
	SolidBackground core.Color
	Highlighted     bool
	Shadows         []core.BoxShadow
}

// FloatingSurfaceStyle returns a style that renders macOS 26 Liquid Glass, macOS < 26 blur,
// or an opaque solid surface (Windows/Linux/disabled).
func FloatingSurfaceStyle(opts FloatingSurfaceOptions) core.Style {
	radius := opts.CornerRadius
	if radius <= 0 {
		radius = 999
	}
	shadows := opts.Shadows
	if shadows == nil {
		shadows = []core.BoxShadow{
			{Offset: core.Point{Y: 2}, Blur: 10, Color: opts.Theme.ShadowSubtle()},
		}
	}

	mode := SurfaceSolid
	if opts.Mode != nil {
		mode = *opts.Mode
	} else if opts.Glass {
		mode = SurfaceGlass
	}

	switch mode {
	case SurfaceGlass:
		style := core.Style{
			CornerRadius:    radius,
			BackdropFilters: []core.Filter{core.Blur(16)},
			GlassEffect:     core.GlassRegular,
		}
		if opts.Dark {
			// Match Telegram's TabBarView tintAlpha (0.15) in dark mode so GlassClear
			// retains deep contrast over dark content without washing out.
			style.Background = ui.Alpha(core.RGB(0x000000), 0.15)
		}
		if opts.Highlighted {
			style.Background = ui.Alpha(opts.Theme.Accent(), 0.12)
		}
		return style

	case SurfaceBlur:
		bg := opts.SolidBackground
		if bg == 0 {
			bg = opts.Theme.Surface()
		}
		if opts.Highlighted {
			bg = ui.Mix(bg, opts.Theme.Accent(), 0.10)
		}
		blurRadius := core.Points(16)
		bgAlpha := float32(0.78)
		blurShadows := shadows
		if opts.Android {
			// Android RenderEffect.createBlurEffect runs at full view resolution per pill;
			// a smaller radius + higher tint opacity + no extra shadow pass avoids frame drops.
			blurRadius = 6
			bgAlpha = 0.86
			blurShadows = nil
		}
		return core.Style{
			CornerRadius:    radius,
			Background:      ui.Alpha(bg, bgAlpha),
			BackdropFilters: []core.Filter{core.Blur(blurRadius)},
			Shadows:         blurShadows,
		}
	}

	bg := opts.SolidBackground
	if bg == 0 {
		bg = opts.Theme.Surface()
	}
	if opts.Highlighted {
		bg = ui.Mix(bg, opts.Theme.Accent(), 0.08)
	}
	return core.Style{
		CornerRadius: radius,
		Background:   bg,
		Shadows:      shadows,
	}
}

// FloatingPill renders a floating pill/card container that switches reactively
// between macOS 26 Liquid Glass and a solid surface.
type FloatingPill struct {
	Theme           theme.Colors
	Glass           func() bool
	Material        func() models.SurfaceMaterial
	CornerRadius    core.Points
	CornerRadiusFn  func() core.Points
	SolidBackground core.Color
	Highlighted     func() bool
	Shadows         []core.BoxShadow
	TestID          string
	Desktop         core.DesktopViewProps
	OnPress         func()
	Style           core.Style
	StyleFunc       func() core.Style
	Children        []core.Node
}

// Render implements core.Node.
func (p FloatingPill) Render(cx *core.Scope) core.Node {
	env := cx.Env()
	var onPress func(core.PressEvent)
	if p.OnPress != nil {
		onPress = func(core.PressEvent) { p.OnPress() }
	}
	return core.View{
		TestID:  p.TestID,
		Desktop: p.Desktop,
		OnPress: onPress,
		Style:   p.Style,
		StyleFunc: func() core.Style {
			radius := p.CornerRadius
			if p.CornerRadiusFn != nil {
				radius = p.CornerRadiusFn()
			}
			mode := resolveComponentSurfaceMode(env, p.Material, p.Glass)
			s := FloatingSurfaceStyle(FloatingSurfaceOptions{
				Theme:           p.Theme,
				Glass:           mode == SurfaceGlass,
				Mode:            &mode,
				Dark:            env.Dark(),
				Android:         isAndroidPlatform(env),
				CornerRadius:    radius,
				SolidBackground: p.SolidBackground,
				Highlighted:     p.Highlighted != nil && p.Highlighted(),
				Shadows:         p.Shadows,
			})
			if p.StyleFunc != nil {
				s = s.Merge(p.StyleFunc())
			}
			return s
		},
		Children: p.Children,
	}
}

// CircleIconButton builds a circular ghost ui.Button suitable for use inside a FloatingPill
// or as a ui.Popover trigger.
func CircleIconButton(
	icon func() *core.SVG,
	label, testID string,
	size, iconSize core.Points,
	onPress func(),
) ui.Button {
	cfg := CurrentSizeConfig()
	if size <= 0 {
		size = cfg.FloatingButtonSize
	}
	if iconSize <= 0 {
		iconSize = cfg.FloatingButtonIconSize
	}
	return ui.Button{
		Icon:     icon,
		IconSize: iconSize,
		Label:    label,
		Variant:  ui.ButtonGhost,
		Size:     ui.SizeSmall,
		Style: core.Style{
			Width:        core.Pt(size),
			Height:       core.Pt(size),
			Padding:      core.All(0),
			CornerRadius: 999,
		},
		TestID:  testID,
		OnPress: onPress,
	}
}

// FloatingIconButton renders a circular icon button. When Glass is non-nil, it wraps
// the button in an adaptive FloatingPill container (Liquid Glass or solid surface).
type FloatingIconButton struct {
	Theme    theme.Colors
	Glass    func() bool
	Material func() models.SurfaceMaterial
	Icon     func() *core.SVG
	IconSize core.Points
	Size     core.Points
	Label    string
	TestID   string
	PillID   string
	Desktop  core.DesktopViewProps
	OnPress  func()
}

// Render implements core.Node.
func (b FloatingIconButton) Render(cx *core.Scope) core.Node {
	cfg := SizeConfigFor(cx.Env())
	size := b.Size
	if size <= 0 {
		size = cfg.FloatingButtonSize
	}
	iconSize := b.IconSize
	if iconSize <= 0 {
		iconSize = cfg.FloatingButtonIconSize
	}
	btn := CircleIconButton(b.Icon, b.Label, b.TestID, size, iconSize, b.OnPress)
	if b.Glass == nil && b.Material == nil {
		return btn
	}
	return FloatingPill{
		Theme:        b.Theme,
		Glass:        b.Glass,
		Material:     b.Material,
		CornerRadius: 999,
		TestID:       b.PillID,
		Desktop:      b.Desktop,
		Style: core.Style{
			Width:          core.Pt(size),
			Height:         core.Pt(size),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
		},
		Children: []core.Node{btn},
	}
}

// MenuActionButton builds a full-width left-aligned ghost button for popover menus.
func MenuActionButton(text string, icon func() *core.SVG, onPress func()) ui.Button {
	return ui.Button{
		Text:    text,
		Icon:    icon,
		Variant: ui.ButtonGhost,
		Size:    ui.SizeSmall,
		Style:   core.Style{Width: core.Pct(100), JustifyContent: core.JustifyStart},
		OnPress: onPress,
	}
}

// IsApplePlatform reports whether the target environment is macOS or iOS.
func IsApplePlatform(env *core.Env) bool {
	if env == nil {
		return runtime.GOOS == "darwin" || runtime.GOOS == "ios"
	}
	os := env.OS()
	if os == "" {
		return runtime.GOOS == "darwin" || runtime.GOOS == "ios"
	}
	return os == core.OSMacOS || os == core.OSIOS
}

func isAndroidPlatform(env *core.Env) bool {
	if env != nil && env.OS() != "" {
		return env.OS() == core.OSAndroid
	}
	return runtime.GOOS == "android"
}

// EdgeFadeStyle returns a progressive linear-gradient overlay style matching
// Telegram's edge fade (180deg for bottom edge, 0deg for top edge).
func EdgeFadeStyle(env *core.Env, colors theme.Colors, top bool) core.Style {
	angle := float32(180)
	if top {
		angle = 0
	}
	if env != nil && env.Dark() {
		// Dark mode: keep the edge fade subtle so Liquid Glass stays crisp like system chrome.
		fadeCol := colors.Background()
		return core.Style{
			Gradients: []core.Gradient{
				core.LinearGradient(angle,
					ui.Alpha(fadeCol, 0),
					ui.Alpha(fadeCol, 0.04),
					ui.Alpha(fadeCol, 0.14),
					ui.Alpha(fadeCol, 0.24),
					ui.Alpha(fadeCol, 0.30),
				),
			},
		}
	}
	// Light mode: match Telegram TabBarController.tabShadowView (#EFEFF3, alpha 0.6).
	fadeCol := core.RGB(0xEFEFF3)
	return core.Style{
		Gradients: []core.Gradient{
			core.LinearGradient(angle,
				ui.Alpha(fadeCol, 0),
				ui.Alpha(fadeCol, 0.08),
				ui.Alpha(fadeCol, 0.30),
				ui.Alpha(fadeCol, 0.50),
				ui.Alpha(fadeCol, 0.60),
			),
		},
	}
}

// ChatEdgeFadeStyle returns a progressive linear-gradient overlay for the chat pane
// on non-Apple platforms, fading into 100% of the current theme background color.
func ChatEdgeFadeStyle(colors theme.Colors, top bool) core.Style {
	angle := float32(180)
	if top {
		angle = 0
	}
	fadeCol := colors.Background()
	return core.Style{
		Gradients: []core.Gradient{
			core.LinearGradient(angle,
				ui.Alpha(fadeCol, 0),
				ui.Alpha(fadeCol, 0.16),
				ui.Alpha(fadeCol, 0.50),
				ui.Alpha(fadeCol, 0.82),
				fadeCol,
			),
		},
	}
}

// BottomEdgeFade renders a Telegram-style progressive bottom gradient mask behind
// floating bottom chrome so scrolled list items fade smoothly underneath.
type BottomEdgeFade struct {
	Theme  theme.Colors
	TestID string
	Height core.Points
	ZIndex int
}

// Render implements core.Node.
func (f BottomEdgeFade) Render(cx *core.Scope) core.Node {
	env := cx.Env()
	cfg := SizeConfigFor(env)
	height := f.Height
	if height <= 0 {
		height = cfg.EdgeFadeHeight
	}
	return core.View{
		TestID:        f.TestID,
		PointerEvents: core.PointerEventsNone,
		Style: core.Style{
			Position: core.Absolute,
			Left:     core.Pt(0),
			Right:    core.Pt(0),
			Bottom:   core.Pt(0),
			Height:   core.Pt(height),
			ZIndex:   f.ZIndex,
		},
		StyleFunc: func() core.Style {
			return EdgeFadeStyle(env, f.Theme, false)
		},
	}
}
