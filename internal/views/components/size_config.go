package components

import "github.com/nsgo-dev/nsgo/core"

// SizeConfig defines the layout dimensions for encapsulated UI components.
// Zero-valued fields are ignored when passed to Merge, allowing platform
// configurations to override only the dimensions that differ.
type SizeConfig struct {
	FloatingButtonSize     core.Points
	FloatingButtonIconSize core.Points
	ToolbarButtonSize      core.Points
	ToolbarButtonIconSize  core.Points

	HeaderPillHeight core.Points

	SegmentedTabHeight    core.Points
	SidebarTabHeight      core.Points
	SidebarTabIconSize    core.Points
	SidebarTabAvatarSize  core.Points
	SidebarChatAvatarSize core.Points

	EdgeFadeHeight core.Points

	SettingsRowHeight core.Points

	SearchInputHeight     core.Points
	SearchClearButtonSize core.Points
	SearchClearIconSize   core.Points
}

// DefaultSizeConfig returns the default component dimensions used on desktop and iOS.
func DefaultSizeConfig() SizeConfig {
	return SizeConfig{
		FloatingButtonSize:     40,
		FloatingButtonIconSize: 20,
		ToolbarButtonSize:      32,
		ToolbarButtonIconSize:  18,

		HeaderPillHeight: 40,

		SegmentedTabHeight:    36,
		SidebarTabHeight:      40,
		SidebarTabIconSize:    24,
		SidebarTabAvatarSize:  30,
		SidebarChatAvatarSize: 50,

		EdgeFadeHeight: 84,

		SettingsRowHeight: 40,

		SearchInputHeight:     32,
		SearchClearButtonSize: 20,
		SearchClearIconSize:   14,
	}
}

// AndroidSizeConfig returns the Android-specific size overrides merged onto DefaultSizeConfig.
func AndroidSizeConfig() SizeConfig {
	return SizeConfig{
		FloatingButtonSize:   48,
		HeaderPillHeight:     48,
		SidebarTabHeight:     46,
		SidebarTabIconSize:   20,
		SidebarTabAvatarSize: 22,
		SettingsRowHeight:    48,
	}
}

// Merge returns a copy of c with any positive fields from override applied.
func (c SizeConfig) Merge(override SizeConfig) SizeConfig {
	if override.FloatingButtonSize > 0 {
		c.FloatingButtonSize = override.FloatingButtonSize
	}
	if override.FloatingButtonIconSize > 0 {
		c.FloatingButtonIconSize = override.FloatingButtonIconSize
	}
	if override.ToolbarButtonSize > 0 {
		c.ToolbarButtonSize = override.ToolbarButtonSize
	}
	if override.ToolbarButtonIconSize > 0 {
		c.ToolbarButtonIconSize = override.ToolbarButtonIconSize
	}
	if override.HeaderPillHeight > 0 {
		c.HeaderPillHeight = override.HeaderPillHeight
	}
	if override.SegmentedTabHeight > 0 {
		c.SegmentedTabHeight = override.SegmentedTabHeight
	}
	if override.SidebarTabHeight > 0 {
		c.SidebarTabHeight = override.SidebarTabHeight
	}
	if override.SidebarTabIconSize > 0 {
		c.SidebarTabIconSize = override.SidebarTabIconSize
	}
	if override.SidebarTabAvatarSize > 0 {
		c.SidebarTabAvatarSize = override.SidebarTabAvatarSize
	}
	if override.SidebarChatAvatarSize > 0 {
		c.SidebarChatAvatarSize = override.SidebarChatAvatarSize
	}
	if override.EdgeFadeHeight > 0 {
		c.EdgeFadeHeight = override.EdgeFadeHeight
	}
	if override.SettingsRowHeight > 0 {
		c.SettingsRowHeight = override.SettingsRowHeight
	}
	if override.SearchInputHeight > 0 {
		c.SearchInputHeight = override.SearchInputHeight
	}
	if override.SearchClearButtonSize > 0 {
		c.SearchClearButtonSize = override.SearchClearButtonSize
	}
	if override.SearchClearIconSize > 0 {
		c.SearchClearIconSize = override.SearchClearIconSize
	}
	return c
}

// CurrentSizeConfig returns DefaultSizeConfig merged with the build-target platform configuration.
func CurrentSizeConfig() SizeConfig {
	return DefaultSizeConfig().Merge(platformSizeConfigOverride())
}

// SizeConfigFor returns the effective SizeConfig for env, merging both the
// build-target platform override and runtime Android environment overrides.
func SizeConfigFor(env *core.Env) SizeConfig {
	cfg := CurrentSizeConfig()
	if env != nil && env.OS() == core.OSAndroid {
		cfg = cfg.Merge(AndroidSizeConfig())
	}
	return cfg
}
