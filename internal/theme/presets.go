package theme

import (
	"embed"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed presets/*.tdesktop-theme
var presetFS embed.FS

// PresetID identifies a built-in theme preset.
const (
	PresetDefault  = "default"
	PresetTGDay    = "tg-day"
	PresetTGNight  = "tg-night"
	PresetTGTinted = "tg-tinted"
)

// Preset describes a selectable built-in theme preset.
type Preset struct {
	ID          string
	Name        string
	Description string
	IsDark      bool
	Theme       *core.Theme
}

// BuiltinPresets returns Larkite's default theme together with the official
// Telegram Desktop presets (Day, Night, Tinted).
func BuiltinPresets() []Preset {
	presets := []Preset{
		{
			ID:          PresetDefault,
			Name:        "Larkite 默认",
			Description: "自适应系统浅色与深色的默认配色",
			Theme:       New(),
		},
	}

	tgDefs := []struct {
		id   string
		file string
		name string
		desc string
	}{
		{
			id:   PresetTGDay,
			file: "presets/telegram-day.tdesktop-theme",
			name: "Telegram Day",
			desc: "Telegram Desktop 官方经典浅色主题",
		},
		{
			id:   PresetTGNight,
			file: "presets/telegram-night.tdesktop-theme",
			name: "Telegram Night",
			desc: "Telegram Desktop 官方纯黑深色主题",
		},
		{
			id:   PresetTGTinted,
			file: "presets/telegram-tinted.tdesktop-theme",
			name: "Telegram Tinted",
			desc: "Telegram Desktop 官方深蓝灰主题",
		},
	}

	for _, def := range tgDefs {
		data, err := presetFS.ReadFile(def.file)
		if err != nil {
			continue
		}
		parsed, err := ParseTDesktopTheme(data)
		if err != nil {
			continue
		}
		presets = append(presets, Preset{
			ID:          def.id,
			Name:        def.name,
			Description: def.desc,
			IsDark:      parsed.IsDark,
			Theme:       parsed.ToConfig().Build(),
		})
	}

	return presets
}

// PresetByID returns the built-in Preset matching id, falling back to PresetDefault.
func PresetByID(id string) Preset {
	all := BuiltinPresets()
	for _, p := range all {
		if p.ID == id {
			return p
		}
	}
	return all[0]
}
