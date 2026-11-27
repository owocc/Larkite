package models

// ChatStyleConfig controls chat conversation appearance preferences.
type ChatStyleConfig struct {
	ShowAvatar bool `json:"show_avatar"`
}

func DefaultChatStyleConfig() ChatStyleConfig {
	return ChatStyleConfig{
		ShowAvatar: true,
	}
}
