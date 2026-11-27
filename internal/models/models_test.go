package models

import "testing"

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
