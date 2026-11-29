package models

const (
	// DefaultSidebarWidth is the default expanded width of the left sidebar in points.
	DefaultSidebarWidth = 290
	// MinSidebarWidth is the minimum expanded width of the left sidebar before collapsing.
	MinSidebarWidth = 220
	// MaxSidebarWidth is the maximum expanded width of the left sidebar.
	MaxSidebarWidth = 460
	// CollapsedSidebarWidth is the width of the left sidebar in icon-only mode.
	CollapsedSidebarWidth = 84
	// SidebarCollapseThreshold is the drag width threshold at which the sidebar snaps between expanded and icon-only mode.
	SidebarCollapseThreshold = 150
)

// GeneralConfig stores general application preferences.
type GeneralConfig struct {
	// LiquidGlass controls whether macOS 26 Liquid Glass material is enabled on floating chrome.
	LiquidGlass bool `json:"liquid_glass"`
	// SidebarWidth stores the user's preferred expanded sidebar width in points.
	SidebarWidth float32 `json:"sidebar_width,omitempty"`
	// SidebarCollapsed stores whether the sidebar is collapsed to icon-only mode.
	SidebarCollapsed bool `json:"sidebar_collapsed,omitempty"`
}

// DefaultGeneralConfig returns the default general configuration with Liquid Glass enabled.
func DefaultGeneralConfig() GeneralConfig {
	return GeneralConfig{
		LiquidGlass:  true,
		SidebarWidth: DefaultSidebarWidth,
	}
}

// ClampSidebarWidth clamps an expanded sidebar width into [MinSidebarWidth, MaxSidebarWidth].
func ClampSidebarWidth(w float32) float32 {
	if w <= 0 {
		return DefaultSidebarWidth
	}
	if w < MinSidebarWidth {
		return MinSidebarWidth
	}
	if w > MaxSidebarWidth {
		return MaxSidebarWidth
	}
	return w
}
