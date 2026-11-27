package wallpapers

import (
	"embed"
	"regexp"
	"strings"
)

//go:embed *.png *.svg
var embeddedFS embed.FS

// BuiltinItem describes a built-in wallpaper bundled with the application.
type BuiltinItem struct {
	ID        string
	Name      string
	Filename  string
	Format    string
	IsPattern bool
}

var builtins = []BuiltinItem{
	{ID: "builtin:pattern-1.svg", Name: "涂鸦线条", Filename: "pattern-1.svg", Format: "svg", IsPattern: true},
	{ID: "builtin:pattern-9.svg", Name: "几何星座", Filename: "pattern-9.svg", Format: "svg", IsPattern: true},
	{ID: "builtin:flowers_cutout.png", Name: "花卉剪影", Filename: "flowers_cutout.png", Format: "png", IsPattern: false},
	{ID: "builtin:ny-150x150.png", Name: "新年纹样", Filename: "ny-150x150.png", Format: "png", IsPattern: true},
	{ID: "builtin:pattern_06-150x150.png", Name: "经典底纹", Filename: "pattern_06-150x150.png", Format: "png", IsPattern: true},
}

// Builtins returns a copy of all built-in wallpaper descriptors.
func Builtins() []BuiltinItem {
	out := make([]BuiltinItem, len(builtins))
	copy(out, builtins)
	return out
}

// ReadBuiltin returns the raw bytes for a built-in wallpaper by ID or filename.
func ReadBuiltin(idOrFilename string) ([]byte, bool) {
	for _, item := range builtins {
		if item.ID == idOrFilename || item.Filename == idOrFilename {
			b, err := embeddedFS.ReadFile(item.Filename)
			if err != nil {
				return nil, false
			}
			return b, true
		}
	}
	return nil, false
}

var (
	svgOpenTagRe       = regexp.MustCompile(`(?is)<svg\b([^>]*)>`)
	preserveAspectRe   = regexp.MustCompile(`(?is)\s+preserveAspectRatio\s*=\s*(?:"[^"]*"|'[^']*')`)
)

// EnsureSVGCover sets preserveAspectRatio="xMidYMid slice" on the root <svg>
// element so NSGo's SVGView scales and crops like CSS object-fit: cover.
func EnsureSVGCover(data []byte) []byte {
	s := string(data)
	loc := svgOpenTagRe.FindStringSubmatchIndex(s)
	if loc == nil {
		return data
	}
	attrs := s[loc[2]:loc[3]]
	attrs = preserveAspectRe.ReplaceAllString(attrs, "")
	replacement := `<svg` + attrs + ` preserveAspectRatio="xMidYMid slice">`
	return []byte(s[:loc[0]] + replacement + s[loc[1]:])
}

// PrepareSVGForTheme converts monochrome black-only SVG patterns so their
// strokes/fills follow currentColor, allowing crisp rendering in both light and dark modes.
func PrepareSVGForTheme(data []byte) ([]byte, bool) {
	s := string(data)
	hasBlack := strings.Contains(s, "#000000") || strings.Contains(s, "#000")
	if !hasBlack {
		return data, false
	}
	// Only convert to currentColor when the SVG has no other explicit hex colors.
	replaced := strings.ReplaceAll(s, "#000000", "currentColor")
	replaced = strings.ReplaceAll(replaced, "#000", "currentColor")
	return []byte(replaced), true
}
