// Package theme centralizes Larkite's color palette, semantic tokens, and
// NSGo core.Theme configuration for both light and dark appearances.
package theme

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Custom Palette.Colors role keys registered on NSGo's core.Palette.
const (
	roleBrand               = "larkite.brand"
	roleOnBrand             = "larkite.onBrand"
	roleScrim               = "larkite.scrim"
	roleOverlay             = "larkite.overlay"
	roleOverlayStrong       = "larkite.overlayStrong"
	roleOnOverlay           = "larkite.onOverlay"
	roleShadowSubtle        = "larkite.shadowSubtle"
	roleShadowMedium        = "larkite.shadowMedium"
	roleShadowStrong        = "larkite.shadowStrong"
	roleGlassSurface        = "larkite.glassSurface"
	roleGlassHeader         = "larkite.glassHeader"
	roleAccentTint          = "larkite.accentTint"
	roleFocusRing           = "larkite.focusRing"
	roleTrackMuted          = "larkite.trackMuted"
	roleSidebarHover        = "larkite.sidebarHover"
	roleSidebarSelected     = "larkite.sidebarSelected"
	roleSidebarSelectedText = "larkite.sidebarSelectedText"
	roleSidebarSelectedMute = "larkite.sidebarSelectedMuted"
)

// Palette defines all base, UI, and Larkite-specific colors for one appearance.
type Palette struct {
	// Core NSGo palette roles
	Background     core.Color
	Surface        core.Color
	SurfaceHover   core.Color
	SurfacePressed core.Color
	Border         core.Color
	Text           core.Color
	TextMuted      core.Color
	Accent         core.Color
	AccentHover    core.Color
	AccentPressed  core.Color
	AccentText     core.Color
	Danger         core.Color
	Warning        core.Color
	Success        core.Color
	Selection      core.Color
	Focus          core.Color
	Scrollbar      core.Color

	// Extended NSGo ui.Colors roles
	Inset       core.Color
	Raised      core.Color
	Field       core.Color
	FieldBorder core.Color
	Line        core.Color
	Faint       core.Color
	AccentFill  core.Color
	Light       core.Color
	OnLight     core.Color
	Track       core.Color
	Knob        core.Color
	Code        core.Color
	Info        core.Color
	Down        core.Color

	// Larkite semantic tokens
	Brand               core.Color // Feishu/Lark brand badge fill
	OnBrand             core.Color // Icon/text on brand badge
	Scrim               core.Color // Dimmed backdrop behind drawers/modals
	Overlay             core.Color // Media/thumbnail label overlay
	OverlayStrong       core.Color // Media/thumbnail action button overlay
	OnOverlay           core.Color // Text/icon on dark media overlay
	ShadowSubtle        core.Color // Subtle card shadow
	ShadowMedium        core.Color // Medium card shadow
	ShadowStrong        core.Color // Drawer/modal elevation shadow
	GlassSurface        core.Color // Translucent dialog surface
	GlassHeader         core.Color // Translucent sticky header surface
	AccentTint          core.Color // Subtle accent-tinted background
	FocusRing           core.Color // Focus border highlight
	TrackMuted          core.Color // Muted pill/badge background
	SidebarHover        core.Color // Sidebar row hover background
	SidebarSelected     core.Color // Sidebar row selected/active background
	SidebarSelectedText core.Color // Primary text on selected sidebar row
	SidebarSelectedMute core.Color // Secondary text on selected sidebar row
}

// OAuthHTMLColors defines CSS colors used by the local OAuth callback HTML page.
type OAuthHTMLColors struct {
	Background string
	Card       string
	Text       string
	Muted      string
	Brand      string
	Danger     string
	Shadow     string
}

// Config holds the complete theme specification for Larkite.
type Config struct {
	Radius    core.Points
	Light     Palette
	Dark      Palette
	OAuthHTML OAuthHTMLColors
}

// DefaultConfig returns Larkite's default theme configuration.
// All application colors are defined here in one place for easy customization.
func DefaultConfig() Config {
	lightText := core.RGB(0x333333)
	darkText := core.RGB(0xEAEAEA)

	lightSurface := core.RGB(0xFFFFFF)
	darkSurface := core.RGB(0x292929)

	lightAccent := core.RGB(0x007AFF)
	darkAccent := core.RGB(0x0A84FF)

	lightMuted := lightText.Faded(0.55)
	darkMuted := darkText.Faded(0.55)

	brandBlue := core.RGB(0x3370FF)
	pureWhite := core.RGB(0xFFFFFF)

	return Config{
		Radius: 8,
		Light: Palette{
			Background:     core.RGB(0xFFFFFF),
			Surface:        lightSurface,
			SurfaceHover:   lightText.Faded(0.08),
			SurfacePressed: lightText.Faded(0.14),
			Border:         lightText.Faded(0.16),
			Text:           lightText,
			TextMuted:      lightMuted,
			Accent:         lightAccent,
			AccentHover:    core.RGB(0x006BE0),
			AccentPressed:  core.RGB(0x005CBF),
			AccentText:     pureWhite,
			Danger:         core.RGB(0xB4444C),
			Warning:        core.RGB(0xB45309),
			Success:        core.RGB(0x059669),
			Selection:      core.RGBA(0x007AFF, 0.22),
			Focus:          core.RGBA(0x007AFF, 0.55),
			Scrollbar:      lightText.Faded(0.30),

			Inset:       core.RGB(0xF1F1F1),
			Raised:      core.RGB(0xFFFFFF),
			Field:       core.RGB(0xFDFDFD),
			FieldBorder: lightText.Faded(0.16),
			Line:        lightText.Faded(0.12),
			Faint:       lightText.Faded(0.38),
			AccentFill:  lightAccent,
			Light:       lightText,
			OnLight:     pureWhite,
			Track:       lightText.Faded(0.25),
			Knob:        pureWhite,
			Code:        core.RGB(0x373737),
			Info:        core.RGB(0x0891B2),
			Down:        core.RGB(0xB4444C),

			Brand:               brandBlue,
			OnBrand:             pureWhite,
			Scrim:               core.RGBA(0x000000, 0.45),
			Overlay:             core.RGBA(0x000000, 0.45),
			OverlayStrong:       core.RGBA(0x000000, 0.55),
			OnOverlay:           pureWhite,
			ShadowSubtle:        core.RGBA(0x000000, 0.08),
			ShadowMedium:        core.RGBA(0x000000, 0.12),
			ShadowStrong:        core.RGBA(0x000000, 0.25),
			GlassSurface:        ui.Alpha(lightSurface, 0.78),
			GlassHeader:         ui.Alpha(lightSurface, 0.65),
			AccentTint:          ui.Alpha(lightAccent, 0.12),
			FocusRing:           ui.Alpha(lightAccent, 0.50),
			TrackMuted:          ui.Alpha(lightMuted, 0.14),
			SidebarHover:        lightText.Faded(0.08),
			SidebarSelected:     lightAccent,
			SidebarSelectedText: pureWhite,
			SidebarSelectedMute: ui.Alpha(pureWhite, 0.80),
		},
		Dark: Palette{
			Background:     core.RGB(0x1F1F1F),
			Surface:        darkSurface,
			SurfaceHover:   darkText.Faded(0.08),
			SurfacePressed: darkText.Faded(0.14),
			Border:         darkText.Faded(0.16),
			Text:           darkText,
			TextMuted:      darkMuted,
			Accent:         darkAccent,
			AccentHover:    core.RGB(0x2793FF),
			AccentPressed:  core.RGB(0x0974E0),
			AccentText:     pureWhite,
			Danger:         core.RGB(0xE58F95),
			Warning:        core.RGB(0xE6B567),
			Success:        core.RGB(0x79BEA1),
			Selection:      core.RGBA(0x0A84FF, 0.24),
			Focus:          core.RGBA(0x0A84FF, 0.80),
			Scrollbar:      darkText.Faded(0.35),

			Inset:       core.RGB(0x282828),
			Raised:      core.RGB(0x333333),
			Field:       core.RGB(0x242424),
			FieldBorder: darkText.Faded(0.16),
			Line:        darkText.Faded(0.10),
			Faint:       darkText.Faded(0.38),
			AccentFill:  darkAccent,
			Light:       darkText,
			OnLight:     core.RGB(0x1F1F1F),
			Track:       darkText.Faded(0.28),
			Knob:        core.RGB(0xF5F5F5),
			Code:        core.RGB(0xDDDDDD),
			Info:        core.RGB(0x64D2FF),
			Down:        core.RGB(0xE58F95),

			Brand:               brandBlue,
			OnBrand:             pureWhite,
			Scrim:               core.RGBA(0x000000, 0.45),
			Overlay:             core.RGBA(0x000000, 0.45),
			OverlayStrong:       core.RGBA(0x000000, 0.55),
			OnOverlay:           pureWhite,
			ShadowSubtle:        core.RGBA(0x000000, 0.08),
			ShadowMedium:        core.RGBA(0x000000, 0.12),
			ShadowStrong:        core.RGBA(0x000000, 0.25),
			GlassSurface:        ui.Alpha(darkSurface, 0.78),
			GlassHeader:         ui.Alpha(darkSurface, 0.65),
			AccentTint:          ui.Alpha(darkAccent, 0.12),
			FocusRing:           ui.Alpha(darkAccent, 0.50),
			TrackMuted:          ui.Alpha(darkMuted, 0.14),
			SidebarHover:        darkText.Faded(0.08),
			SidebarSelected:     darkAccent,
			SidebarSelectedText: pureWhite,
			SidebarSelectedMute: ui.Alpha(pureWhite, 0.80),
		},
		OAuthHTML: OAuthHTMLColors{
			Background: "#f5f7fb",
			Card:       "#ffffff",
			Text:       "#1f2329",
			Muted:      "#646a73",
			Brand:      formatHex(brandBlue),
			Danger:     "#f54a45",
			Shadow:     "rgba(0,0,0,.08)",
		},
	}
}

// New builds an NSGo *core.Theme from DefaultConfig().
func New() *core.Theme {
	return DefaultConfig().Build()
}

// Build converts the Config into an NSGo *core.Theme, preserving NSGo's default
// shadcn/ui tokens while applying all Larkite palette and semantic colors.
func (c Config) Build() *core.Theme {
	t := core.DefaultTheme().Clone()
	t.Radius = c.Radius
	applyPalette(&t.Light, c.Light)
	applyPalette(&t.Dark, c.Dark)
	return t
}

func applyPalette(dst *core.Palette, src Palette) {
	dst.Background = src.Background
	dst.Surface = src.Surface
	dst.SurfaceHover = src.SurfaceHover
	dst.SurfacePressed = src.SurfacePressed
	dst.Border = src.Border
	dst.Text = src.Text
	dst.TextMuted = src.TextMuted
	dst.Accent = src.Accent
	dst.AccentHover = src.AccentHover
	dst.AccentPressed = src.AccentPressed
	dst.AccentText = src.AccentText
	dst.Danger = src.Danger
	dst.Warning = src.Warning
	dst.Success = src.Success
	dst.Selection = src.Selection
	dst.Focus = src.Focus
	dst.Scrollbar = src.Scrollbar

	for name, col := range map[string]core.Color{
		"inset":                 src.Inset,
		"raised":                src.Raised,
		"field":                 src.Field,
		"fieldBorder":           src.FieldBorder,
		"line":                  src.Line,
		"faint":                 src.Faint,
		"accentFill":            src.AccentFill,
		"light":                 src.Light,
		"onLight":               src.OnLight,
		"track":                 src.Track,
		"knob":                  src.Knob,
		"code":                  src.Code,
		"info":                  src.Info,
		"down":                  src.Down,
		roleBrand:               src.Brand,
		roleOnBrand:             src.OnBrand,
		roleScrim:               src.Scrim,
		roleOverlay:             src.Overlay,
		roleOverlayStrong:       src.OverlayStrong,
		roleOnOverlay:           src.OnOverlay,
		roleShadowSubtle:        src.ShadowSubtle,
		roleShadowMedium:        src.ShadowMedium,
		roleShadowStrong:        src.ShadowStrong,
		roleGlassSurface:        src.GlassSurface,
		roleGlassHeader:         src.GlassHeader,
		roleAccentTint:          src.AccentTint,
		roleFocusRing:           src.FocusRing,
		roleTrackMuted:          src.TrackMuted,
		roleSidebarHover:        src.SidebarHover,
		roleSidebarSelected:     src.SidebarSelected,
		roleSidebarSelectedText: src.SidebarSelectedText,
		roleSidebarSelectedMute: src.SidebarSelectedMute,
	} {
		dst.SetColor(name, col)
	}
}

// Colors extends ui.Colors with Larkite's custom semantic color tokens.
// Every method resolves dynamically against the scope's active palette.
type Colors struct {
	ui.Colors
	cx *core.Scope
}

// Of returns theme.Colors bound to cx.
func Of(cx *core.Scope) Colors {
	return Colors{
		Colors: ui.ColorsOf(cx),
		cx:     cx,
	}
}

func (c Colors) custom(name string, fallback core.Color) core.Color {
	if c.cx != nil {
		if col, ok := c.cx.Palette().Colors[name]; ok {
			return col
		}
	}
	return fallback
}

func (c Colors) Brand() core.Color {
	return c.custom(roleBrand, DefaultConfig().Light.Brand)
}

func (c Colors) OnBrand() core.Color {
	return c.custom(roleOnBrand, DefaultConfig().Light.OnBrand)
}

func (c Colors) Scrim() core.Color {
	return c.custom(roleScrim, DefaultConfig().Light.Scrim)
}

func (c Colors) Overlay() core.Color {
	return c.custom(roleOverlay, DefaultConfig().Light.Overlay)
}

func (c Colors) OverlayStrong() core.Color {
	return c.custom(roleOverlayStrong, DefaultConfig().Light.OverlayStrong)
}

func (c Colors) OnOverlay() core.Color {
	return c.custom(roleOnOverlay, DefaultConfig().Light.OnOverlay)
}

func (c Colors) ShadowSubtle() core.Color {
	return c.custom(roleShadowSubtle, DefaultConfig().Light.ShadowSubtle)
}

func (c Colors) ShadowMedium() core.Color {
	return c.custom(roleShadowMedium, DefaultConfig().Light.ShadowMedium)
}

func (c Colors) ShadowStrong() core.Color {
	return c.custom(roleShadowStrong, DefaultConfig().Light.ShadowStrong)
}

func (c Colors) GlassSurface() core.Color {
	return c.custom(roleGlassSurface, ui.Alpha(c.Surface(), 0.78))
}

func (c Colors) GlassHeader() core.Color {
	return c.custom(roleGlassHeader, ui.Alpha(c.Surface(), 0.65))
}

func (c Colors) AccentTint() core.Color {
	return c.custom(roleAccentTint, ui.Alpha(c.Accent(), 0.12))
}

func (c Colors) FocusRing() core.Color {
	return c.custom(roleFocusRing, ui.Alpha(c.Accent(), 0.50))
}

func (c Colors) TrackMuted() core.Color {
	return c.custom(roleTrackMuted, ui.Alpha(c.Muted(), 0.14))
}

func (c Colors) SidebarHover() core.Color {
	return c.custom(roleSidebarHover, c.Hover())
}

func (c Colors) SidebarSelected() core.Color {
	return c.custom(roleSidebarSelected, c.AccentFill())
}

func (c Colors) SidebarSelectedText() core.Color {
	return c.custom(roleSidebarSelectedText, c.OnAccent())
}

func (c Colors) SidebarSelectedMuted() core.Color {
	return c.custom(roleSidebarSelectedMute, ui.Alpha(c.OnAccent(), 0.80))
}

func formatHex(c core.Color) string {
	r := uint8(c >> 24)
	g := uint8(c >> 16)
	b := uint8(c >> 8)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
