package models

import (
	"encoding/json"
	"testing"
)

func TestMessageParseContent(t *testing.T) {
	tests := []struct {
		name string
		msg  MessageItem
		want string
	}{
		{
			name: "text with mention",
			msg: MessageItem{
				MsgType: "text",
				Body:    &MessageBody{Content: `{"text":"Hello @_user_1!"}`},
				Mentions: []MessageMention{
					{Key: "@_user_1", Name: "Alice"},
				},
			},
			want: "Hello @Alice!",
		},
		{
			name: "recalled message",
			msg: MessageItem{
				MsgType: "text",
				Deleted: true,
				Body:    &MessageBody{Content: `{"text":"secret"}`},
			},
			want: "此消息已撤回",
		},
		{
			name: "file message",
			msg: MessageItem{
				MsgType: "file",
				Body:    &MessageBody{Content: `{"file_name":"report.pdf"}`},
			},
			want: "[文件] report.pdf",
		},
		{
			name: "interactive card",
			msg: MessageItem{
				MsgType: "interactive",
				Body:    &MessageBody{Content: `{"header":{"title":{"content":"审批通知"}}}`},
			},
			want: "[卡片] 审批通知",
		},
		{
			name: "post rich text",
			msg: MessageItem{
				MsgType: "post",
				Body:    &MessageBody{Content: `{"title":"周报","content":[[{"tag":"text","text":"已完成重构"}]]}`},
			},
			want: "周报\n已完成重构",
		},
		{
			name: "post markdown with files",
			msg: MessageItem{
				MsgType: "post",
				Body:    &MessageBody{Content: `{"content":[[{"tag":"md","text":"**加粗**内容"}]],"files":[{"key":"file_1","name":"spec.pdf"}]}`},
			},
			want: "**加粗**内容\n[文件] spec.pdf",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.msg.ParseContent(); got != tc.want {
				t.Fatalf("ParseContent() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestChatDisplayName(t *testing.T) {
	group := ChatItem{ChatID: "oc_1234567890", Name: "研发群", ChatMode: "group"}
	if got := group.DisplayName("Me", "ou_me"); got != "研发群" {
		t.Fatalf("group DisplayName = %q, want 研发群", got)
	}

	p2p := ChatItem{ChatID: "oc_abcdef1234", OwnerID: "ou_peer123456", P2PTargetID: "ou_target999", ChatMode: "p2p"}
	if got := p2p.DisplayName("Me", "ou_me"); got != "用户 (ou_tar)" {
		t.Fatalf("p2p DisplayName = %q, want 用户 (ou_tar)", got)
	}

	var searchItem SearchUserAPIItem
	searchItem.ID = "ou_123"
	searchItem.MetaData.I18nNames = map[string]string{"zh_cn": "张三"}
	searchItem.MetaData.EnterpriseMailAddress = "zhangsan@example.com"
	searchItem.MetaData.ChatID = "oc_p2p_123"
	u := searchItem.ToSearchedUser()
	if u.Name != "张三" || u.P2PChatID != "oc_p2p_123" {
		t.Fatalf("ToSearchedUser() = %+v", u)
	}
}

func TestBuildPostContent(t *testing.T) {
	got, err := BuildPostContent("**Hello**", []string{"img_123"}, []string{"file_456"})
	if err != nil {
		t.Fatalf("BuildPostContent failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	zhCN, ok := parsed["zh_cn"].(map[string]any)
	if !ok {
		t.Fatalf("missing zh_cn: %s", got)
	}
	content, ok := zhCN["content"].([]any)
	if !ok || len(content) != 2 {
		t.Fatalf("expected 2 content rows, got %v", zhCN["content"])
	}
	files, ok := parsed["files"].([]any)
	if !ok || len(files) != 1 {
		t.Fatalf("expected 1 file entry, got %v", parsed["files"])
	}
}

func TestParseInteractiveContent(t *testing.T) {
	msg := MessageItem{
		MessageID: "om_x100b7fad60a878a4b0f35d533b46861",
		MsgType:   "interactive",
		Body: &MessageBody{
			Content: `{"title":"授权操作通知","elements":[[{"tag":"text","text":"授权应用"},{"tag":"text","text":"：larkite\n"},{"tag":"a","href":"https://applink.feishu.cn/client/passport/account_center?path=apply_authorization","text":"撤销对该应用的历史授权"}]]}`,
		},
	}

	card := msg.ParseInteractiveContent()
	if card == nil {
		t.Fatalf("expected non-nil ParsedInteractive")
	}
	if card.Title != "授权操作通知" {
		t.Fatalf("Title = %q, want 授权操作通知", card.Title)
	}
	if len(card.Rows) != 1 || len(card.Rows[0]) != 3 {
		t.Fatalf("expected 1 row with 3 elements, got %+v", card.Rows)
	}
	if card.Rows[0][2].Tag != "a" || card.Rows[0][2].Text != "撤销对该应用的历史授权" {
		t.Fatalf("unexpected link element: %+v", card.Rows[0][2])
	}
}

func TestParsePostContentAndMediaHelpers(t *testing.T) {
	postMsg := MessageItem{
		MsgType: "post",
		Body: &MessageBody{
			Content: `{"zh_cn":{"title":"发布公告","content":[[{"tag":"text","text":"重要","style":["bold"]},{"tag":"a","text":"文档","href":"https://feishu.cn"}],[{"tag":"img","image_key":"img_abc"}],[{"tag":"code_block","language":"go","text":"fmt.Println(1)"}]]},"files":[{"file_key":"file_xyz","file_name":"notes.pdf"}]}`,
		},
	}
	parsed := postMsg.ParsePostContent()
	if parsed == nil || parsed.Title != "发布公告" {
		t.Fatalf("unexpected parsed post: %+v", parsed)
	}
	if len(parsed.Rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(parsed.Rows))
	}
	if parsed.Rows[0][0].Tag != "text" || len(parsed.Rows[0][0].Styles) != 1 || parsed.Rows[0][0].Styles[0] != "bold" {
		t.Fatalf("unexpected styled text elem: %+v", parsed.Rows[0][0])
	}
	if parsed.Rows[1][0].Tag != "img" || parsed.Rows[1][0].ImageKey != "img_abc" {
		t.Fatalf("unexpected img elem: %+v", parsed.Rows[1][0])
	}
	if len(parsed.Files) != 1 || parsed.Files[0].FileKey != "file_xyz" || parsed.Files[0].FileName != "notes.pdf" {
		t.Fatalf("unexpected files: %+v", parsed.Files)
	}

	imgMsg := MessageItem{MsgType: "image", Body: &MessageBody{Content: `{"image_key":"img_only"}`}}
	if got := imgMsg.ImageKey(); got != "img_only" {
		t.Fatalf("ImageKey() = %q, want img_only", got)
	}

	fileMsg := MessageItem{MsgType: "file", Body: &MessageBody{Content: `{"file_key":"file_only","file_name":"report.xlsx"}`}}
	if fk, fn := fileMsg.FileInfo(); fk != "file_only" || fn != "report.xlsx" {
		t.Fatalf("FileInfo() = (%q, %q), want (file_only, report.xlsx)", fk, fn)
	}
}

func TestBrandAndEndpointResolution(t *testing.T) {
	cases := []struct {
		raw      string
		want     LarkBrand
		wantOpen string
		wantAuth string
	}{
		{"", BrandFeishu, "https://open.feishu.cn", "https://accounts.feishu.cn"},
		{"feishu", BrandFeishu, "https://open.feishu.cn", "https://accounts.feishu.cn"},
		{"lark", BrandLark, "https://open.larksuite.com", "https://accounts.larksuite.com"},
		{" LARK ", BrandLark, "https://open.larksuite.com", "https://accounts.larksuite.com"},
		{"unknown", BrandFeishu, "https://open.feishu.cn", "https://accounts.feishu.cn"},
	}
	for _, tc := range cases {
		got := ParseBrand(tc.raw)
		if got != tc.want {
			t.Fatalf("ParseBrand(%q) = %q, want %q", tc.raw, got, tc.want)
		}
		ep := ResolveEndpoints(got)
		if ep.Open != tc.wantOpen || ep.Accounts != tc.wantAuth {
			t.Fatalf("ResolveEndpoints(%q) = %+v, want (%q, %q)", got, ep, tc.wantOpen, tc.wantAuth)
		}
		if ResolveOpenBaseURL(got) != tc.wantOpen {
			t.Fatalf("ResolveOpenBaseURL(%q) = %q, want %q", got, ResolveOpenBaseURL(got), tc.wantOpen)
		}
	}
}

func TestPrivacyMaskHelpers(t *testing.T) {
	if got := MaskPrivacyName(""); got != "" {
		t.Fatalf("MaskPrivacyName(\"\") = %q, want empty", got)
	}
	if got := MaskPrivacyName("张"); got != "•••" {
		t.Fatalf("MaskPrivacyName(\"张\") = %q, want •••", got)
	}
	if got := MaskPrivacyName("Alice"); got != "•••••" {
		t.Fatalf("MaskPrivacyName(\"Alice\") = %q, want •••••", got)
	}
	if got := MaskPrivacyName("Account Security Center"); got != "••••••••" {
		t.Fatalf("MaskPrivacyName(long) = %q, want 8 bullets", got)
	}

	if got := MaskPrivacyMessage("   "); got != "" {
		t.Fatalf("MaskPrivacyMessage(whitespace) = %q, want empty", got)
	}
	if got := MaskPrivacyMessage("hi"); got != "•••" {
		t.Fatalf("MaskPrivacyMessage(\"hi\") = %q, want •••", got)
	}
	if got := MaskPrivacyMessage("line1\nline 2\nline3\nline4"); got != "•••••\n••••••\n•••••" {
		t.Fatalf("MaskPrivacyMessage(multiline) = %q, want 3 masked lines", got)
	}
}
