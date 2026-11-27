package views

import (
	"encoding/json"
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/base/richeditor"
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
