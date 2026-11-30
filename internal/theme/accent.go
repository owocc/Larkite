package theme

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// AccentPreset describes a selectable primary/accent color swatch.
type AccentPreset struct {
	ID    string
	Name  string
	Color core.Color
}

// BuiltinAccentPresets returns curated primary colors inspired by Telegram and Lark.
func BuiltinAccentPresets() []AccentPreset {
	return []AccentPreset{
		{ID: "blue", Name: "经典蓝", Color: core.RGB(0x007AFF)},
		{ID: "lark", Name: "飞书蓝", Color: core.RGB(0x3370FF)},
		{ID: "green", Name: "森野绿", Color: core.RGB(0x4B9E48)},
		{ID: "rose", Name: "珊瑚红", Color: core.RGB(0xE4586E)},
		{ID: "purple", Name: "薰衣草紫", Color: core.RGB(0x7B5CE6)},
		{ID: "pink", Name: "樱花粉", Color: core.RGB(0xEC589D)},
		{ID: "teal", Name: "青碧绿", Color: core.RGB(0x339C7B)},
		{ID: "sky", Name: "晴空蓝", Color: core.RGB(0x34A2F0)},
		{ID: "amber", Name: "琥珀橙", Color: core.RGB(0xE68A1E)},
	}
}

// ParseHexColor parses a #RRGGBB or RRGGBB hex string into a core.Color.
func ParseHexColor(raw string) (core.Color, bool) {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "#"))
	if len(s) != 6 {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return core.RGB(uint32(v)), true
}

// FormatHex formats a core.Color as a lowercase #rrggbb string.
func FormatHex(c core.Color) string {
	return formatHex(c)
}

// ApplyAccentOverride returns a cloned theme with its primary/accent color roles
// overridden by accent while preserving all background/surface/text tokens of base.
func ApplyAccentOverride(base *core.Theme, accent core.Color) *core.Theme {
	if base == nil {
		base = New()
	}
	t := base.Clone()
	applyAccentToPalette(&t.Light, accent, false)
	applyAccentToPalette(&t.Dark, accent, true)
	return t
}

func applyAccentToPalette(p *core.Palette, accent core.Color, dark bool) {
	onAccent := core.RGB(0xFFFFFF)
	if !isColorDarkForAccentText(accent) {
		onAccent = core.RGB(0x1F1F1F)
	}

	hover := ui.Mix(accent, core.RGB(0x000000), 0.12)
	pressed := ui.Mix(accent, core.RGB(0x000000), 0.22)
	if dark {
		hover = ui.Mix(accent, core.RGB(0xFFFFFF), 0.14)
		pressed = ui.Mix(accent, core.RGB(0x000000), 0.12)
	}

	p.Accent = accent
	p.AccentHover = hover
	p.AccentPressed = pressed
	p.AccentText = onAccent
	p.Selection = ui.Alpha(accent, 0.22)
	if dark {
		p.Selection = ui.Alpha(accent, 0.24)
	}
	p.Focus = ui.Alpha(accent, 0.55)

	p.SetColor("accentFill", accent)
	p.SetColor(roleAccentTint, ui.Alpha(accent, 0.14))
	p.SetColor(roleFocusRing, ui.Alpha(accent, 0.50))
	p.SetColor(roleSidebarSelected, accent)
	p.SetColor(roleSidebarSelectedText, onAccent)
	p.SetColor(roleSidebarSelectedMute, ui.Alpha(onAccent, 0.80))
}

func isColorDarkForAccentText(c core.Color) bool {
	r := float64(uint8(c>>24)) / 255.0
	g := float64(uint8(c>>16)) / 255.0
	b := float64(uint8(c>>8)) / 255.0
	luminance := 0.2126*r + 0.7152*g + 0.0722*b
	return luminance < 0.68
}

// AccentSwatchLabel returns a normalized lowercase hex label for display or comparison.
func AccentSwatchLabel(c core.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", uint8(c>>24), uint8(c>>16), uint8(c>>8))
}
