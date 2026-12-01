package views

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/views/components"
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

	// Switching to a P2P (private) chat hides sender names and avatars on all messages
	appState.SelectedChat.Set(&models.ChatItem{
		ChatID:   "oc_p2p",
		ChatMode: "p2p",
		Name:     "rui cheng",
	})
	app.Settle()
	if app.Exists("msg-sender-m1") || app.Exists("msg-sender-m4") {
		t.Fatalf("expected no sender header in P2P private chat")
	}
	if app.Exists("msg-avatar-m1") || app.Exists("msg-avatar-m3") || app.Exists("msg-avatar-m4") {
		t.Fatalf("expected no avatars in P2P private chat")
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

	// Switching to MessageAlignmentLeftOnly renders flat Discord-style rows without bubble boxes.
	// In P2P (private) chat, sender nicknames and avatars remain hidden just like in Bubble Mode.
	appState.SetChatMessageAlignment(models.MessageAlignmentLeftOnly)
	app.Settle()
	if app.Exists("msg-bubble-shape-m1") || app.Exists("msg-bubble-shape-m7") {
		t.Fatalf("expected no bubble shape canvas when Bubble Mode is off")
	}
	if app.Exists("msg-sender-m1") || app.Exists("msg-sender-m4") || app.Exists("msg-sender-m5") {
		t.Fatalf("expected no sender header in P2P private chat when Bubble Mode is off")
	}
	if app.Exists("msg-avatar-m1") || app.Exists("msg-avatar-m4") || app.Exists("msg-avatar-m5") {
		t.Fatalf("expected no avatars in P2P private chat when Bubble Mode is off")
	}

	// Switching back to a group chat in flat mode shows sender headers and avatars on first-in-group messages (including self)
	appState.SelectedChat.Set(&models.ChatItem{
		ChatID:   "oc_group",
		ChatMode: "group",
		Name:     "Test Group",
	})
	app.Settle()
	if !app.Exists("msg-sender-m1") || !app.Exists("msg-sender-m4") || !app.Exists("msg-sender-m5") {
		t.Fatalf("expected sender headers on first-in-group messages (including self) in flat group mode")
	}
	if app.Exists("msg-sender-m2") || app.Exists("msg-sender-m3") || app.Exists("msg-sender-m6") || app.Exists("msg-sender-m7") {
		t.Fatalf("expected consecutive messages in flat group mode to omit repeated sender headers")
	}
	if !app.Exists("msg-avatar-m1") || !app.Exists("msg-avatar-m4") || !app.Exists("msg-avatar-m5") {
		t.Fatalf("expected avatars on first-in-group messages (including self) in flat group mode")
	}
	if app.Exists("msg-avatar-m2") || app.Exists("msg-avatar-m3") || app.Exists("msg-avatar-m6") || app.Exists("msg-avatar-m7") {
		t.Fatalf("expected consecutive messages in flat group mode to omit repeated avatars")
	}
	selfBubbleLeft := app.Find("msg-bubble-m7")
	otherBubbleLeft := app.Find("msg-bubble-m1")
	if selfBubbleLeft == nil || otherBubbleLeft == nil {
		t.Fatalf("missing message rows after switching to flat mode")
	}
	if selfBubbleLeft.Bounds().Origin.X != otherBubbleLeft.Bounds().Origin.X {
		t.Fatalf("expected self (%v) and incoming (%v) content to align on the left",
			selfBubbleLeft.Bounds().Origin.X, otherBubbleLeft.Bounds().Origin.X)
	}
	if otherBubbleLeft.Bounds().Size.Width < 300 {
		t.Fatalf("expected flat message content to span full row width, got %v", otherBubbleLeft.Bounds().Size.Width)
	}
}

func TestMessageBubbleContextMenu(t *testing.T) {
	base := time.Date(2026, 11, 27, 18, 30, 0, 0, time.Local)
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_group",
			ChatMode: "group",
			Name:     "Test Group",
		})
		appState.Messages.Set([]models.MessageItem{
			testMessage("m1", "u1", "incoming message", base),
			testMessage("m2", "self", "self message", base.Add(time.Minute)),
			{
				MessageID:  "m3",
				MsgType:    "system",
				CreateTime: fmt.Sprintf("%d", base.Add(2*time.Minute).UnixMilli()),
				Body:       &models.MessageBody{Content: `{"template":"system notice"}`},
			},
		})

		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(600), Gap: 4},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	// Bottom action buttons should no longer be visible on messages
	if app.Exists("role:button 回复") || app.Exists("role:button 撤回") {
		t.Fatalf("expected reply and recall buttons to be hidden from message bottom")
	}

	// Hovering incoming message shows top-right reply pill; hovering self message does not
	if app.Exists("msg-hover-reply-m1") || app.Exists("msg-hover-reply-m2") {
		t.Fatalf("expected hover reply pills to be hidden before hover")
	}
	app.Hover("msg-bubble-m1")
	if !app.Exists("msg-hover-reply-m1") {
		t.Fatalf("expected top-right reply pill when hovering incoming message")
	}
	replyPill := app.Find("msg-hover-reply-m1")
	bubbleM1 := app.Find("msg-bubble-m1")
	if replyPill.Bounds().Origin.Y >= bubbleM1.Bounds().Origin.Y ||
		replyPill.Bounds().Origin.X+replyPill.Bounds().Size.Width <= bubbleM1.Bounds().Origin.X+bubbleM1.Bounds().Size.Width {
		t.Fatalf("expected reply pill (%+v) to protrude at top-right corner of bubble (%+v)", replyPill.Bounds(), bubbleM1.Bounds())
	}
	app.Press("msg-hover-reply-m1")
	if got := appState.ReplyingTo.Get(); got == nil || got.MessageID != "m1" {
		t.Fatalf("expected ReplyingTo to be m1 after clicking hover reply, got %+v", got)
	}
	app.HoverOut()
	if app.Exists("msg-hover-reply-m1") {
		t.Fatalf("expected hover reply pill to hide on hover out")
	}

	app.Hover("msg-bubble-m2")
	if app.Exists("msg-hover-reply-m2") {
		t.Fatalf("expected no hover reply pill on self message")
	}
	app.HoverOut()

	// Right-clicking incoming message opens native context menu with reply & copy only (no copy-raw by default)
	app.RightClick("msg-bubble-m1")
	app.Settle()
	if len(app.PopupMenu) != 2 || app.PopupMenu[0].Label != "回复" || app.PopupMenu[1].Label != "复制文本" {
		t.Fatalf("expected native popup menu with 回复 & 复制文本 for incoming message, got %+v", app.PopupMenu)
	}
	if app.PopupMenu[0].Icon.Empty() || app.PopupMenu[1].Icon.Empty() {
		t.Fatalf("expected native popup menu items to have icons")
	}
	app.ChoosePopup("回复")
	app.Settle()
	if got := appState.ReplyingTo.Get(); got == nil || got.MessageID != "m1" {
		t.Fatalf("expected ReplyingTo to be m1, got %+v", got)
	}

	// System message has no native menu when CopyRawMessageEnabled is disabled
	app.RightClick("msg-system-m3")
	app.Settle()
	if len(app.PopupMenu) != 0 {
		t.Fatalf("expected no popup menu on system message when copy-raw is disabled, got %+v", app.PopupMenu)
	}

	// Enabling DeveloperConfig.CopyRawMessageEnabled shows copy-raw menu item
	devCfg := appState.DeveloperConfig.Get()
	devCfg.CopyRawMessageEnabled = true
	appState.UpdateDeveloperConfig(devCfg)
	app.Settle()

	app.RightClick("msg-bubble-m1")
	app.Settle()
	if len(app.PopupMenu) != 3 || app.PopupMenu[2].Label != "复制原始内容" {
		t.Fatalf("expected copy-raw menu item when developer copy raw message is enabled, got %+v", app.PopupMenu)
	}
	app.ChoosePopup("复制原始内容")
	app.Settle()
	if app.Clipboard == "" {
		t.Fatalf("expected choosing 复制原始内容 to copy raw JSON to clipboard")
	}

	// System message shows copy-raw menu item when CopyRawMessageEnabled is enabled
	app.RightClick("msg-system-m3")
	app.Settle()
	if len(app.PopupMenu) != 1 || app.PopupMenu[0].Label != "复制原始内容" {
		t.Fatalf("expected copy-raw popup menu on system message, got %+v", app.PopupMenu)
	}
	app.ClosePopup()
	app.Settle()

	// Right-clicking self message opens native context menu with reply, copy, copy-raw, recall, and delete
	app.RightClick("msg-bubble-m2")
	app.Settle()
	if len(app.PopupMenu) != 5 ||
		app.PopupMenu[0].Label != "回复" ||
		app.PopupMenu[1].Label != "复制文本" ||
		app.PopupMenu[2].Label != "复制原始内容" ||
		app.PopupMenu[3].Label != "撤回" ||
		app.PopupMenu[4].Label != "删除" {
		t.Fatalf("expected reply, copy, copy-raw, recall, delete in native popup menu for self message, got %+v", app.PopupMenu)
	}
	app.ChoosePopup("删除")
	app.Settle()
	if msgs := appState.Messages.Get(); len(msgs) != 2 || msgs[0].MessageID != "m1" || msgs[1].MessageID != "m3" {
		t.Fatalf("expected m2 to be deleted from local messages, got %+v", msgs)
	}

	// Recalled message: when CopyRawMessageEnabled is true, only copy-raw menu item is available;
	// when disabled, no context menu or hover reply is shown.
	msgs := append([]models.MessageItem(nil), appState.Messages.Get()...)
	msgs[0].Deleted = true
	appState.Messages.Set(msgs)
	app.Settle()

	app.RightClick("msg-bubble-m1")
	app.Settle()
	if len(app.PopupMenu) != 1 || app.PopupMenu[0].Label != "复制原始内容" {
		t.Fatalf("expected only copy-raw menu item on recalled message when developer option is enabled, got %+v", app.PopupMenu)
	}
	app.ChoosePopup("复制原始内容")
	app.Settle()

	devCfg.CopyRawMessageEnabled = false
	appState.UpdateDeveloperConfig(devCfg)
	app.Settle()

	app.RightClick("msg-bubble-m1")
	app.Settle()
	if len(app.PopupMenu) != 0 {
		t.Fatalf("expected no native popup menu for recalled message when copy-raw is disabled, got %+v", app.PopupMenu)
	}
	app.Hover("msg-bubble-m1")
	if app.Exists("msg-hover-reply-m1") {
		t.Fatalf("expected no hover reply pill on recalled message")
	}

	// Mobile (Android): falls back to ui.ContextMenu
	var mobileState *state.AppState
	mobileApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		mobileState = state.NewAppState(cx)
		mobileState.SelectedChat.Set(&models.ChatItem{
			ChatID:   "oc_group",
			ChatMode: "group",
			Name:     "Test Group",
		})
		mobileState.Messages.Set([]models.MessageItem{
			testMessage("m1", "u1", "incoming message", base),
		})
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(600), Gap: 4},
			Children: []core.Node{
				core.Each(mobileState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, mobileState, item, index, func() string { return "self" })
					},
				),
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	mobileApp.RightClick("msg-bubble-m1")
	if !mobileApp.Exists("msg-menu-reply-m1") || !mobileApp.Exists("msg-menu-copy-m1") {
		t.Fatalf("expected ui.ContextMenu reply and copy items on mobile")
	}
	mobileApp.Press("msg-menu-reply-m1")
	if got := mobileState.ReplyingTo.Get(); got == nil || got.MessageID != "m1" {
		t.Fatalf("expected ReplyingTo to be m1 on mobile, got %+v", got)
	}
}

func TestMessageBubbleLinkPreview(t *testing.T) {
	base := time.Date(2026, 11, 27, 18, 45, 0, 0, time.Local)
	var appState *state.AppState
	pngHeader := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetLinkPreview("https://github.com/telegramdesktop/tdesktop", &services.LinkPreview{
			URL:         "https://github.com/telegramdesktop/tdesktop",
			SiteName:    "GitHub",
			Title:       "GitHub - telegramdesktop/tdesktop: Telegram Desktop messaging app",
			Description: "Telegram Desktop messaging app.",
		})
		appState.SetLinkPreview("https://core.telegram.org/widgets/share", &services.LinkPreview{
			URL:         "https://core.telegram.org/widgets/share",
			SiteName:    "core.telegram.org",
			Title:       "Sharing Button",
			Description: "A Telegram Sharing Button",
			ImageData:   pngHeader,
		})
		appState.Messages.Set([]models.MessageItem{
			testMessage("m1", "u1", "https://github.com/telegramdesktop/tdesktop", base),
			testMessage("m2", "u1", "https://core.telegram.org/widgets/share", base.Add(time.Minute)),
			testMessage("m3", "u1", "no url here", base.Add(2*time.Minute)),
		})

		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(700), Gap: 6},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	if !app.Exists("msg-link-preview-m1") || !app.Exists("msg-link-preview-site-m1") || !app.Exists("msg-link-preview-title-m1") || !app.Exists("msg-link-preview-desc-m1") {
		t.Fatalf("expected SEO link preview card for m1")
	}
	if app.Exists("msg-link-preview-img-m1") {
		t.Fatalf("expected no thumbnail image for m1 without ImageData")
	}
	if !app.Exists("msg-link-preview-m2") || !app.Exists("msg-link-preview-img-m2") {
		t.Fatalf("expected SEO link preview card with thumbnail image for m2")
	}
	if app.Exists("msg-link-preview-m3") {
		t.Fatalf("expected no link preview card for plain text message m3")
	}

	// Message bubble width must not exceed 4/5 (80%) of the 420pt chat container
	if b := app.Find("msg-bubble-m1").Bounds(); b.Size.Width > 420*0.8+1 {
		t.Fatalf("expected bubble width (%v) <= 80%% of container (336)", b.Size.Width)
	}
}

func TestMessageBubbleSystemCentered(t *testing.T) {
	base := time.Date(2026, 11, 27, 18, 58, 0, 0, time.Local)
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.Messages.Set([]models.MessageItem{
			{
				MessageID:  "sys1",
				MsgType:    "system",
				CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
				Sender:     &models.MessageSender{},
				Body:       &models.MessageBody{Content: `{"template":"{from_user} started the group chat.","from_user":["刘鑫"],"to_chatters":[],"divider_text":{}}`},
			},
		})
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(200)},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	if !app.Exists("msg-system-sys1") {
		t.Fatalf("expected centered system message view")
	}
	if app.Exists("msg-bubble-sys1") || app.Exists("msg-avatar-sys1") {
		t.Fatalf("expected no chat bubble or avatar on system message")
	}
	txtNode := app.Find("msg-system-text-sys1")
	if txtNode == nil || txtNode.Text != "刘鑫 started the group chat." {
		t.Fatalf("unexpected system message text: %+v", txtNode)
	}
	pill := app.Find("msg-system-sys1").Bounds()
	leftMargin := pill.Origin.X
	rightMargin := 420 - (pill.Origin.X + pill.Size.Width)
	if diff := leftMargin - rightMargin; diff < -2 || diff > 2 {
		t.Fatalf("expected system message to be horizontally centered (left=%v, right=%v)", leftMargin, rightMargin)
	}
}

func TestMessageInteractiveCard(t *testing.T) {
	base := time.Date(2026, 11, 27, 22, 25, 42, 0, time.Local)
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.Messages.Set([]models.MessageItem{
			{
				MessageID:  "card1",
				MsgType:    "interactive",
				CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
				Sender:     &models.MessageSender{ID: "cli_app", SenderName: "Account Security Center"},
				Body: &models.MessageBody{
					Content: `{"title":"授权操作通知","elements":[[{"tag":"text","text":"授权应用"},{"tag":"text","text":"：larkite\n"},{"tag":"text","text":"授权设备"},{"tag":"text","text":"：Chrome / macOS\n\n如非本人操作，请"},{"tag":"a","href":"https://applink.feishu.cn/client/passport/account_center?path=apply_authorization","text":"撤销对该应用的历史授权"},{"tag":"text","text":"以确保数据安全。"}]]}`,
				},
			},
		})
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(400)},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	if app.Exists("msg-bubble-shape-card1") {
		t.Fatalf("expected interactive card to render directly without an outer chat bubble")
	}
	if !app.Exists("msg-card-card1") || !app.Exists("msg-card-header-card1") || !app.Exists("msg-card-body-card1") {
		t.Fatalf("expected interactive card container, header, and body to render")
	}
	titleNode := app.Find("msg-card-title-card1")
	if titleNode == nil || titleNode.Text != "授权操作通知" {
		t.Fatalf("unexpected card title: %+v", titleNode)
	}
}

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatalf("encode png %dx%d: %v", w, h, err)
	}
	return buf.Bytes()
}

func TestMessageImageSizing(t *testing.T) {
	base := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	tallPNG := makeTestPNG(t, 520, 700)
	widePNG := makeTestPNG(t, 520, 260)
	smallPNG := makeTestPNG(t, 100, 80)

	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		appState.SetCachedResource("m_tall", "img_tall", tallPNG)
		appState.SetCachedResource("m_wide", "img_wide", widePNG)
		appState.SetCachedResource("m_small", "img_small", smallPNG)

		appState.Messages.Set([]models.MessageItem{
			{
				MessageID:  "m_tall",
				MsgType:    "image",
				CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
				Sender:     &models.MessageSender{ID: "self"},
				Body:       &models.MessageBody{Content: `{"image_key":"img_tall"}`},
			},
			{
				MessageID:  "m_wide",
				MsgType:    "image",
				CreateTime: fmt.Sprintf("%d", base.Add(time.Minute).UnixMilli()),
				Sender:     &models.MessageSender{ID: "self"},
				Body:       &models.MessageBody{Content: `{"image_key":"img_wide"}`},
			},
			{
				MessageID:  "m_small",
				MsgType:    "image",
				CreateTime: fmt.Sprintf("%d", base.Add(2*time.Minute).UnixMilli()),
				Sender:     &models.MessageSender{ID: "self"},
				Body:       &models.MessageBody{Content: `{"image_key":"img_small"}`},
			},
		})

		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(800)},
			Children: []core.Node{
				core.Each(appState.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, appState, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	assertSize := func(testID string, wantW, wantH float64) {
		t.Helper()
		node := app.Find(testID)
		if node == nil {
			t.Fatalf("missing node %s", testID)
		}
		b := node.Bounds()
		if math.Abs(float64(b.Size.Width)-wantW) > 1.5 || math.Abs(float64(b.Size.Height)-wantH) > 1.5 {
			t.Fatalf("%s: got size %.1fx%.1f, want %.1fx%.1f", testID, b.Size.Width, b.Size.Height, wantW, wantH)
		}
	}

	// Tall portrait image: clamped to MaxWidth=260, height unclipped at 350 (above old 220 limit).
	assertSize("msg-image-m_tall-img_tall", 260, 350)
	// Wide image: clamped to MaxWidth=260, height proportional at 130.
	assertSize("msg-image-m_wide-img_wide", 260, 130)
	// Small image: keeps natural size 100x80 without stretching.
	assertSize("msg-image-m_small-img_small", 100, 80)

	// Image bubble uses 1pt padding on all sides plus BubbleTailWidth (6pt) on the tail side (260 + 2 + 6 = 268, 350 + 2 = 352).
	tallBubble := app.Find("msg-bubble-m_tall")
	if tallBubble == nil {
		t.Fatalf("missing msg-bubble-m_tall")
	}
	if diff := math.Abs(float64(tallBubble.Bounds().Size.Width) - 268.0); diff > 1.5 {
		t.Fatalf("expected image bubble width ~268 (260 + 1*2 + 6 tail), got %.1f", tallBubble.Bounds().Size.Width)
	}
	if diff := math.Abs(float64(tallBubble.Bounds().Size.Height) - 352.0); diff > 1.5 {
		t.Fatalf("expected image bubble height ~352 (350 + 1*2 padding with overlaid time), got %.1f", tallBubble.Bounds().Size.Height)
	}
	tallImg := app.Find("msg-image-m_tall-img_tall")
	if diff := math.Abs(float64(tallImg.Bounds().Origin.Y-tallBubble.Bounds().Origin.Y) - 1.0); diff > 0.5 {
		t.Fatalf("expected top padding 1pt, got %.1f", tallImg.Bounds().Origin.Y-tallBubble.Bounds().Origin.Y)
	}
	if diff := math.Abs(float64(tallImg.Bounds().Origin.X-tallBubble.Bounds().Origin.X) - 1.0); diff > 0.5 {
		t.Fatalf("expected left padding 1pt, got %.1f", tallImg.Bounds().Origin.X-tallBubble.Bounds().Origin.X)
	}

	// Video message with cover thumbnail uses the same max-width-only sizing, 1pt padding, and overlaid time.
	videoApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := state.NewAppState(cx)
		s.SetCachedResource("m_vid", "img_cover", widePNG)
		s.Messages.Set([]models.MessageItem{
			{
				MessageID:  "m_vid",
				MsgType:    "media",
				CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
				Sender:     &models.MessageSender{ID: "self"},
				Body:       &models.MessageBody{Content: `{"file_key":"file_vid","image_key":"img_cover","file_name":"clip.mp4"}`},
			},
		})
		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(400)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
			},
		}
	})
	vidCover := videoApp.Find("msg-video-cover-m_vid-img_cover")
	if vidCover == nil {
		t.Fatalf("missing msg-video-cover-m_vid-img_cover")
	}
	if diff := math.Abs(float64(vidCover.Bounds().Size.Width) - 260.0); diff > 1.5 {
		t.Fatalf("expected video cover width ~260, got %.1f", vidCover.Bounds().Size.Width)
	}
	if diff := math.Abs(float64(vidCover.Bounds().Size.Height) - 130.0); diff > 1.5 {
		t.Fatalf("expected video cover height ~130, got %.1f", vidCover.Bounds().Size.Height)
	}
	vidBubble := videoApp.Find("msg-bubble-m_vid")
	if vidBubble == nil {
		t.Fatalf("missing msg-bubble-m_vid")
	}
	if diff := math.Abs(float64(vidBubble.Bounds().Size.Height) - 132.0); diff > 1.5 {
		t.Fatalf("expected video bubble height ~132 (130 + 1*2 padding with overlaid time), got %.1f", vidBubble.Bounds().Size.Height)
	}

	// Narrow viewport: image shrinks below 260 to fit inside the bubble while preserving aspect ratio.
	narrowApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := state.NewAppState(cx)
		s.SetCachedResource("m_tall", "img_tall", tallPNG)
		s.Messages.Set([]models.MessageItem{
			{
				MessageID:  "m_tall",
				MsgType:    "image",
				CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
				Sender:     &models.MessageSender{ID: "self"},
				Body:       &models.MessageBody{Content: `{"image_key":"img_tall"}`},
			},
		})
		return core.View{
			Style: core.Style{Width: core.Pt(240), Height: core.Pt(800)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
			},
		}
	})
	narrowImg := narrowApp.Find("msg-image-m_tall-img_tall")
	if narrowImg == nil {
		t.Fatalf("missing narrow viewport image")
	}
	nb := narrowImg.Bounds()
	if nb.Size.Width >= 240 || nb.Size.Width <= 0 {
		t.Fatalf("expected narrow image width in (0, 240), got %.1f", nb.Size.Width)
	}
	wantNarrowH := float64(nb.Size.Width) * 700.0 / 520.0
	if math.Abs(float64(nb.Size.Height)-wantNarrowH) > 2.0 {
		t.Fatalf("expected narrow image height ~%.1f, got %.1f (width %.1f)", wantNarrowH, nb.Size.Height, nb.Size.Width)
	}
}

func TestMessageBubbleSticker(t *testing.T) {
	base := time.Date(2026, 11, 29, 12, 40, 0, 0, time.Local)
	stickerKey := "v3_0017u_58222b14-2f49-49d7-ab28-72746372e60g"
	stickerMsg := models.MessageItem{
		MessageID:  "om_x100b7ff25e9c58a0c0ce02fab96f051",
		MsgType:    "sticker",
		CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
		Sender:     &models.MessageSender{ID: "ou_494b3b22f53ea5a2401c8913d78697f3", SenderName: "刘鑫"},
		Body:       &models.MessageBody{Content: fmt.Sprintf(`{"file_key":%q}`, stickerKey)},
	}

	if got := stickerMsg.ParseContent(); got != "[表情贴纸]" {
		t.Fatalf("ParseContent() = %q, want [表情贴纸]", got)
	}
	if fk, _ := stickerMsg.FileInfo(); fk != stickerKey {
		t.Fatalf("FileInfo() file_key = %q, want %q", fk, stickerKey)
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 280, 280)))

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := state.NewAppState(cx)
		s.SetCachedResource(stickerMsg.MessageID, stickerKey, pngBuf.Bytes())
		s.Messages.Set([]models.MessageItem{stickerMsg})
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(400)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
			},
		}
	})

	sticker := app.Find("msg-sticker-" + stickerMsg.MessageID + "-" + stickerKey)
	if sticker == nil {
		t.Fatalf("expected msg-sticker node to render")
	}
	if b := sticker.Bounds(); b.Size.Width != 140 || b.Size.Height != 140 {
		t.Fatalf("expected 280x280 sticker to scale to 140x140, got %.1fx%.1f", b.Size.Width, b.Size.Height)
	}
	if app.Exists("msg-bubble-shape-" + stickerMsg.MessageID) {
		t.Fatalf("expected sticker message to have no bubble shape (NoBubble)")
	}
}

func TestMessageBubbleVideoPlayFromCache(t *testing.T) {
	base := time.Date(2026, 11, 29, 13, 0, 0, 0, time.Local)
	videoMsg := models.MessageItem{
		MessageID:  "om_video_1",
		MsgType:    "media",
		CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
		Sender:     &models.MessageSender{ID: "ou_other", SenderName: "视频发送者"},
		Body:       &models.MessageBody{Content: `{"file_key":"fk_demo_vid","image_key":"img_cover","file_name":"demo.mp4"}`},
	}

	var coverBuf bytes.Buffer
	_ = png.Encode(&coverBuf, image.NewRGBA(image.Rect(0, 0, 320, 180)))
	fakeMP4 := []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0x01, 0x02, 0x03, 0x04}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s := state.NewAppState(cx)
		s.ActiveAccountID.Set("ou_test_video_acc")
		s.SetCachedResource(videoMsg.MessageID, "img_cover", coverBuf.Bytes())
		if ac, err := s.Cache.Account("ou_test_video_acc"); err == nil {
			_, _ = ac.PutMedia(videoMsg.MessageID+":fk_demo_vid", models.MediaCategoryVideo, "demo.mp4", "video/mp4", fakeMP4, s.CacheConfig.Get())
		}
		s.Messages.Set([]models.MessageItem{videoMsg})
		return core.View{
			Style: core.Style{Width: core.Pt(820), Height: core.Pt(620)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
				components.MediaPreviewOverlay(
					cx,
					s.Theme,
					s.LiquidGlassEnabled,
					s.SurfaceMaterial,
					s.ActiveMediaPreview.Get,
					s.CloseMediaPreview,
					func(item *models.MediaPreview) { s.DownloadPreviewItem(cx, item) },
				),
			},
		}
	}, nsgotest.Size(820, 620))

	if app.Find("msg-video-trigger-om_video_1") == nil {
		t.Fatal("expected msg-video-trigger-om_video_1 to render")
	}
	if app.Exists("media-preview-video") {
		t.Fatal("expected video preview to stay unmounted before clicking trigger")
	}

	app.Press("msg-video-trigger-om_video_1")
	app.Settle()

	if app.Find("media-preview-video") == nil {
		t.Fatal("expected clicking cached video trigger to mount full-window media-preview-video")
	}
}

func TestMessageBubblePrivacyModeMasking(t *testing.T) {
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	msg := models.MessageItem{
		MessageID:  "om_priv_1",
		MsgType:    "text",
		CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
		Sender:     &models.MessageSender{ID: "ou_alice", SenderName: "Alice"},
		Body:       &models.MessageBody{Content: `{"text":"Top secret payload"}`},
	}
	sysMsg := models.MessageItem{
		MessageID:  "om_priv_sys",
		MsgType:    "system",
		CreateTime: fmt.Sprintf("%d", base.Add(time.Minute).UnixMilli()),
		Body:       &models.MessageBody{Content: `{"template":"Alice invited Bob"}`},
	}

	var s *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = state.NewAppState(cx)
		s.SelectedChat.Set(&models.ChatItem{ChatID: "oc_group", ChatMode: "group", Name: "Secret Group"})
		s.MemberNameIndex.Set(map[string]string{"ou_alice": "Alice"})
		s.Messages.Set([]models.MessageItem{msg, sysMsg})
		return core.View{
			Style: core.Style{Width: core.Pt(820), Height: core.Pt(620)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
			},
		}
	}, nsgotest.Size(820, 620))

	if n := app.Find("msg-sender-om_priv_1"); n == nil || n.Text != "Alice" {
		t.Fatalf("expected unmasked sender Alice, got %+v", n)
	}
	if app.Exists("msg-privacy-text-om_priv_1") {
		t.Fatal("expected msg-privacy-text-om_priv_1 to be absent before enabling hide messages")
	}

	// Enable privacy mode (names only).
	s.SetPrivacyMode(true)
	app.Settle()

	if n := app.Find("msg-sender-om_priv_1"); n == nil || n.Text != "•••••" {
		t.Fatalf("expected masked sender •••••, got %+v", n)
	}
	if app.Exists("msg-privacy-text-om_priv_1") {
		t.Fatal("expected message body to stay unmasked when PrivacyHideMessages is false")
	}

	// Also enable hiding message text.
	s.SetPrivacyHideMessages(true)
	app.Settle()

	if n := app.Find("msg-privacy-text-om_priv_1"); n == nil || n.Text != "••••••••••••••••••" {
		t.Fatalf("expected masked message text, got %+v", n)
	}
	if n := app.Find("msg-system-text-om_priv_sys"); n == nil || n.Text != "•••••••••••••••••" {
		t.Fatalf("expected masked system message text, got %+v", n)
	}
}

func TestMessageBubbleHideMessageImagesIndependently(t *testing.T) {
	base := time.Date(2026, 12, 1, 10, 5, 0, 0, time.Local)
	imgMsg := models.MessageItem{
		MessageID:  "om_priv_img_1",
		MsgType:    "image",
		CreateTime: fmt.Sprintf("%d", base.UnixMilli()),
		Sender:     &models.MessageSender{ID: "ou_alice", SenderName: "Alice"},
		Body:       &models.MessageBody{Content: `{"image_key":"img_secret_1"}`},
	}

	var imgBuf bytes.Buffer
	_ = png.Encode(&imgBuf, image.NewRGBA(image.Rect(0, 0, 120, 80)))

	var s *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		s = state.NewAppState(cx)
		s.SetCachedResource(imgMsg.MessageID, "img_secret_1", imgBuf.Bytes())
		s.Messages.Set([]models.MessageItem{imgMsg})
		return core.View{
			Style: core.Style{Width: core.Pt(820), Height: core.Pt(620)},
			Children: []core.Node{
				core.Each(s.Messages.Get, func(m models.MessageItem) string { return m.MessageID },
					func(cx *core.Scope, item func() models.MessageItem, index func() int) core.Node {
						return messageBubble(cx, s, item, index, func() string { return "self" })
					},
				),
			},
		}
	}, nsgotest.Size(820, 620))

	if app.Find("msg-image-om_priv_img_1-img_secret_1") == nil {
		t.Fatal("expected image to render before enabling PrivacyHideMessageImages")
	}
	if app.Exists("msg-image-hidden-om_priv_img_1-img_secret_1") {
		t.Fatal("expected hidden image placeholder to be absent initially")
	}

	s.SetPrivacyHideMessageImages(true)
	app.Settle()

	// Should still show the real image while PrivacyMode is off.
	if app.Find("msg-image-om_priv_img_1-img_secret_1") == nil {
		t.Fatal("expected real image to remain visible while PrivacyMode is off")
	}

	s.SetPrivacyMode(true)
	app.Settle()

	if app.Exists("msg-image-om_priv_img_1-img_secret_1") {
		t.Fatal("expected real image to be hidden when PrivacyMode and PrivacyHideMessageImages are enabled")
	}
	if app.Find("msg-image-hidden-om_priv_img_1-img_secret_1") == nil {
		t.Fatal("expected msg-image-hidden-om_priv_img_1-img_secret_1 placeholder to render")
	}
}
