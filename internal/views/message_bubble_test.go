package views

import (
	"fmt"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func testMessage(id, senderID, text string, at time.Time) models.MessageItem {
	return models.MessageItem{
		MessageID:  id,
		MsgType:    "text",
		CreateTime: fmt.Sprintf("%d", at.UnixMilli()),
		Sender:     &models.MessageSender{ID: senderID, SenderName: senderID},
		Body:       &models.MessageBody{Content: fmt.Sprintf(`{"text":%q}`, text)},
	}
}

func TestComputeBubbleClusterPosition(t *testing.T) {
	base := time.Date(2026, 11, 27, 17, 52, 0, 0, time.Local)
	msgs := []models.MessageItem{
		testMessage("m1", "u1", "first", base),
		testMessage("m2", "u1", "middle", base.Add(2*time.Minute)),
		testMessage("m3", "u1", "last", base.Add(3*time.Minute)),
		testMessage("m4", "u2", "other", base.Add(4*time.Minute)),
		testMessage("m5", "u1", "after gap", base.Add(20*time.Minute)),
		{MessageID: "m6", MsgType: "text", CreateTime: fmt.Sprintf("%d", base.Add(21*time.Minute).UnixMilli())},
	}

	want := []bubbleClusterPosition{
		bubbleFirst,
		bubbleMiddle,
		bubbleLast,
		bubbleSingle,
		bubbleSingle,
		bubbleSingle,
	}
	for i, w := range want {
		if got := computeBubbleClusterPosition(msgs, i); got != w {
			t.Errorf("index %d: got %v, want %v", i, got, w)
		}
	}
}

func TestMessageBubbleTailAndGroupingUI(t *testing.T) {
	base := time.Date(2026, 11, 27, 17, 52, 0, 0, time.Local)
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_group",
			ChatMode: "group",
			Name:     "Test Group",
		})
		appState.MemberNameIndex.Set(map[string]string{
			"u1": "rui cheng",
			"u2": "小莫 Evan",
		})
		appState.Messages.Set([]models.MessageItem{
			testMessage("m1", "u1", "对，你持有域名就行", base),
			testMessage("m2", "u1", "给我分配一个呗", base.Add(2*time.Minute)),
			testMessage("m3", "u1", "也可以找vllm这种项目", base.Add(3*time.Minute)),
			testMessage("m4", "u2", "嗯，得找@oneo", base.Add(4*time.Minute)),
			testMessage("m5", "self", "收到", base.Add(5*time.Minute)),
			testMessage("m6", "self", "马上处理", base.Add(6*time.Minute)),
		})

		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(780), Gap: 4},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	// Only first message of consecutive group shows sender header
	if !app.Exists("msg-sender-m1") {
		t.Fatalf("expected sender header on first message m1")
	}
	if app.Exists("msg-sender-m2") || app.Exists("msg-sender-m3") {
		t.Fatalf("expected no sender header on consecutive messages m2, m3")
	}
	if !app.Exists("msg-sender-m4") {
		t.Fatalf("expected sender header on single message m4")
	}
	if app.Exists("msg-sender-m5") || app.Exists("msg-sender-m6") {
		t.Fatalf("expected no sender header on self messages")
	}

	// Only last message of consecutive group (and single messages) shows avatar & tail
	if app.Exists("msg-avatar-m1") || app.Exists("msg-avatar-m2") {
		t.Fatalf("expected no avatar on non-last consecutive messages m1, m2")
	}
	if !app.Exists("msg-avatar-m3") || !app.Exists("msg-avatar-m4") {
		t.Fatalf("expected avatar on last/single messages m3, m4")
	}

	expectTail := func(id string, wantTail bool) {
		t.Helper()
		node := app.Find("msg-bubble-shape-" + id)
		if node == nil {
			t.Fatalf("missing bubble shape %s", id)
		}
		want := "no-tail"
		if wantTail {
			want = "tail"
		}
		if node.Props.Label != want {
			t.Fatalf("bubble %s: got label %q, want %q", id, node.Props.Label, want)
		}
		b := node.Bounds()
		if b.Size.Width <= 0 || b.Size.Height <= 0 {
			t.Fatalf("bubble %s: expected non-zero bounds, got %+v", id, b.Size)
		}
		if len(node.Ops) == 0 {
			t.Fatalf("bubble %s: expected non-empty draw ops", id)
		}
	}

	expectTail("m1", false)
	expectTail("m2", false)
	expectTail("m3", true)
	expectTail("m4", true)
	expectTail("m5", false)
	expectTail("m6", true)

	// Appending a new consecutive message from self updates m6 -> middle (no-tail) and m7 -> last (tail)
	msgs := append(append([]models.MessageItem{}, appState.Messages.Get()...),
		testMessage("m7", "self", "补充一句", base.Add(7*time.Minute)),
	)
	appState.Messages.Set(msgs)
	app.Settle()

	expectTail("m6", false)
	expectTail("m7", true)

	// Disabling ShowChatAvatar hides avatars on all messages; re-enabling restores them
	appState.SetShowChatAvatar(false)
	app.Settle()
	if app.Exists("msg-avatar-m3") || app.Exists("msg-avatar-m4") {
		t.Fatalf("expected avatars to be hidden when ShowChatAvatar is false")
	}

	appState.SetShowChatAvatar(true)
	app.Settle()
	if !app.Exists("msg-avatar-m3") || !app.Exists("msg-avatar-m4") {
		t.Fatalf("expected avatars to reappear when ShowChatAvatar is true")
	}

	// Switching to a P2P (private) chat hides sender names on all messages
	appState.SelectedChat.Set(&models.ChatItem{
		ChatID:   "oc_p2p",
		ChatMode: "p2p",
		Name:     "rui cheng",
	})
	app.Settle()
	if app.Exists("msg-sender-m1") || app.Exists("msg-sender-m4") {
		t.Fatalf("expected no sender header in P2P private chat")
	}

	// Default alignment places self bubbles on the right and incoming bubbles on the left
	selfBubbleDefault := app.Find("msg-bubble-m7")
	otherBubbleDefault := app.Find("msg-bubble-m1")
	if selfBubbleDefault == nil || otherBubbleDefault == nil {
		t.Fatalf("missing bubbles for alignment check")
	}
	if selfBubbleDefault.Bounds().Origin.X <= otherBubbleDefault.Bounds().Origin.X {
		t.Fatalf("expected self bubble (%v) to be to the right of incoming bubble (%v)",
			selfBubbleDefault.Bounds().Origin.X, otherBubbleDefault.Bounds().Origin.X)
	}

	// Switching to MessageAlignmentLeftOnly aligns self bubbles to the left with incoming bubbles
	appState.SetChatMessageAlignment(models.MessageAlignmentLeftOnly)
	app.Settle()
	selfBubbleLeft := app.Find("msg-bubble-m7")
	otherBubbleLeft := app.Find("msg-bubble-m1")
	if selfBubbleLeft == nil || otherBubbleLeft == nil {
		t.Fatalf("missing bubbles after switching to left-only alignment")
	}
	if selfBubbleLeft.Bounds().Origin.X != otherBubbleLeft.Bounds().Origin.X {
		t.Fatalf("expected self bubble (%v) and incoming bubble (%v) to align on the left",
			selfBubbleLeft.Bounds().Origin.X, otherBubbleLeft.Bounds().Origin.X)
	}
}
