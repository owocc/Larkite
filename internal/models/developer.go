package models

// DeveloperConfig stores developer mode preferences.
type DeveloperConfig struct {
	CopyRawMessageEnabled bool `json:"copy_raw_message_enabled"`
}

// DefaultDeveloperConfig returns the default developer configuration.
func DefaultDeveloperConfig() DeveloperConfig {
	return DeveloperConfig{
		CopyRawMessageEnabled: false,
	}
}
