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
	CredentialID string      `json:"credential_id,omitempty"`
	Brand        LarkBrand   `json:"brand,omitempty"`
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

// EffectiveBrand returns the normalized platform brand bound to this account.
func (a AccountSession) EffectiveBrand() LarkBrand {
	if a.Brand != "" {
		return ParseBrand(string(a.Brand))
	}
	if a.Config.Brand != "" {
		return ParseBrand(string(a.Config.Brand))
	}
	return BrandFeishu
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

// BasicBatchUsersResponse wraps POST /open-apis/contact/v3/users/basic_batch.
type BasicBatchUsersResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data *struct {
		Users []BasicUserItem `json:"users"`
	} `json:"data"`
}

type ContactAvatar struct {
	Avatar72     string `json:"avatar_72"`
	Avatar240    string `json:"avatar_240"`
	Avatar640    string `json:"avatar_640"`
	AvatarOrigin string `json:"avatar_origin"`
}

func (a *ContactAvatar) BestURL() string {
	if a == nil {
		return ""
	}
	for _, u := range []string{a.Avatar240, a.Avatar72, a.Avatar640, a.AvatarOrigin} {
		if u != "" {
			return u
		}
	}
	return ""
}

type BasicUserItem struct {
	UserID string         `json:"user_id"`
	OpenID string         `json:"open_id"`
	Name   string         `json:"name"`
	EnName string         `json:"en_name"`
	Avatar *ContactAvatar `json:"avatar,omitempty"`
}

func (u BasicUserItem) EffectiveID() string {
	if u.OpenID != "" {
		return u.OpenID
	}
	return u.UserID
}

func (u BasicUserItem) DisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.EnName
}

func (u BasicUserItem) BestAvatarURL() string {
	return u.Avatar.BestURL()
}

// SearchUserResponse wraps POST /open-apis/contact/v3/users/search.
type SearchUserResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data *struct {
		Items     []SearchUserAPIItem `json:"items"`
		HasMore   bool                `json:"has_more"`
		PageToken string              `json:"page_token"`
	} `json:"data"`
}

type SearchUserAPIItem struct {
	ID          string `json:"id"`
	DisplayInfo string `json:"display_info"`
	MetaData    struct {
		I18nNames             map[string]string `json:"i18n_names"`
		MailAddress           string            `json:"mail_address"`
		EnterpriseMailAddress string            `json:"enterprise_mail_address"`
		ChatID                string            `json:"chat_id"`
	} `json:"meta_data"`
}

type SearchedUser struct {
	OpenID    string
	Name      string
	Email     string
	P2PChatID string
}

func (item SearchUserAPIItem) ToSearchedUser() SearchedUser {
	name := ""
	for _, k := range []string{"zh_cn", "en_us", "ja_jp"} {
		if v := item.MetaData.I18nNames[k]; v != "" {
			name = v
			break
		}
	}
	if name == "" {
		for _, v := range item.MetaData.I18nNames {
			if v != "" {
				name = v
				break
			}
		}
	}
	if name == "" {
		name = item.ID
	}
	email := item.MetaData.EnterpriseMailAddress
	if email == "" {
		email = item.MetaData.MailAddress
	}
	return SearchedUser{
		OpenID:    item.ID,
		Name:      name,
		Email:     email,
		P2PChatID: item.MetaData.ChatID,
	}
}
