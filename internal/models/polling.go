package models

import (
	"fmt"
	"time"
)

const (
	MinPollingIntervalSeconds     = 2
	MaxPollingIntervalSeconds     = 300
	DefaultActivePollingSeconds   = 5
	DefaultBackgroundPollSeconds  = 30
	DefaultChatListPollSeconds    = 15
)

// PollingConfig configures adaptive message and chat list polling intervals.
type PollingConfig struct {
	// Enabled controls whether automatic background/foreground polling is active.
	Enabled bool `json:"enabled"`
	// ActiveIntervalSeconds is the polling interval (seconds) when the app is active in foreground.
	ActiveIntervalSeconds int `json:"active_interval_seconds"`
	// BackgroundIntervalSeconds is the slower polling interval (seconds) when minimized or backgrounded.
	BackgroundIntervalSeconds int `json:"background_interval_seconds"`
	// ChatListIntervalSeconds is the minimum interval (seconds) between chat-list discovery polls.
	ChatListIntervalSeconds int `json:"chat_list_interval_seconds"`
	// CheckTopInactiveChats limits how many recently-active non-selected chats are incrementally
	// checked for new messages per chat-list poll cycle (0 = only check active chat).
	CheckTopInactiveChats int `json:"check_top_inactive_chats"`
}

// DefaultPollingConfig returns balanced polling defaults designed to stay responsive
// while keeping Feishu OpenAPI request volume low.
func DefaultPollingConfig() PollingConfig {
	return PollingConfig{
		Enabled:                   true,
		ActiveIntervalSeconds:     DefaultActivePollingSeconds,
		BackgroundIntervalSeconds: DefaultBackgroundPollSeconds,
		ChatListIntervalSeconds:   DefaultChatListPollSeconds,
		CheckTopInactiveChats:     3,
	}
}

// Normalize clamps PollingConfig fields into safe ranges.
func (c PollingConfig) Normalize() PollingConfig {
	if c.ActiveIntervalSeconds <= 0 {
		c.ActiveIntervalSeconds = DefaultActivePollingSeconds
	}
	if c.ActiveIntervalSeconds < MinPollingIntervalSeconds {
		c.ActiveIntervalSeconds = MinPollingIntervalSeconds
	}
	if c.ActiveIntervalSeconds > MaxPollingIntervalSeconds {
		c.ActiveIntervalSeconds = MaxPollingIntervalSeconds
	}

	if c.BackgroundIntervalSeconds <= 0 {
		c.BackgroundIntervalSeconds = DefaultBackgroundPollSeconds
	}
	if c.BackgroundIntervalSeconds < c.ActiveIntervalSeconds {
		c.BackgroundIntervalSeconds = c.ActiveIntervalSeconds
	}
	if c.BackgroundIntervalSeconds > MaxPollingIntervalSeconds {
		c.BackgroundIntervalSeconds = MaxPollingIntervalSeconds
	}

	if c.ChatListIntervalSeconds <= 0 {
		c.ChatListIntervalSeconds = max(DefaultChatListPollSeconds, c.ActiveIntervalSeconds*2)
	}
	if c.ChatListIntervalSeconds < c.ActiveIntervalSeconds {
		c.ChatListIntervalSeconds = c.ActiveIntervalSeconds
	}
	if c.ChatListIntervalSeconds > MaxPollingIntervalSeconds {
		c.ChatListIntervalSeconds = MaxPollingIntervalSeconds
	}

	if c.CheckTopInactiveChats < 0 {
		c.CheckTopInactiveChats = 0
	}
	if c.CheckTopInactiveChats > 10 {
		c.CheckTopInactiveChats = 10
	}
	return c
}

// ActiveInterval returns the normalized foreground polling duration.
func (c PollingConfig) ActiveInterval() time.Duration {
	return time.Duration(c.Normalize().ActiveIntervalSeconds) * time.Second
}

// BackgroundInterval returns the normalized background polling duration.
func (c PollingConfig) BackgroundInterval() time.Duration {
	return time.Duration(c.Normalize().BackgroundIntervalSeconds) * time.Second
}

// ChatListInterval returns the normalized chat-list polling duration.
func (c PollingConfig) ChatListInterval() time.Duration {
	return time.Duration(c.Normalize().ChatListIntervalSeconds) * time.Second
}

// Summary returns a short human-readable status string for Settings rows.
func (c PollingConfig) Summary() string {
	n := c.Normalize()
	if !n.Enabled {
		return "已关闭"
	}
	return fmt.Sprintf("每 %d 秒", n.ActiveIntervalSeconds)
}
