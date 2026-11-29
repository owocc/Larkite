package models

// MessageAlignment controls whether outgoing messages align to the right or all messages align left.
type MessageAlignment string

const (
	MessageAlignmentLeftRight MessageAlignment = "left_right"
	MessageAlignmentLeftOnly  MessageAlignment = "left_only"
)

// ChatStyleConfig controls chat conversation and layout appearance preferences.
type ChatStyleConfig struct {
	MessageAlignment MessageAlignment `json:"message_alignment"`
	InsetLayout      bool             `json:"inset_layout"`
	SidebarTabLabels *bool            `json:"sidebar_tab_labels,omitempty"`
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

// BubbleMode reports whether outgoing messages are rendered on the right in bubble layout
// (true) or all messages align to the left (false).
func (c ChatStyleConfig) BubbleMode() bool {
	return c.Normalize().MessageAlignment != MessageAlignmentLeftOnly
}
