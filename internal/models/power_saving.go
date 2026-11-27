package models

// PowerSavingConfig stores user preferences for UI and chat animations.
type PowerSavingConfig struct {
	ChatAnimations      bool `json:"chat_animations"`
	InterfaceAnimations bool `json:"interface_animations"`
}

// DefaultPowerSavingConfig returns the default power saving configuration
// with both chat and interface animations enabled.
func DefaultPowerSavingConfig() PowerSavingConfig {
	return PowerSavingConfig{
		ChatAnimations:      true,
		InterfaceAnimations: true,
	}
}
