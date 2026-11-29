package models

// GeneralConfig stores general application preferences.
type GeneralConfig struct {
	// LiquidGlass controls whether macOS 26 Liquid Glass material is enabled on floating chrome.
	LiquidGlass bool `json:"liquid_glass"`
}

// DefaultGeneralConfig returns the default general configuration with Liquid Glass enabled.
func DefaultGeneralConfig() GeneralConfig {
	return GeneralConfig{
		LiquidGlass: true,
	}
}
