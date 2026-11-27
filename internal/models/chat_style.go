package models

// MessageAlignment controls whether outgoing messages align to the right or all messages align left.
type MessageAlignment string

const (
	MessageAlignmentLeftRight MessageAlignment = "left_right"
	MessageAlignmentLeftOnly  MessageAlignment = "left_only"
)

// ChatStyleConfig controls chat conversation and layout appearance preferences.
type ChatStyleConfig struct {
	ShowAvatar       bool             `json:"show_avatar"`
	MessageAlignment MessageAlignment `json:"message_alignment"`
	InsetLayout      bool             `json:"inset_layout"`
}

func DefaultChatStyleConfig() ChatStyleConfig {
	return ChatStyleConfig{
		ShowAvatar:       true,
		MessageAlignment: MessageAlignmentLeftRight,
	}
}

func (c ChatStyleConfig) Normalize() ChatStyleConfig {
	if c.MessageAlignment != MessageAlignmentLeftOnly {
		c.MessageAlignment = MessageAlignmentLeftRight
	}
	return c
}

// BubbleMode reports whether outgoing messages are rendered on the right in bubble layout
// (true) or all messages align to the left (false).
func (c ChatStyleConfig) BubbleMode() bool {
	return c.Normalize().MessageAlignment != MessageAlignmentLeftOnly
}
