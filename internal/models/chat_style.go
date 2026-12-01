package models

// MessageAlignment controls whether outgoing messages align to the right or all messages align left.
type MessageAlignment string

const (
	MessageAlignmentLeftRight MessageAlignment = "left_right"
	MessageAlignmentLeftOnly  MessageAlignment = "left_only"
)

const (
	// DefaultPanelCornerRadius is the default corner radius in points for inset layout cards.
	DefaultPanelCornerRadius float32 = 14
	// MinPanelCornerRadius is the minimum configurable corner radius for inset layout cards.
	MinPanelCornerRadius float32 = 0
	// MaxPanelCornerRadius is the maximum configurable corner radius for inset layout cards.
	MaxPanelCornerRadius float32 = 28
)

// ChatStyleConfig controls chat conversation and layout appearance preferences.
type ChatStyleConfig struct {
	MessageAlignment  MessageAlignment `json:"message_alignment"`
	InsetLayout       bool             `json:"inset_layout"`
	CenterInset       bool             `json:"center_inset"`
	RightPanelInset   bool             `json:"right_panel_inset"`
	PanelCornerRadius *float32         `json:"panel_corner_radius,omitempty"`
	SidebarTabLabels  *bool            `json:"sidebar_tab_labels,omitempty"`
}

func DefaultChatStyleConfig() ChatStyleConfig {
	return ChatStyleConfig{
		MessageAlignment: MessageAlignmentLeftRight,
	}
}

func (c ChatStyleConfig) Normalize() ChatStyleConfig {
	if c.MessageAlignment != MessageAlignmentLeftOnly {
		c.MessageAlignment = MessageAlignmentLeftRight
	}
	return c
}

// EffectiveSidebarTabLabels reports whether bottom sidebar tabs should display text labels.
// When unset, it defaults to true on Android and false on other platforms.
func (c ChatStyleConfig) EffectiveSidebarTabLabels(isAndroid bool) bool {
	if c.SidebarTabLabels != nil {
		return *c.SidebarTabLabels
	}
	return isAndroid
}

// ClampPanelCornerRadius clamps a panel corner radius to [MinPanelCornerRadius, MaxPanelCornerRadius].
func ClampPanelCornerRadius(v float32) float32 {
	if v < MinPanelCornerRadius {
		return MinPanelCornerRadius
	}
	if v > MaxPanelCornerRadius {
		return MaxPanelCornerRadius
	}
	return v
}

// EffectivePanelCornerRadius returns the configured panel corner radius, or DefaultPanelCornerRadius when unset.
func (c ChatStyleConfig) EffectivePanelCornerRadius() float32 {
	if c.PanelCornerRadius == nil {
		return DefaultPanelCornerRadius
	}
	return ClampPanelCornerRadius(*c.PanelCornerRadius)
}

// BubbleMode reports whether outgoing messages are rendered on the right in bubble layout
// (true) or all messages align to the left (false).
func (c ChatStyleConfig) BubbleMode() bool {
	return c.Normalize().MessageAlignment != MessageAlignmentLeftOnly
}
