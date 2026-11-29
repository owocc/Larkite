package models

// NotificationSoundTone selects which sound plays on incoming message notifications.
type NotificationSoundTone string

const (
	SoundToneSystem NotificationSoundTone = "system"
	SoundToneNote   NotificationSoundTone = "note"
	SoundToneBamboo NotificationSoundTone = "bamboo"
	SoundToneAurora NotificationSoundTone = "aurora"
	SoundTonePop    NotificationSoundTone = "pop"
	SoundToneNone   NotificationSoundTone = "none"
)

// NotificationSoundOption describes a selectable notification tone.
type NotificationSoundOption struct {
	Tone  NotificationSoundTone
	Label string
	Desc  string
}

// AvailableNotificationSounds lists all built-in notification tone choices.
func AvailableNotificationSounds() []NotificationSoundOption {
	return []NotificationSoundOption{
		{Tone: SoundToneNote, Label: "清脆双音", Desc: "类似 Telegram 的清亮双音提示"},
		{Tone: SoundTonePop, Label: "气泡叮咚", Desc: "短促轻快的气泡提示音"},
		{Tone: SoundToneBamboo, Label: "轻盈木琴", Desc: "柔和温暖的木质叩击声"},
		{Tone: SoundToneAurora, Label: "柔和和弦", Desc: "舒缓明亮的三音和弦"},
		{Tone: SoundToneSystem, Label: "系统默认", Desc: "使用操作系统自带通知提示音"},
		{Tone: SoundToneNone, Label: "静音", Desc: "仅显示横幅，不播放声音"},
	}
}

// Label returns a Chinese display name for the tone.
func (t NotificationSoundTone) Label() string {
	for _, opt := range AvailableNotificationSounds() {
		if opt.Tone == t {
			return opt.Label
		}
	}
	return "清脆双音"
}

// NotificationConfig stores Telegram-style desktop/mobile notification & sound preferences.
type NotificationConfig struct {
	// Enabled is the master switch for system notifications.
	Enabled bool `json:"enabled"`

	// PrivateChats enables notifications for P2P (1:1) chats.
	PrivateChats bool `json:"private_chats"`
	// GroupChats enables notifications for group chats.
	GroupChats bool `json:"group_chats"`
	// MentionsAlwaysNotify delivers notifications when @mentioned even if GroupChats is off.
	MentionsAlwaysNotify bool `json:"mentions_always_notify"`

	// MuteActiveChat suppresses notifications for the currently open chat while the app is active.
	MuteActiveChat bool `json:"mute_active_chat"`
	// NotifyInForeground allows notifications for other chats while the app is in the foreground.
	NotifyInForeground bool `json:"notify_in_foreground"`

	// ShowSenderName displays the sender/chat name in the notification title.
	ShowSenderName bool `json:"show_sender_name"`
	// ShowMessagePreview displays the message content in the notification body.
	ShowMessagePreview bool `json:"show_message_preview"`

	// BadgeEnabled updates the OS dock / taskbar / launcher unread badge counter.
	BadgeEnabled bool `json:"badge_enabled"`
	// CountUnreadChats counts unread conversations instead of total unread messages in the badge.
	CountUnreadChats bool `json:"count_unread_chats"`

	// SoundEnabled controls whether notifications play a sound.
	SoundEnabled bool `json:"sound_enabled"`
	// SoundTone chooses the built-in chime or OS system default sound.
	SoundTone NotificationSoundTone `json:"sound_tone"`
	// SoundVolume controls built-in chime playback volume (0.0 to 1.0).
	SoundVolume float32 `json:"sound_volume"`
}

// DefaultNotificationConfig returns Telegram-inspired notification defaults.
func DefaultNotificationConfig() NotificationConfig {
	return NotificationConfig{
		Enabled:              true,
		PrivateChats:         true,
		GroupChats:           true,
		MentionsAlwaysNotify: true,
		MuteActiveChat:       true,
		NotifyInForeground:   true,
		ShowSenderName:       true,
		ShowMessagePreview:   true,
		BadgeEnabled:         true,
		CountUnreadChats:     false,
		SoundEnabled:         true,
		SoundTone:            SoundToneNote,
		SoundVolume:          0.8,
	}
}

// Normalize clamps and validates NotificationConfig fields.
func (c NotificationConfig) Normalize() NotificationConfig {
	switch c.SoundTone {
	case SoundToneSystem, SoundToneNote, SoundToneBamboo, SoundToneAurora, SoundTonePop, SoundToneNone:
	default:
		c.SoundTone = SoundToneNote
	}
	if c.SoundVolume <= 0 {
		c.SoundVolume = 0.8
	}
	if c.SoundVolume > 1 {
		c.SoundVolume = 1
	}
	return c
}

// Summary returns a concise status string for Settings rows.
func (c NotificationConfig) Summary() string {
	n := c.Normalize()
	if !n.Enabled {
		return "已关闭"
	}
	if !n.SoundEnabled || n.SoundTone == SoundToneNone {
		return "静音通知"
	}
	return "已开启 · " + n.SoundTone.Label()
}
