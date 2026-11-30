package models

// ChatFilterMode filters the chat sidebar list.
type ChatFilterMode string

const (
	ChatFilterAll      ChatFilterMode = "all"
	ChatFilterP2P      ChatFilterMode = "p2p"
	ChatFilterGroup    ChatFilterMode = "group"
	ChatFilterInternal ChatFilterMode = "internal"
	ChatFilterExternal ChatFilterMode = "external"
)

func (m ChatFilterMode) Label() string {
	switch m {
	case ChatFilterAll:
		return "全部"
	case ChatFilterP2P:
		return "私聊"
	case ChatFilterGroup:
		return "群聊"
	case ChatFilterInternal:
		return "内部"
	case ChatFilterExternal:
		return "外部"
	default:
		return "全部"
	}
}

// ChatListResponse wraps Feishu /im/v1/chats.
type ChatListResponse struct {
	Code int           `json:"code"`
	Msg  string        `json:"msg"`
	Data *ChatListData `json:"data"`
}

type ChatListData struct {
	Items     []ChatItem `json:"items"`
	PageToken string     `json:"page_token"`
	HasMore   bool       `json:"has_more"`
}

// ChatDetailResponse wraps Feishu /im/v1/chats/:chat_id.
type ChatDetailResponse struct {
	Code int       `json:"code"`
	Msg  string    `json:"msg"`
	Data *ChatItem `json:"data"`
}

// ChatItem represents a Feishu group or P2P chat.
type ChatItem struct {
	ChatID        string `json:"chat_id"`
	Avatar        string `json:"avatar"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	OwnerID       string `json:"owner_id"`
	OwnerIDType   string `json:"owner_id_type"`
	External      bool   `json:"external"`
	TenantKey     string `json:"tenant_key"`
	ChatStatus    string `json:"chat_status"`
	ChatMode      string `json:"chat_mode"`
	ChatType      string `json:"chat_type"`
	ChatTag       string `json:"chat_tag"`
	UserCount     string `json:"user_count"`
	BotCount      string `json:"bot_count"`
	P2PTargetType string `json:"p2p_target_type,omitempty"`
	P2PTargetID   string `json:"p2p_target_id,omitempty"`
}

func (c ChatItem) IsP2P() bool {
	return c.ChatMode == "p2p"
}

func (c ChatItem) IsDissolved() bool {
	return c.ChatStatus == "dissolved" || c.ChatStatus == "dissolved_save"
}

func (c ChatItem) DisplayName(currentUserName, currentUserID string) string {
	if c.IsP2P() {
		if c.Name != "" && c.Name != currentUserName {
			return c.Name
		}
		if c.Description != "" && c.Description != "单聊会话" && c.Description != currentUserName {
			return c.Description
		}
		targetID := c.P2PTargetID
		if targetID == "" && c.OwnerID != "" && c.OwnerID != currentUserID {
			targetID = c.OwnerID
		}
		if targetID != "" {
			p := targetID
			if len(p) > 6 {
				p = p[:6]
			}
			return "用户 (" + p + ")"
		}
		p := c.ChatID
		if len(p) > 8 {
			p = p[:8]
		}
		return "私聊 (" + p + ")"
	}
	if c.Name != "" {
		return c.Name
	}
	p := c.ChatID
	if len(p) > 8 {
		p = p[:8]
	}
	return "未命名群组 (" + p + ")"
}

func (c ChatItem) ModeDescription() string {
	switch c.ChatMode {
	case "p2p":
		return "单聊 / 私聊"
	case "group":
		return "群聊"
	case "topic":
		return "话题群"
	default:
		if c.IsP2P() {
			return "单聊 / 私聊"
		}
		return "群聊"
	}
}

func (c ChatItem) StatusDescription() string {
	switch c.ChatStatus {
	case "dissolved":
		return "已解散"
	case "dissolved_save":
		return "已解散并归档"
	default:
		return "正常"
	}
}
