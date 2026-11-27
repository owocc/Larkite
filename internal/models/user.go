package models

import "time"

// UserInfoResponse wraps Feishu /authen/v1/user_info response.
type UserInfoResponse struct {
	Code int       `json:"code"`
	Msg  string    `json:"msg"`
	Data *UserInfo `json:"data"`
}

// UserInfo represents a Feishu user profile.
type UserInfo struct {
	Name            string `json:"name"`
	EnName          string `json:"en_name"`
	AvatarURL       string `json:"avatar_url"`
	AvatarThumb     string `json:"avatar_thumb"`
	AvatarMiddle    string `json:"avatar_middle"`
	AvatarBig       string `json:"avatar_big"`
	OpenID          string `json:"open_id"`
	UnionID         string `json:"union_id"`
	Email           string `json:"email"`
	EnterpriseEmail string `json:"enterprise_email"`
	UserID          string `json:"user_id"`
	Mobile          string `json:"mobile"`
	TenantKey       string `json:"tenant_key"`
	EmployeeNo      string `json:"employee_no"`
}

func (u *UserInfo) DisplayName() string {
	if u == nil {
		return "飞书用户"
	}
	if u.Name != "" {
		return u.Name
	}
	if u.EnName != "" {
		return u.EnName
	}
	return "飞书用户"
}

func (u *UserInfo) BestAvatarURL() string {
	if u == nil {
		return ""
	}
	for _, url := range []string{u.AvatarMiddle, u.AvatarThumb, u.AvatarBig, u.AvatarURL} {
		if url != "" {
			return url
		}
	}
	return ""
}

// AccountSession stores a saved account profile for multi-account switching.
type AccountSession struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	EnName       string      `json:"en_name,omitempty"`
	AvatarURL    string      `json:"avatar_url,omitempty"`
	Email        string      `json:"email,omitempty"`
	Mobile       string      `json:"mobile,omitempty"`
	TenantKey    string      `json:"tenant_key,omitempty"`
	TokenType    TokenType   `json:"token_type"`
	Session      UserSession `json:"session"`
	Config       AppConfig   `json:"config"`
	CreatedAt    time.Time   `json:"created_at"`
	LastActiveAt time.Time   `json:"last_active_at"`
}

func (a AccountSession) DisplayName() string {
	if a.Name != "" {
		return a.Name
	}
	if a.EnName != "" {
		return a.EnName
	}
	prefix := a.ID
	if len(prefix) > 6 {
		prefix = prefix[:6]
	}
	return "飞书账号 (" + prefix + ")"
}

// ChatMemberListResponse wraps Feishu /im/v1/chats/:chat_id/members.
type ChatMemberListResponse struct {
	Code int                 `json:"code"`
	Msg  string              `json:"msg"`
	Data *ChatMemberListData `json:"data"`
}

type ChatMemberListData struct {
	Items       []ChatMemberItem `json:"items"`
	PageToken   string           `json:"page_token"`
	HasMore     bool             `json:"has_more"`
	MemberTotal int              `json:"member_total"`
}

type ChatMemberItem struct {
	MemberID     string `json:"member_id"`
	MemberIDType string `json:"member_id_type"`
	Name         string `json:"name"`
	TenantKey    string `json:"tenant_key"`
}

func (m ChatMemberItem) DisplayName() string {
	if m.Name != "" {
		return m.Name
	}
	prefix := m.MemberID
	if len(prefix) > 6 {
		prefix = prefix[:6]
	}
	return "成员 (" + prefix + ")"
}
