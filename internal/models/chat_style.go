package models

// MessageAlignment controls whether outgoing messages align to the right or all messages align left.
type MessageAlignment string

const (
	MessageAlignmentLeftRight MessageAlignment = "left_right"
	MessageAlignmentLeftOnly  MessageAlignment = "left_only"
)

// ChatStyleConfig controls chat conversation appearance preferences.
type ChatStyleConfig struct {
	ShowAvatar       bool             `json:"show_avatar"`
	MessageAlignment MessageAlignment `json:"message_alignment"`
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
