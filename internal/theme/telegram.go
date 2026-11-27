package theme

import (
	"archive/zip"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// TelegramFormat identifies the source format of a parsed Telegram theme.
type TelegramFormat string

const (
	FormatTDesktop TelegramFormat = "tdesktop"
	FormatAndroid  TelegramFormat = "attheme"
)

// TelegramTheme holds the parsed color table and optional wallpaper from a
// Telegram Desktop (.tdesktop-theme / .tdesktop-palette) or Android (.attheme) file.
type TelegramTheme struct {
	Name           string
	Format         TelegramFormat
	IsDark         bool
	Colors         map[string]core.Color
	Wallpaper      []byte
	WallpaperTiled bool
}

// ParseTelegramTheme auto-detects the theme format by filename extension or
// file contents and parses it into a TelegramTheme.
func ParseTelegramTheme(filename string, data []byte) (*TelegramTheme, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".attheme":
		t, err := ParseATTheme(data)
		if err == nil && t.Name == "" {
			t.Name = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
		}
		return t, err
	case ".tdesktop-theme", ".tdesktop-palette":
		t, err := ParseTDesktopTheme(data)
		if err == nil && t.Name == "" {
			t.Name = strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
		}
		return t, err
	}

	// Fallback: inspect content (ZIP magic -> tdesktop, '=' -> attheme, ':' -> tdesktop)
	if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 0x03 && data[3] == 0x04 {
		return ParseTDesktopTheme(data)
	}
	if bytes.Contains(data, []byte("=")) && !bytes.Contains(data, []byte(":")) {
		return ParseATTheme(data)
	}
	return ParseTDesktopTheme(data)
}

// ParseTDesktopTheme parses a Telegram Desktop .tdesktop-theme or .tdesktop-palette
// file. It supports both plain-text color tables and ZIP archives containing
// colors.tdesktop-theme plus optional background.jpg/png or tiled.jpg/png.
func ParseTDesktopTheme(data []byte) (*TelegramTheme, error) {
	if len(data) == 0 {
		return nil, errors.New("empty tdesktop theme")
	}

	colorText := data
	var wallpaper []byte
	var tiled bool

	if len(data) >= 4 && data[0] == 'P' && data[1] == 'K' && data[2] == 0x03 && data[3] == 0x04 {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("open tdesktop zip: %w", err)
		}
		var foundColors bool
		for _, f := range zr.File {
			base := strings.ToLower(filepath.Base(f.Name))
			switch {
			case base == "colors.tdesktop-theme" || base == "colors.tdesktop-palette" ||
				(!foundColors && (strings.HasSuffix(base, ".tdesktop-theme") || strings.HasSuffix(base, ".tdesktop-palette"))):
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				b, err := io.ReadAll(rc)
				_ = rc.Close()
				if err != nil {
					return nil, err
				}
				colorText = b
				foundColors = true
			case base == "background.jpg" || base == "background.jpeg" || base == "background.png":
				if rc, err := f.Open(); err == nil {
					wallpaper, _ = io.ReadAll(rc)
					_ = rc.Close()
					tiled = false
				}
			case base == "tiled.jpg" || base == "tiled.jpeg" || base == "tiled.png":
				if len(wallpaper) == 0 {
					if rc, err := f.Open(); err == nil {
						wallpaper, _ = io.ReadAll(rc)
						_ = rc.Close()
						tiled = true
					}
				}
			}
		}
		if !foundColors {
			return nil, errors.New("tdesktop zip missing colors.tdesktop-theme")
		}
	}

	rawVals := parseTDesktopKeyValues(string(colorText))
	if len(rawVals) == 0 {
		return nil, errors.New("no color entries found in tdesktop theme")
	}

	resolved := make(map[string]core.Color, len(rawVals))
	for k := range rawVals {
		if col, ok := resolveTDesktopValue(k, rawVals, resolved, 0); ok {
			resolved[k] = col
		}
	}
	if len(resolved) == 0 {
		return nil, errors.New("no valid colors parsed in tdesktop theme")
	}

	isDark := false
	if bg, ok := resolved["windowBg"]; ok {
		isDark = isColorDark(bg)
	} else if bg, ok := resolved["dialogsBg"]; ok {
		isDark = isColorDark(bg)
	}

	return &TelegramTheme{
		Format:         FormatTDesktop,
		IsDark:         isDark,
		Colors:         resolved,
		Wallpaper:      wallpaper,
		WallpaperTiled: tiled,
	}, nil
}

func parseTDesktopKeyValues(src string) map[string]string {
	cleaned := stripCStyleComments(src)
	out := make(map[string]string)

	// Statements are separated by newlines or semicolons.
	for _, stmt := range strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ';'
	}) {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		idx := strings.IndexByte(stmt, ':')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(stmt[:idx])
		val := strings.TrimSpace(stmt[idx+1:])
		if key != "" && val != "" {
			out[key] = val
		}
	}
	return out
}

func stripCStyleComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	n := len(s)
	for i := 0; i < n; i++ {
		if i+1 < n && s[i] == '/' && s[i+1] == '/' {
			for i < n && s[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
			continue
		}
		if i+1 < n && s[i] == '/' && s[i+1] == '*' {
			i += 2
			for i+1 < n && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func resolveTDesktopValue(key string, raw map[string]string, cache map[string]core.Color, depth int) (core.Color, bool) {
	if col, ok := cache[key]; ok {
		return col, true
	}
	if depth > 16 {
		return 0, false
	}
	val, ok := raw[key]
	if !ok {
		return 0, false
	}
	if strings.HasPrefix(val, "#") {
		col, err := parseTDesktopHex(val)
		if err != nil {
			return 0, false
		}
		cache[key] = col
		return col, true
	}
	// Variable reference (e.g. windowBg: COLOR_DARK;)
	if col, ok := resolveTDesktopValue(val, raw, cache, depth+1); ok {
		cache[key] = col
		return col, true
	}
	return 0, false
}

// parseTDesktopHex parses #RRGGBB or #RRGGBBAA (alpha at the end, as used by tdesktop).
func parseTDesktopHex(s string) (core.Color, error) {
	hexStr := strings.TrimPrefix(strings.TrimSpace(s), "#")
	switch len(hexStr) {
	case 6:
		v, err := strconv.ParseUint(hexStr, 16, 32)
		if err != nil {
			return 0, err
		}
		return core.RGB(uint32(v)), nil
	case 8:
		v, err := strconv.ParseUint(hexStr, 16, 32)
		if err != nil {
			return 0, err
		}
		rgb := uint32(v >> 8)
		alpha := float32(v&0xff) / 255.0
		return core.RGBA(rgb, alpha), nil
	default:
		return 0, fmt.Errorf("invalid tdesktop hex color %q", s)
	}
}

// ParseATTheme parses a Telegram Android .attheme file.
// It supports key=value lines with signed 32-bit ARGB integers or #AARRGGBB/#RRGGBB
// hex strings, and extracts optional wallpaper bytes between WPS and WPE markers.
func ParseATTheme(data []byte) (*TelegramTheme, error) {
	if len(data) == 0 {
		return nil, errors.New("empty attheme")
	}

	colors := make(map[string]core.Color)
	var wallpaper []byte

	// Split off optional WPS ... WPE binary wallpaper section if present.
	colorSection := data
	if idx := bytes.Index(data, []byte("\nWPS")); idx >= 0 {
		colorSection = data[:idx]
		rest := data[idx+4:]
		rest = bytes.TrimLeft(rest, "\r\n")
		if end := bytes.Index(rest, []byte("WPE")); end >= 0 {
			wallpaper = bytes.Clone(rest[:end])
		} else if len(rest) > 0 {
			wallpaper = bytes.Clone(rest)
		}
	} else if bytes.HasPrefix(data, []byte("WPS")) {
		colorSection = nil
	}

	scanner := bufio.NewScanner(bytes.NewReader(colorSection))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if line == "WPS" {
			break
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key == "" || val == "" {
			continue
		}
		if col, err := parseATColor(val); err == nil {
			colors[key] = col
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(colors) == 0 {
		return nil, errors.New("no valid colors found in attheme")
	}

	isDark := false
	if bg, ok := colors["windowBackgroundWhite"]; ok {
		isDark = isColorDark(bg)
	} else if bg, ok := colors["windowBackgroundGray"]; ok {
		isDark = isColorDark(bg)
	}

	return &TelegramTheme{
		Format:    FormatAndroid,
		IsDark:    isDark,
		Colors:    colors,
		Wallpaper: wallpaper,
	}, nil
}

// parseATColor parses a signed 32-bit ARGB integer or #AARRGGBB / #RRGGBB hex string.
func parseATColor(s string) (core.Color, error) {
	if strings.HasPrefix(s, "#") {
		hexStr := strings.TrimPrefix(s, "#")
		switch len(hexStr) {
		case 6:
			v, err := strconv.ParseUint(hexStr, 16, 32)
			if err != nil {
				return 0, err
			}
			return core.RGB(uint32(v)), nil
		case 8:
			v, err := strconv.ParseUint(hexStr, 16, 32)
			if err != nil {
				return 0, err
			}
			a := float32((v>>24)&0xff) / 255.0
			rgb := uint32(v & 0x00ffffff)
			return core.RGBA(rgb, a), nil
		default:
			return 0, fmt.Errorf("invalid attheme hex %q", s)
		}
	}

	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	u := uint32(int32(n))
	a := float32((u>>24)&0xff) / 255.0
	rgb := u & 0x00ffffff
	return core.RGBA(rgb, a), nil
}

// ToConfig converts the parsed TelegramTheme into a Larkite Config, replacing
// either the Dark or Light palette (based on IsDark) while preserving defaults
// for the opposite appearance.
func (t *TelegramTheme) ToConfig() Config {
	cfg := DefaultConfig()
	if t == nil {
		return cfg
	}
	if t.IsDark {
		cfg.Dark = t.ToPalette(cfg.Dark)
	} else {
		cfg.Light = t.ToPalette(cfg.Light)
	}
	return cfg
}

// ToPalette maps the TelegramTheme's color keys onto a Larkite Palette,
// falling back to base for any unmapped roles.
func (t *TelegramTheme) ToPalette(base Palette) Palette {
	p := base
	if t == nil {
		return p
	}

	pick := func(keys ...string) (core.Color, bool) {
		for _, k := range keys {
			if c, ok := t.Colors[k]; ok {
				return c, true
			}
		}
		return 0, false
	}

	if t.Format == FormatAndroid {
		if c, ok := pick("windowBackgroundWhite"); ok {
			p.Background = c
			p.Surface = c
			p.Raised = c
		}
		if c, ok := pick("windowBackgroundGray", "chat_inBubble"); ok {
			p.Inset = c
			p.Field = c
		}
		if c, ok := pick("listSelectorSDK21", "windowBackgroundGray"); ok {
			p.SurfaceHover = c
		}
		if c, ok := pick("windowBackgroundWhiteBlackText", "chat_messageTextIn"); ok {
			p.Text = c
			p.Light = c
		}
		if c, ok := pick("windowBackgroundWhiteGrayText", "windowBackgroundWhiteGrayText2", "chats_message"); ok {
			p.TextMuted = c
			p.Faint = c.Faded(0.75)
		}
		if c, ok := pick("windowBackgroundWhiteBlueText", "actionBarDefault", "chats_actionBackground"); ok {
			p.Accent = c
			p.AccentFill = c
			p.AccentHover = c.Faded(0.9)
			p.AccentPressed = c.Faded(0.8)
			p.Selection = ui.Alpha(c, 0.22)
			p.Focus = ui.Alpha(c, 0.55)
			p.FocusRing = ui.Alpha(c, 0.50)
			p.AccentTint = ui.Alpha(c, 0.14)
		}
		if c, ok := pick("chats_actionIcon", "actionBarDefaultTitle"); ok {
			p.AccentText = c
		}
		if c, ok := pick("divider"); ok {
			p.Line = c
			p.Border = c
			p.FieldBorder = c
		}
		if c, ok := pick("windowBackgroundWhiteRedText", "windowBackgroundWhiteRedText2"); ok {
			p.Danger = c
			p.Down = c
		}
	} else {
		// Telegram Desktop (.tdesktop-theme)
		if c, ok := pick("windowBg"); ok {
			p.Background = c
			p.Surface = c
		}
		if c, ok := pick("dialogsBg", "menuBg", "msgInBg"); ok {
			p.Surface = c
			p.Raised = c
		}
		if c, ok := pick("dialogsBg", "windowBgOver"); ok {
			p.Inset = c
			p.Field = c
		}
		if c, ok := pick("windowBgOver", "menuBgOver", "dialogsBgOver"); ok {
			p.SurfaceHover = c
		}
		if c, ok := pick("windowBgRipple", "activeButtonBgRipple"); ok {
			p.SurfacePressed = c
		}
		if c, ok := pick("windowFg", "windowBoldFg"); ok {
			p.Text = c
			p.Light = c
			p.Code = c
		}
		if c, ok := pick("windowSubTextFg", "windowSubTextFgOver"); ok {
			p.TextMuted = c
			p.Faint = c.Faded(0.72)
		}
		if c, ok := pick("windowActiveTextFg", "activeButtonBg", "windowBgActive"); ok {
			p.Accent = c
		}
		if c, ok := pick("activeButtonBg", "windowBgActive", "dialogsBgActive"); ok {
			p.AccentFill = c
		}
		if c, ok := pick("activeButtonBgOver"); ok {
			p.AccentHover = c
		}
		if c, ok := pick("activeButtonBgRipple"); ok {
			p.AccentPressed = c
		}
		if c, ok := pick("activeButtonFg", "windowFgActive"); ok {
			p.AccentText = c
		}
		if c, ok := pick("menuSeparatorFg", "windowShadowFg"); ok {
			p.Line = c
			p.Border = p.Text.Faded(0.16)
			p.FieldBorder = p.Border
		}
		if c, ok := pick("scrollBarBg"); ok {
			p.Scrollbar = c
		}
		if c, ok := pick("attentionButtonFg"); ok {
			p.Danger = c
			p.Down = c
		}
		p.Selection = ui.Alpha(p.Accent, 0.24)
		p.Focus = ui.Alpha(p.Accent, 0.55)
		p.FocusRing = ui.Alpha(p.Accent, 0.50)
		p.AccentTint = ui.Alpha(p.Accent, 0.14)
	}

	p.GlassSurface = ui.Alpha(p.Surface, 0.78)
	p.GlassHeader = ui.Alpha(p.Surface, 0.65)
	p.TrackMuted = ui.Alpha(p.TextMuted, 0.14)
	p.SidebarHover = p.SurfaceHover
	if t.Format == FormatTDesktop {
		if c, ok := pick("dialogsBgOver", "windowBgOver"); ok {
			p.SidebarHover = c
		}
		if c, ok := pick("dialogsBgActive", "windowBgActive", "activeButtonBg"); ok {
			p.SidebarSelected = c
		} else {
			p.SidebarSelected = p.AccentFill
		}
		if c, ok := pick("dialogsNameFgActive", "windowFgActive", "activeButtonFg"); ok {
			p.SidebarSelectedText = c
			p.SidebarSelectedMute = ui.Alpha(c, 0.80)
		} else {
			p.SidebarSelectedText = p.AccentText
			p.SidebarSelectedMute = ui.Alpha(p.AccentText, 0.80)
		}
	} else {
		p.SidebarSelected = p.AccentFill
		p.SidebarSelectedText = p.AccentText
		p.SidebarSelectedMute = ui.Alpha(p.AccentText, 0.80)
	}
	return p
}

func isColorDark(c core.Color) bool {
	r := float64(uint8(c>>24)) / 255.0
	g := float64(uint8(c>>16)) / 255.0
	b := float64(uint8(c>>8)) / 255.0
	luminance := 0.2126*r + 0.7152*g + 0.0722*b
	return luminance < 0.5
}
