package models

// DeveloperConfig stores developer mode preferences.
type DeveloperConfig struct {
	Enabled               bool `json:"enabled"`
	CopyRawMessageEnabled bool `json:"copy_raw_message_enabled"`
	NetworkLogEnabled     bool `json:"network_log_enabled"`
	ActionLogEnabled      bool `json:"action_log_enabled"`
}

// DefaultDeveloperConfig returns the default developer configuration.
func DefaultDeveloperConfig() DeveloperConfig {
	return DeveloperConfig{
		Enabled:               false,
		CopyRawMessageEnabled: false,
		NetworkLogEnabled:     false,
		ActionLogEnabled:      false,
	}
}
