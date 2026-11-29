package views

import (
	"testing"
	"unicode/utf8"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSingleAvatarChar(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Alice Smith", "A"},
		{"alice", "A"},
		{"Engineering", "E"},
		{"张三", "张"},
		{"  产品研发群", "产"},
		{"123团队", "1"},
		{"", ""},
		{"   ", ""},
	}
	for _, tc := range cases {
		got := singleAvatarChar(tc.name)
		if got != tc.want {
			t.Errorf("singleAvatarChar(%q) = %q, want %q", tc.name, got, tc.want)
		}
		if utf8.RuneCountInString(got) > 1 {
			t.Errorf("singleAvatarChar(%q) returned %d runes, want <= 1", tc.name, utf8.RuneCountInString(got))
		}
	}
}

func TestSidebarChatAvatarSolidColorAndSingleChar(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		appState.Chats.Set([]models.ChatItem{
			{ChatID: "oc_en", Name: "Alice Smith", ChatMode: "p2p"},
			{ChatID: "oc_zh", Name: "工程研发群", ChatMode: "group"},
		})
		return MainView(cx, appState)
	})
	app.Resize(900, 640)
	app.Settle()

	enAvatar := app.Find("chat-avatar-oc_en")
	if enAvatar == nil {
		t.Fatal("expected chat-avatar-oc_en to exist")
	}
	if alpha := uint8(enAvatar.Style.Background); alpha != 0xFF {
		t.Fatalf("expected opaque solid background for chat-avatar-oc_en, got %#08x (alpha=%#02x)", uint32(enAvatar.Style.Background), alpha)
	}
	if enAvatar.Style.BorderWidth != 0 {
		t.Fatalf("expected no border on chat-avatar-oc_en, got BorderWidth=%v", enAvatar.Style.BorderWidth)
	}
	enText := firstTextNode(enAvatar)
	if enText == nil || enText.Text != "A" {
		t.Fatalf("expected single-char fallback text \"A\", got %+v", enText)
	}

	zhAvatar := app.Find("chat-avatar-oc_zh")
	if zhAvatar == nil {
		t.Fatal("expected chat-avatar-oc_zh to exist")
	}
	if alpha := uint8(zhAvatar.Style.Background); alpha != 0xFF {
		t.Fatalf("expected opaque solid background for chat-avatar-oc_zh, got %#08x (alpha=%#02x)", uint32(zhAvatar.Style.Background), alpha)
	}
	zhText := firstTextNode(zhAvatar)
	if zhText == nil || zhText.Text != "工" {
		t.Fatalf("expected single-char fallback text \"工\", got %+v", zhText)
	}
}

func firstTextNode(el *nsgotest.View) *nsgotest.View {
	if el == nil {
		return nil
	}
	if el.Text != "" {
		return el
	}
	for _, child := range el.Children {
		if found := firstTextNode(child); found != nil {
			return found
		}
	}
	return nil
}
