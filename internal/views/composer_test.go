package views

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDeleteCharFallbackExtension(t *testing.T) {
	var session *richeditor.Session
	deleteFallbackExt := richeditor.Extension{
		Name:     "tgDeleteChar",
		Priority: 10,
		Keys: func(s *richeditor.Schema) map[string]richeditor.Command {
			delBack := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if session == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset == 0 || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					session.MoveChar(-1, true)
					session.Run(richeditor.DeleteSelection)
				}
				return true
			}
			delFwd := func(st *richeditor.State, dispatch func(*richeditor.Transaction)) bool {
				if session == nil || !st.Selection.Empty() {
					return false
				}
				r := st.Selection.HeadPos()
				if r.ParentOffset >= r.Parent().Content.Size || !r.Parent().InlineContent() {
					return false
				}
				if dispatch != nil {
					session.MoveChar(1, true)
					session.Run(richeditor.DeleteSelection)
				}
				return true
			}
			return map[string]richeditor.Command{
				"Backspace":       delBack,
				"Shift-Backspace": delBack,
				"Delete":          delFwd,
			}
		},
	}

	exts := append(richeditor.StarterKit(richeditor.StarterOptions{}), deleteFallbackExt)
	var err error
	session, err = richeditor.NewSession(richeditor.SessionConfig{
		Extensions: exts,
		Markdown:   "你好abc",
	})
	if err != nil {
		t.Fatalf("NewSession failed: %v", err)
	}

	// Move caret to end of "你好abc" and press Backspace without selection.
	end := richeditor.SelectionAtEnd(session.State().Doc)
	session.Dispatch(session.State().Tr().SetSelection(end))
	if !session.HandleKey("Backspace") {
		t.Fatalf("expected Backspace to be handled")
	}
	if got := session.Text(); got != "你好ab" {
		t.Fatalf("after Backspace = %q, want %q", got, "你好ab")
	}

	// Move caret one char left (between 'a' and 'b') and press Delete without selection.
	session.MoveChar(-1, false)
	if !session.HandleKey("Delete") {
		t.Fatalf("expected Delete to be handled")
	}
	if got := session.Text(); got != "你好a" {
		t.Fatalf("after Delete = %q, want %q", got, "你好a")
	}
}

func TestDocToFeishuPostRows(t *testing.T) {
	exts := richeditor.StarterKit(richeditor.StarterOptions{})
	session, err := richeditor.NewSession(richeditor.SessionConfig{
		Extensions: exts,
		Markdown:   "**加粗** 和 *斜体* [链接](https://feishu.cn)\n\n- 第一项\n- 第二项",
	})
	if err != nil {
		t.Fatalf("NewSession failed: %v", err)
	}
	rows := docToFeishuPostRows(session.State().Doc)
	if len(rows) < 3 {
		t.Fatalf("expected >= 3 post rows, got %d: %+v", len(rows), rows)
	}

	postJSON, err := models.BuildPostContentFromRows(rows, []string{"img_1"}, []string{"file_1"})
	if err != nil {
		t.Fatalf("BuildPostContentFromRows failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(postJSON), &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	zhCN := parsed["zh_cn"].(map[string]any)
	content := zhCN["content"].([]any)
	firstRow := content[0].([]any)
	firstElem := firstRow[0].(map[string]any)
	if firstElem["tag"] != "text" || firstElem["text"] != "加粗" {
		t.Fatalf("unexpected first elem: %+v", firstElem)
	}
	styles := firstElem["style"].([]any)
	if len(styles) != 1 || styles[0] != "bold" {
		t.Fatalf("expected bold style, got %+v", styles)
	}
}

func TestClampEditorHeight(t *testing.T) {
	cases := []struct {
		raw, minH, maxH, want core.Points
	}{
		{0, 32, 168, 32},
		{20, 32, 168, 32},
		{32, 32, 168, 32},
		{72, 32, 168, 72},
		{168, 32, 168, 168},
		{240, 32, 168, 168},
	}
	for _, tc := range cases {
		got := clampEditorHeight(tc.raw, tc.minH, tc.maxH)
		if got != tc.want {
			t.Fatalf("clampEditorHeight(%v, %v, %v) = %v, want %v", tc.raw, tc.minH, tc.maxH, got, tc.want)
		}
	}
}

func TestComposerDraftStore(t *testing.T) {
	store := newComposerDraftStore()
	if _, ok := store.Load("chat_1"); ok {
		t.Fatalf("expected empty store to miss")
	}

	store.Save("chat_1", "hello **world**", `{"type":"doc"}`, []state.PendingAttachment{{ID: "a1", Name: "pic.png"}})
	d, ok := store.Load("chat_1")
	if !ok {
		t.Fatalf("expected saved draft for chat_1")
	}
	if d.DocJSON != `{"type":"doc"}` || len(d.Attachments) != 1 || d.Attachments[0].ID != "a1" {
		t.Fatalf("unexpected draft loaded: %+v", d)
	}

	// Mutating returned slice must not mutate stored draft.
	d.Attachments[0].ID = "mutated"
	d2, _ := store.Load("chat_1")
	if d2.Attachments[0].ID != "a1" {
		t.Fatalf("expected defensive copy of attachments, got %q", d2.Attachments[0].ID)
	}

	// Saving empty text with no attachments clears the draft.
	store.Save("chat_1", "   ", `{"type":"doc"}`, nil)
	if _, ok := store.Load("chat_1"); ok {
		t.Fatalf("expected whitespace-only draft with no attachments to be cleared")
	}

	store.Save("chat_2", "draft 2", `{"type":"doc"}`, nil)
	store.Clear("chat_2")
	if _, ok := store.Load("chat_2"); ok {
		t.Fatalf("expected Clear to remove chat_2 draft")
	}
}

func TestComposerDocJSONRoundTripPreservesBrackets(t *testing.T) {
	exts := richeditor.StarterKit(richeditor.StarterOptions{})
	src, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: exts})
	if err != nil {
		t.Fatalf("NewSession src failed: %v", err)
	}
	dst, err := richeditor.NewSession(richeditor.SessionConfig{Extensions: exts})
	if err != nil {
		t.Fatalf("NewSession dst failed: %v", err)
	}
	const want = "[]cola[] *literal* _text_"
	src.Dispatch(src.State().Tr().InsertText(want, 1, 1))
	doc, err := richeditor.DocFromJSONString(dst.State().Schema, src.JSON())
	if err != nil {
		t.Fatalf("DocFromJSONString failed: %v", err)
	}
	dst.SetContent(doc)
	if got := dst.Text(); got != want {
		t.Fatalf("round-trip Text() = %q, want %q", got, want)
	}
}

func TestComposerCharCount(t *testing.T) {
	if got := composerCharCount("你好abc"); got != 5 {
		t.Fatalf("composerCharCount = %d, want 5", got)
	}
}

func TestShouldShowExpandButton(t *testing.T) {
	if shouldShowExpandButton(32) {
		t.Fatalf("expected 32pt (1 line) not to show expand button")
	}
	if shouldShowExpandButton(72) {
		t.Fatalf("expected 72pt (3 lines) not to show expand button")
	}
	if !shouldShowExpandButton(92) {
		t.Fatalf("expected 92pt (4 lines) to show expand button")
	}
	if !shouldShowExpandButton(168) {
		t.Fatalf("expected 168pt (max height) to show expand button")
	}
}

func TestComposerAttachMenuUsesNativeMenu(t *testing.T) {
	// Desktop (macOS): uses native OS PopupMenu via desktop.PopupMenu.
	desktopApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_attach", Name: "Attach Chat", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	desktopApp.Resize(900, 640)
	desktopApp.Settle()

	desktopApp.Press("btn-attach-menu")
	desktopApp.Settle()

	if len(desktopApp.PopupMenu) != 3 ||
		desktopApp.PopupMenu[0].Label != "发送图片" ||
		desktopApp.PopupMenu[1].Label != "发送文件" ||
		desktopApp.PopupMenu[2].Label != "粘贴剪贴板" {
		t.Fatalf("expected native desktop PopupMenu with 发送图片, 发送文件 & 粘贴剪贴板, got %+v", desktopApp.PopupMenu)
	}
	if desktopApp.PopupMenu[0].Icon.Empty() || desktopApp.PopupMenu[1].Icon.Empty() || desktopApp.PopupMenu[2].Icon.Empty() {
		t.Fatalf("expected attach native menu items to have icons")
	}
	desktopApp.ClosePopup()
	desktopApp.Settle()

	// Mobile (Android): uses ui.Popover.
	mobileApp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_attach_m", Name: "Attach Mobile", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone}))

	mobileApp.Resize(412, 840)
	mobileApp.Settle()

	mobileApp.Press("btn-attach-menu")
	mobileApp.Settle()

	hasImage := false
	hasFile := false
	for _, txt := range mobileApp.Texts() {
		if txt == "发送图片" {
			hasImage = true
		}
		if txt == "发送文件" {
			hasFile = true
		}
	}
	if !hasImage || !hasFile {
		t.Fatalf("expected 发送图片 and 发送文件 in mobile attach popover, got %v", mobileApp.Texts())
	}
}

func TestComposerAttachmentsUseFloatingPillsWithoutStripBackground(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState := state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_att_pill", Name: "Attach Pill", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return core.View{
			Style: core.Style{Width: core.Pt(900), Height: core.Pt(640)},
			Children: []core.Node{
				attachmentChip(cx, appState, state.PendingAttachment{
					ID:      "att-1",
					Name:    "Frame 2.png",
					Size:    417,
					IsImage: true,
				}, func() {}),
				telegramComposer(cx, appState, nil),
			},
		}
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))

	app.Resize(900, 640)
	app.Settle()

	chip := app.Find("composer-attachment-att-1")
	if chip == nil {
		t.Fatalf("expected composer-attachment-att-1 to exist")
	}
	if chip.Style.CornerRadius < 999 {
		t.Fatalf("expected attachment item to have full-pill CornerRadius >= 999, got %v", chip.Style.CornerRadius)
	}
	if chip.Style.Glass != core.GlassRegular {
		t.Fatalf("expected attachment item to use Liquid Glass (GlassRegular), got %v", chip.Style.Glass)
	}

	composer := app.Find("chat-composer")
	if composer == nil {
		t.Fatalf("expected chat-composer to exist")
	}
	if composer.Style.CornerRadius < 999 {
		t.Fatalf("expected chat-composer to remain full pill (>= 999), got %v", composer.Style.CornerRadius)
	}
}

func TestComposerReplyBarHasNoExtraBackground(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_reply", Name: "Reply Chat", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		appState.ReplyingTo.Set(&models.MessageItem{
			MessageID: "m1",
			MsgType:   "text",
			Body:      &models.MessageBody{Content: `{"text":"hello"}`},
		})
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Resize(900, 640)
	app.Settle()

	replyBar := app.Find("composer-reply-bar")
	if replyBar == nil {
		t.Fatalf("expected composer-reply-bar to exist")
	}
	if replyBar.Style.Background != 0 || replyBar.Style.Borders != (core.Edges{}) {
		t.Fatalf("expected composer-reply-bar to have no extra background or border, got bg=%#08x borders=%+v",
			uint32(replyBar.Style.Background), replyBar.Style.Borders)
	}
}

func TestComposerPasteClipboardImage(t *testing.T) {
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 120, 80)))

	var rootScope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rootScope = cx
		appState := state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_paste", Name: "Paste Chat", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Resize(900, 640)
	app.Settle()

	// Put a screenshot PNG on the system clipboard, then trigger "粘贴剪贴板" from the attach menu.
	rootScope.SetClipboardImage(pngBuf.Bytes())
	app.Settle()

	app.Press("btn-attach-menu")
	app.Settle()
	if len(app.PopupMenu) < 3 {
		t.Fatalf("expected 3 attach menu items, got %d", len(app.PopupMenu))
	}
	app.ChoosePopup("粘贴剪贴板")
	app.Settle()

	// Verify attachment chip and send button appear.
	if app.Find("btn-send-message") == nil {
		t.Fatal("expected btn-send-message to appear after pasting clipboard image")
	}
}

func TestComposerEmojiButtonHoverPopoverAndClickPanel(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		chat := models.ChatItem{ChatID: "oc_emoji_hover", Name: "Emoji Hover", ChatMode: "group"}
		appState.Chats.Set([]models.ChatItem{chat})
		appState.SelectedChat.Set(&chat)
		return MainView(cx, appState)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))

	app.Resize(1024, 680)
	app.Settle()

	if app.Exists("telegram-emoji-panel") {
		t.Fatalf("expected telegram-emoji-panel to be closed initially")
	}

	// Hovering over the emoji button opens the hover popover after OpenDelay (250ms).
	app.Hover("btn-emoji-picker")
	app.Advance(300 * time.Millisecond)
	app.Settle()

	if !app.Exists("telegram-emoji-panel") {
		t.Fatalf("expected telegram-emoji-panel inside hover popover after hovering btn-emoji-picker\n%s", app.Dump())
	}
	if panel := app.Find("telegram-emoji-panel"); panel == nil || panel.Frame.Size.Width != 306 {
		t.Fatalf("expected hover popover container to have no padding (panel width=306 inside 1pt border), got %v", panel.Frame.Size.Width)
	}

	// Picking an emoji in the hover popover inserts it into the composer.
	app.Press("emoji-cell-recent-r0-0")
	app.Settle()
	if app.Find("btn-send-message") == nil {
		t.Fatalf("expected btn-send-message to appear after picking emoji from hover popover")
	}

	// Clicking btn-emoji-picker closes the hover popover and opens the right-side emoji panel.
	app.Press("btn-emoji-picker")
	app.Settle()
	if !appState.ShowInspector.Get() || appState.RightPanelMode.Get() != "emoji" {
		t.Fatalf("expected ShowInspector=true and RightPanelMode=emoji after clicking btn-emoji-picker")
	}
}
