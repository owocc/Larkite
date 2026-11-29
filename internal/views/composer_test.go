package views

import (
	"encoding/json"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/base/richeditor"
	"github.com/nsgo-dev/nsgo/core"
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
