package services

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
)

func TestSynthesizeNotificationWAV(t *testing.T) {
	for _, tone := range []models.NotificationSoundTone{
		models.SoundToneNote,
		models.SoundTonePop,
		models.SoundToneBamboo,
		models.SoundToneAurora,
	} {
		wav := SynthesizeNotificationWAV(tone)
		if len(wav) <= 44 {
			t.Fatalf("SynthesizeNotificationWAV(%s) produced too few bytes: %d", tone, len(wav))
		}
		if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
			t.Fatalf("SynthesizeNotificationWAV(%s) invalid WAV header: %q", tone, string(wav[0:12]))
		}
	}
	if wav := SynthesizeNotificationWAV(models.SoundToneNone); wav != nil {
		t.Fatalf("expected nil WAV for SoundToneNone, got %d bytes", len(wav))
	}
	if wav := SynthesizeNotificationWAV(models.SoundToneSystem); wav != nil {
		t.Fatalf("expected nil WAV for SoundToneSystem, got %d bytes", len(wav))
	}
}

func TestNotificationRulesAndFormatting(t *testing.T) {
	cfg := models.DefaultNotificationConfig()

	// Active chat muted while app active.
	ev := NotificationEvent{
		ChatID:       "oc_1",
		ChatName:     "研发群",
		IsP2P:        false,
		MessageID:    "om_10",
		SenderName:   "张三",
		BodyPreview:  "大家好，发布完成了",
		IsActiveChat: true,
		AppActive:    true,
	}
	if ShouldDeliverNotification(cfg, ev) {
		t.Fatal("expected active chat to be suppressed when MuteActiveChat=true and AppActive=true")
	}

	// Same chat when app is in background should notify.
	ev.AppActive = false
	if !ShouldDeliverNotification(cfg, ev) {
		t.Fatal("expected notification when app is in background")
	}

	// Group muted, but @mention should override when MentionsAlwaysNotify=true.
	cfg.GroupChats = false
	cfg.MentionsAlwaysNotify = true
	if ShouldDeliverNotification(cfg, ev) {
		t.Fatal("expected group notification without mention to be suppressed when GroupChats=false")
	}
	ev.MentionsSelf = true
	if !ShouldDeliverNotification(cfg, ev) {
		t.Fatal("expected @mention to override muted GroupChats")
	}

	// Privacy redaction when ShowMessagePreview=false and ShowSenderName=false.
	cfg.ShowSenderName = false
	cfg.ShowMessagePreview = false
	n := BuildSystemNotification(cfg, ev)
	if n.Title != "Larkite" {
		t.Fatalf("expected redacted title Larkite, got %q", n.Title)
	}
	if n.Body != "你收到了一条新消息" {
		t.Fatalf("expected redacted body, got %q", n.Body)
	}
	if gotChat := ParseNotificationChatID(n.ID); gotChat != "oc_1" {
		t.Fatalf("ParseNotificationChatID(%q) = %q, want oc_1", n.ID, gotChat)
	}
	// Built-in tone sets Silent=true on OS notification so audio.Sound plays without double beep.
	if !n.Silent {
		t.Fatalf("expected Silent=true when using built-in tone %s", cfg.SoundTone)
	}

	// System sound sets Silent=false.
	cfg.SoundTone = models.SoundToneSystem
	nSys := BuildSystemNotification(cfg, ev)
	if nSys.Silent {
		t.Fatalf("expected Silent=false when SoundToneSystem is enabled")
	}
}
