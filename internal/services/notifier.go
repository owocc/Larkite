package services

import (
	"fmt"
	"strings"
	"sync"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
)

const notificationIDPrefix = "larkite:chat:"

// NotificationEvent describes a candidate incoming message notification.
type NotificationEvent struct {
	ChatID       string
	ChatName     string
	IsP2P        bool
	MessageID    string
	SenderName   string
	BodyPreview  string
	MentionsSelf bool
	IsActiveChat bool
	AppActive    bool
}

// ShouldDeliverNotification applies Telegram-style notification filtering rules.
func ShouldDeliverNotification(cfg models.NotificationConfig, ev NotificationEvent) bool {
	cfg = cfg.Normalize()
	if !cfg.Enabled {
		return false
	}
	if ev.AppActive {
		if ev.IsActiveChat && cfg.MuteActiveChat {
			return false
		}
		if !ev.IsActiveChat && !cfg.NotifyInForeground {
			return false
		}
	}
	if ev.IsP2P {
		return cfg.PrivateChats
	}
	if cfg.GroupChats {
		return true
	}
	return cfg.MentionsAlwaysNotify && ev.MentionsSelf
}

// BuildSystemNotification formats a NotificationEvent into a core.Notification honoring privacy preferences.
func BuildSystemNotification(cfg models.NotificationConfig, ev NotificationEvent) core.Notification {
	cfg = cfg.Normalize()
	id := notificationIDPrefix + ev.ChatID
	if ev.MessageID != "" {
		id += ":" + ev.MessageID
	}

	title := "Larkite"
	if cfg.ShowSenderName {
		if ev.IsP2P {
			if ev.SenderName != "" {
				title = ev.SenderName
			} else if ev.ChatName != "" {
				title = ev.ChatName
			}
		} else {
			if ev.ChatName != "" {
				title = ev.ChatName
			} else if ev.SenderName != "" {
				title = ev.SenderName
			}
		}
	}

	body := "你收到了一条新消息"
	if cfg.ShowMessagePreview {
		preview := strings.TrimSpace(ev.BodyPreview)
		if preview == "" {
			preview = "发来了一条消息"
		}
		if len([]rune(preview)) > 120 {
			preview = string([]rune(preview)[:120]) + "…"
		}
		if !ev.IsP2P && cfg.ShowSenderName && ev.SenderName != "" && ev.SenderName != title {
			body = fmt.Sprintf("%s: %s", ev.SenderName, preview)
		} else {
			body = preview
		}
	}

	// Only let OS play its default notification sound when SoundToneSystem is selected;
	// for built-in chimes we play our synthesized WAV via nsgo/audio to avoid double sounds.
	useSystemSound := cfg.SoundEnabled && cfg.SoundTone == models.SoundToneSystem
	return core.Notification{
		ID:     id,
		Title:  title,
		Body:   body,
		Silent: !useSystemSound,
	}
}

// ParseNotificationChatID extracts the chat ID encoded inside a Larkite notification ID.
func ParseNotificationChatID(notificationID string) string {
	if !strings.HasPrefix(notificationID, notificationIDPrefix) {
		return ""
	}
	rest := strings.TrimPrefix(notificationID, notificationIDPrefix)
	if idx := strings.IndexByte(rest, ':'); idx >= 0 {
		return rest[:idx]
	}
	return rest
}

// Notifier dispatches OS notifications, updates badge counts, and plays notification tones via nsgo/audio.
type Notifier struct {
	scope  *core.Scope
	mu     sync.Mutex
	sounds map[models.NotificationSoundTone]*audio.Sound
}

// NewNotifier creates a Notifier bound to the root NSGo scope.
func NewNotifier(cx *core.Scope) *Notifier {
	return &Notifier{
		scope:  cx,
		sounds: make(map[models.NotificationSoundTone]*audio.Sound),
	}
}

// QueryPermission queries current OS notification permission without prompting.
func (n *Notifier) QueryPermission(done func(core.NotificationPermission)) {
	if n == nil || n.scope == nil {
		if done != nil {
			done(core.NotificationsUnavailable)
		}
		return
	}
	n.scope.NotificationPermission(done)
}

// RequestPermission prompts the user for OS notification permission.
func (n *Notifier) RequestPermission(done func(core.NotificationPermission)) {
	if n == nil || n.scope == nil {
		if done != nil {
			done(core.NotificationsUnavailable)
		}
		return
	}
	n.scope.RequestNotificationPermission(done)
}

// SetBadge updates the OS dock/taskbar/launcher badge counter.
func (n *Notifier) SetBadge(count int) {
	if n == nil || n.scope == nil {
		return
	}
	if count < 0 {
		count = 0
	}
	n.scope.SetBadge(count)
}

// SendMessageNotification evaluates rules, delivers a system notification, and plays the configured tone.
// Returns true if the notification passed filtering and was dispatched.
func (n *Notifier) SendMessageNotification(cfg models.NotificationConfig, ev NotificationEvent, done func(shown bool)) bool {
	if n == nil || n.scope == nil {
		return false
	}
	cfg = cfg.Normalize()
	if !ShouldDeliverNotification(cfg, ev) {
		return false
	}
	notif := BuildSystemNotification(cfg, ev)
	_ = n.scope.ShowNotification(notif, done)
	if cfg.SoundEnabled && cfg.SoundTone != models.SoundToneNone && cfg.SoundTone != models.SoundToneSystem {
		n.PlayTone(cfg.SoundTone, cfg.SoundVolume)
	}
	return true
}

// SendTestNotification sends an immediate test OS notification and plays the chosen tone.
func (n *Notifier) SendTestNotification(cfg models.NotificationConfig, done func(shown bool)) {
	if n == nil || n.scope == nil {
		if done != nil {
			done(false)
		}
		return
	}
	cfg = cfg.Normalize()
	useSystemSound := cfg.SoundEnabled && cfg.SoundTone == models.SoundToneSystem
	body := "通知与提示音工作正常，新消息到达时将通过系统通知提醒您。"
	if !cfg.ShowMessagePreview {
		body = "你收到了一条新消息"
	}
	_ = n.scope.ShowNotification(core.Notification{
		ID:     "larkite:test",
		Title:  "Larkite 测试通知",
		Body:   body,
		Silent: !useSystemSound,
	}, done)
	if cfg.SoundEnabled && cfg.SoundTone != models.SoundToneNone && cfg.SoundTone != models.SoundToneSystem {
		n.PlayTone(cfg.SoundTone, cfg.SoundVolume)
	}
}

// PlayTone plays one of the built-in synthesized chimes using nsgo/audio.
func (n *Notifier) PlayTone(tone models.NotificationSoundTone, volume float32) {
	if n == nil || n.scope == nil {
		return
	}
	if tone == models.SoundToneNone || tone == models.SoundToneSystem {
		return
	}
	if !n.scope.Env().CanPlayAudio() {
		return
	}
	if volume <= 0 {
		volume = 0.8
	}
	if volume > 1 {
		volume = 1
	}

	n.mu.Lock()
	cached := n.sounds[tone]
	n.mu.Unlock()
	if cached != nil {
		cached.Play(audio.Voice{Volume: volume})
		return
	}

	wav := SynthesizeNotificationWAV(tone)
	if len(wav) == 0 {
		return
	}
	audio.LoadSound(n.scope, audio.Source{Data: wav}, func(snd *audio.Sound, err error) {
		if err != nil || snd == nil {
			return
		}
		n.mu.Lock()
		n.sounds[tone] = snd
		n.mu.Unlock()
		snd.Play(audio.Voice{Volume: volume})
	})
}

// Close releases loaded audio sounds.
func (n *Notifier) Close() {
	if n == nil {
		return
	}
	n.mu.Lock()
	sounds := n.sounds
	n.sounds = make(map[models.NotificationSoundTone]*audio.Sound)
	n.mu.Unlock()
	for _, snd := range sounds {
		if snd != nil {
			snd.Close()
		}
	}
}
