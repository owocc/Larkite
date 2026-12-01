package state

import (
	"fmt"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAccountMessagesCacheIsolationAndTrim(t *testing.T) {
	var s *AppState
	_ = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = NewAppState(cx)
		return core.View{}
	})

	s.setAccountMessagesCache("acc_1", "chat_1", []models.MessageItem{{MessageID: "m1_a1"}})
	s.setAccountMessagesCache("acc_2", "chat_1", []models.MessageItem{{MessageID: "m1_a2"}})

	got1 := s.getAccountMessagesCache("acc_1", "chat_1")
	got2 := s.getAccountMessagesCache("acc_2", "chat_1")
	if len(got1) != 1 || got1[0].MessageID != "m1_a1" {
		t.Fatalf("unexpected acc_1 cache: %+v", got1)
	}
	if len(got2) != 1 || got2[0].MessageID != "m1_a2" {
		t.Fatalf("unexpected acc_2 cache: %+v", got2)
	}

	s.clearAccountMessagesCache("acc_1")
	if got := s.getAccountMessagesCache("acc_1", "chat_1"); len(got) != 0 {
		t.Fatalf("expected acc_1 cache cleared, got %+v", got)
	}
	if got := s.getAccountMessagesCache("acc_2", "chat_1"); len(got) != 1 {
		t.Fatalf("expected acc_2 cache preserved, got %+v", got)
	}

	// Verify tail trimming keeps latest maxInMemoryChatMessages messages
	many := make([]models.MessageItem, maxInMemoryChatMessages+25)
	for i := range many {
		many[i] = models.MessageItem{MessageID: fmt.Sprintf("m_%d", i)}
	}
	s.setAccountMessagesCache("acc_2", "chat_2", many)
	trimmed := s.getAccountMessagesCache("acc_2", "chat_2")
	if len(trimmed) != maxInMemoryChatMessages {
		t.Fatalf("expected %d cached messages, got %d", maxInMemoryChatMessages, len(trimmed))
	}
	if trimmed[0].MessageID != "m_25" || trimmed[len(trimmed)-1].MessageID != fmt.Sprintf("m_%d", len(many)-1) {
		t.Fatalf("unexpected trim window: first=%s last=%s", trimmed[0].MessageID, trimmed[len(trimmed)-1].MessageID)
	}
}

func TestIsActiveMessageRequestGuardsCrossChatAndAccount(t *testing.T) {
	var s *AppState
	_ = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = NewAppState(cx)
		return core.View{}
	})

	s.ActiveAccountID.Set("acc_1")
	s.SelectedChat.Set(&models.ChatItem{ChatID: "chat_b"})
	oldSeq := s.messageLoadSeq.Add(1)
	seq := s.messageLoadSeq.Add(1)

	if !s.isActiveMessageRequest("acc_1", "chat_b", "chat_b", true, seq) {
		t.Fatalf("expected matching active request to pass")
	}
	if s.isActiveMessageRequest("acc_1", "chat_a", "chat_a", true, seq) {
		t.Fatalf("expected stale chat_a request to be rejected while viewing chat_b")
	}
	if s.isActiveMessageRequest("acc_2", "chat_b", "chat_b", true, seq) {
		t.Fatalf("expected different account request to be rejected")
	}
	if s.isActiveMessageRequest("acc_1", "chat_b", "chat_b", true, oldSeq) {
		t.Fatalf("expected superseded loadSeq request to be rejected")
	}
}
