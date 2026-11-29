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

// SurfaceMaterial controls the floating chrome surface material across platforms.
type SurfaceMaterial string

const (
	MaterialSolid SurfaceMaterial = "solid"
	MaterialBlur  SurfaceMaterial = "blur"
	MaterialGlass SurfaceMaterial = "glass"
)

// AvailableMaterials returns the surface materials selectable on the given platform.
// Apple platforms support Solid and Liquid Glass; other platforms support Solid and Blur.
func AvailableMaterials(isApple bool) []SurfaceMaterial {
	if isApple {
		return []SurfaceMaterial{MaterialSolid, MaterialGlass}
	}
	return []SurfaceMaterial{MaterialSolid, MaterialBlur}
}

// GeneralConfig stores general application preferences.
type GeneralConfig struct {
	// LiquidGlass controls whether macOS 26 Liquid Glass material is enabled on floating chrome.
	LiquidGlass bool `json:"liquid_glass"`
	// Material stores the unified floating surface material (solid, blur, or glass).
	Material SurfaceMaterial `json:"material,omitempty"`
	// PredictiveBack controls whether Android predictive back gesture is enabled (defaults to true).
	PredictiveBack *bool `json:"predictive_back,omitempty"`
	// SidebarWidth stores the user's preferred expanded sidebar width in points.
	SidebarWidth float32 `json:"sidebar_width,omitempty"`
	// SidebarCollapsed stores whether the sidebar is collapsed to icon-only mode.
	SidebarCollapsed bool `json:"sidebar_collapsed,omitempty"`
}

// DefaultGeneralConfig returns the default general configuration with Liquid Glass
// and Android predictive back enabled.
func DefaultGeneralConfig() GeneralConfig {
	pb := true
	return GeneralConfig{
		LiquidGlass:    true,
		Material:       MaterialGlass,
		PredictiveBack: &pb,
		SidebarWidth:   DefaultSidebarWidth,
	}
}

// EffectiveMaterial resolves the configured surface material for the current platform,
// falling back to MaterialBlur when MaterialGlass is configured on non-Apple platforms.
func (c GeneralConfig) EffectiveMaterial(isApple bool) SurfaceMaterial {
	m := c.Material
	if m == "" {
		if c.LiquidGlass {
			m = MaterialGlass
		} else {
			m = MaterialSolid
		}
	}
	switch m {
	case MaterialSolid:
		return MaterialSolid
	case MaterialBlur:
		if isApple {
			return MaterialSolid
		}
		return MaterialBlur
	case MaterialGlass:
		if isApple {
			return MaterialGlass
		}
		return MaterialBlur
	default:
		if isApple {
			return MaterialGlass
		}
		return MaterialBlur
	}
}

// EffectivePredictiveBack reports whether Android predictive back is enabled (defaults to true).
func (c GeneralConfig) EffectivePredictiveBack() bool {
	if c.PredictiveBack == nil {
		return true
	}
	return *c.PredictiveBack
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
