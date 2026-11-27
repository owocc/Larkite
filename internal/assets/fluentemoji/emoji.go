package fluentemoji

import (
	"embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed catalog.json png/*.png
var assetsFS embed.FS

// Emoji describes a bundled Microsoft Fluent UI 3D emoji.
type Emoji struct {
	Name     string   `json:"name"`
	Glyph    string   `json:"glyph"`
	Group    string   `json:"group"`
	Keywords []string `json:"keywords"`
	File     string   `json:"file"`
}

// TextSegment is a slice of a string that is either plain text or a matched Fluent UI emoji glyph.
type TextSegment struct {
	Text    string
	IsEmoji bool
	Glyph   string
}

var (
	loadOnce sync.Once
	catalog  []Emoji
	byGlyph  map[string][]byte
	maxLen   int
)

func initCatalog() {
	loadOnce.Do(func() {
		byGlyph = make(map[string][]byte)
		raw, err := assetsFS.ReadFile("catalog.json")
		if err != nil {
			return
		}
		var items []Emoji
		if err := json.Unmarshal(raw, &items); err != nil {
			return
		}
		for _, it := range items {
			if it.Glyph == "" || it.File == "" {
				continue
			}
			pngBytes, err := assetsFS.ReadFile("png/" + it.File)
			if err != nil || len(pngBytes) == 0 {
				continue
			}
			catalog = append(catalog, it)
			byGlyph[it.Glyph] = pngBytes
			if len(it.Glyph) > maxLen {
				maxLen = len(it.Glyph)
			}
			stripped := strings.ReplaceAll(it.Glyph, "\ufe0f", "")
			if stripped != "" && stripped != it.Glyph {
				byGlyph[stripped] = pngBytes
			}
		}
	})
}

// All returns the full list of bundled Fluent UI 3D emojis.
func All() []Emoji {
	initCatalog()
	return catalog
}

// PNG returns the embedded Fluent UI 3D PNG bytes for the given Unicode emoji glyph, or nil.
func PNG(glyph string) []byte {
	initCatalog()
	if data, ok := byGlyph[glyph]; ok {
		return data
	}
	stripped := strings.ReplaceAll(glyph, "\ufe0f", "")
	return byGlyph[stripped]
}

// Search returns emojis matching the query against name or keywords.
func Search(query string) []Emoji {
	initCatalog()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return catalog
	}
	var out []Emoji
	for _, em := range catalog {
		if strings.Contains(strings.ToLower(em.Name), q) || strings.Contains(strings.ToLower(em.Group), q) {
			out = append(out, em)
			continue
		}
		for _, kw := range em.Keywords {
			if strings.Contains(strings.ToLower(kw), q) {
				out = append(out, em)
				break
			}
		}
	}
	return out
}

// SplitTextWithEmojis splits text into plain text and matched Fluent UI emoji segments.
func SplitTextWithEmojis(text string) []TextSegment {
	initCatalog()
	if text == "" || len(byGlyph) == 0 {
		return []TextSegment{{Text: text}}
	}
	var out []TextSegment
	var plain strings.Builder
	flushPlain := func() {
		if plain.Len() > 0 {
			out = append(out, TextSegment{Text: plain.String()})
			plain.Reset()
		}
	}

	i := 0
	for i < len(text) {
		matched := ""
		limit := min(len(text), i+maxLen+4)
		for end := limit; end > i; end-- {
			sub := text[i:end]
			if _, ok := byGlyph[sub]; ok {
				matched = sub
				break
			}
		}
		if matched != "" {
			flushPlain()
			out = append(out, TextSegment{Text: matched, IsEmoji: true, Glyph: matched})
			i += len(matched)
			continue
		}
		// Advance by one UTF-8 rune
		_, size := decodeRuneAt(text, i)
		plain.WriteString(text[i : i+size])
		i += size
	}
	flushPlain()
	return out
}

func decodeRuneAt(s string, i int) (rune, int) {
	if i >= len(s) {
		return 0, 0
	}
	b := s[i]
	if b < 0x80 {
		return rune(b), 1
	}
	for _, r := range s[i:] {
		return r, len(string(r))
	}
	return 0, 1
}
