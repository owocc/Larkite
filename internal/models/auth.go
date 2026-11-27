package models

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// LarkBrand represents the Lark platform brand:
// "feishu" targets China-mainland (open.feishu.cn), "lark" targets international (open.larksuite.com).
type LarkBrand string

const (
	BrandFeishu LarkBrand = "feishu"
	BrandLark   LarkBrand = "lark"
)

// ParseBrand normalizes a brand string (case-insensitive, whitespace-tolerant);
// anything other than "lark" normalizes to BrandFeishu.
func ParseBrand(value string) LarkBrand {
	if strings.ToLower(strings.TrimSpace(value)) == "lark" {
		return BrandLark
	}
	return BrandFeishu
}

// DisplayName returns a human-readable label for the brand.
func (b LarkBrand) DisplayName() string {
	switch ParseBrand(string(b)) {
	case BrandLark:
		return "Lark (海外版)"
	default:
		return "飞书"
	}
}

// Endpoints holds resolved OpenAPI and OAuth endpoint base URLs for a brand.
type Endpoints struct {
	Open     string // e.g. "https://open.feishu.cn" or "https://open.larksuite.com"
	Accounts string // e.g. "https://accounts.feishu.cn" or "https://accounts.larksuite.com"
}

// ResolveEndpoints resolves OpenAPI and Accounts endpoint URLs for the given brand.
func ResolveEndpoints(brand LarkBrand) Endpoints {
	switch ParseBrand(string(brand)) {
	case BrandLark:
		return Endpoints{
			Open:     "https://open.larksuite.com",
			Accounts: "https://accounts.larksuite.com",
		}
	default:
		return Endpoints{
			Open:     "https://open.feishu.cn",
			Accounts: "https://accounts.feishu.cn",
		}
	}
}

// ResolveOpenBaseURL returns the Open API base URL for the given brand.
func ResolveOpenBaseURL(brand LarkBrand) string {
	return ResolveEndpoints(brand).Open
}

// TokenType represents the authentication token mode.
type TokenType string

const (
	TokenTypeUserAccess   TokenType = "user_access_token"
	TokenTypeTenantAccess TokenType = "tenant_access_token"
	TokenTypeDirect       TokenType = "direct_token"
)

func (t TokenType) DisplayName() string {
	switch t {
	case TokenTypeUserAccess:
		return "User Access Token"
	case TokenTypeTenantAccess:
		return "Tenant Access Token"
	case TokenTypeDirect:
		return "Direct Token"
	default:
		return string(t)
	}
}

// AppConfig stores Feishu/Lark Open Platform application credentials and OAuth settings.
type AppConfig struct {
	Brand       LarkBrand `json:"brand,omitempty"`
	AppID       string    `json:"app_id"`
	AppSecret   string    `json:"app_secret,omitempty"`
	RedirectURI string    `json:"redirect_uri"`
	Scopes      string    `json:"scopes"`
	Port        int       `json:"port"`
}

// EffectiveBrand returns the normalized brand for this config.
func (c AppConfig) EffectiveBrand() LarkBrand {
	return ParseBrand(string(c.Brand))
}

// DefaultAppConfig returns the default OAuth configuration.
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Brand:       BrandFeishu,
		RedirectURI: "http://127.0.0.1:8989/callback",
		Scopes:      DefaultScopesString(),
		Port:        8989,
	}
}

var credSeq atomic.Uint64

// NewCredentialID generates a unique identifier for an AppCredential.
func NewCredentialID() string {
	seq := credSeq.Add(1)
	return fmt.Sprintf("cred_%d_%d", time.Now().UnixNano(), seq)
}

// AppCredential stores a named application credential profile that can be marked
// as default and bound immutably to logged-in accounts.
type AppCredential struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Brand       LarkBrand `json:"brand,omitempty"`
	AppID       string    `json:"app_id"`
	AppSecret   string    `json:"app_secret,omitempty"`
	RedirectURI string    `json:"redirect_uri"`
	Scopes      string    `json:"scopes"`
	Port        int       `json:"port"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// EffectiveBrand returns the normalized brand for this credential.
func (c AppCredential) EffectiveBrand() LarkBrand {
	return ParseBrand(string(c.Brand))
}

// DisplayName returns the credential's human-readable label.
func (c AppCredential) DisplayName() string {
	if c.Name != "" {
		return c.Name
	}
	if c.AppID != "" {
		return c.AppID
	}
	return "未命名凭证"
}

// ToAppConfig converts the credential into a runtime AppConfig with defaults filled.
func (c AppCredential) ToAppConfig() AppConfig {
	port := c.Port
	if port == 0 {
		port = 8989
	}
	redirect := c.RedirectURI
	if redirect == "" {
		redirect = "http://127.0.0.1:8989/callback"
	}
	scopes := c.Scopes
	if scopes == "" {
		scopes = DefaultScopesString()
	}
	return AppConfig{
		Brand:       c.EffectiveBrand(),
		AppID:       c.AppID,
		AppSecret:   c.AppSecret,
		RedirectURI: redirect,
		Scopes:      scopes,
		Port:        port,
	}
}

// UserSession holds the active authentication session and user profile.
type UserSession struct {
	TokenType    TokenType  `json:"token_type"`
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	User         *UserInfo  `json:"user,omitempty"`
}

// IsExpired returns true if the session has an expiration timestamp in the past (with 60s buffer).
func (s *UserSession) IsExpired() bool {
	if s == nil || s.ExpiresAt == nil {
		return false
	}
	return time.Now().Add(60 * time.Second).After(*s.ExpiresAt)
}

// TokenData represents nested OAuth token fields.
type TokenData struct {
	AccessToken           string `json:"access_token"`
	RefreshToken          string `json:"refresh_token"`
	ExpiresIn             int    `json:"expires_in"`
	RefreshTokenExpiresIn int    `json:"refresh_token_expires_in"`
	TokenType             string `json:"token_type"`
	Scope                 string `json:"scope"`
}

// TokenResponse represents Feishu OAuth v2 token exchange response.
type TokenResponse struct {
	Code                  int        `json:"code"`
	Msg                   string     `json:"msg"`
	Error                 string     `json:"error"`
	ErrorDescription      string     `json:"error_description"`
	AccessToken           string     `json:"access_token"`
	ExpiresIn             int        `json:"expires_in"`
	RefreshToken          string     `json:"refresh_token"`
	RefreshTokenExpiresIn int        `json:"refresh_token_expires_in"`
	TokenType             string     `json:"token_type"`
	Scope                 string     `json:"scope"`
	Data                  *TokenData `json:"data"`
}

func (r TokenResponse) FinalAccessToken() string {
	if r.AccessToken != "" {
		return r.AccessToken
	}
	if r.Data != nil {
		return r.Data.AccessToken
	}
	return ""
}

func (r TokenResponse) FinalRefreshToken() string {
	if r.RefreshToken != "" {
		return r.RefreshToken
	}
	if r.Data != nil {
		return r.Data.RefreshToken
	}
	return ""
}

func (r TokenResponse) FinalExpiresIn() int {
	if r.ExpiresIn > 0 {
		return r.ExpiresIn
	}
	if r.Data != nil && r.Data.ExpiresIn > 0 {
		return r.Data.ExpiresIn
	}
	return 7140
}

// TenantTokenResponse represents Feishu internal tenant_access_token response.
type TenantTokenResponse struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
}

// ScopeInfo describes a Feishu OpenAPI permission scope.
type ScopeInfo struct {
	Key         string
	Name        string
	Description string
	Category    string
	Essential   bool
}

// RecommendedScopes lists the standard Feishu OAuth scopes supported by Larkite.
var RecommendedScopes = []ScopeInfo{
	{Key: "im:message", Name: "获取与发送单聊、群组消息", Description: "接收和发送私聊与群聊消息", Category: "消息与会话", Essential: true},
	{Key: "im:message:readonly", Name: "读取单聊、群组消息", Description: "只读获取私聊与群聊消息", Category: "消息与会话", Essential: true},
	{Key: "im:message.p2p_msg:get_as_user", Name: "以用户身份获取单聊消息", Description: "以当前用户权限读取私聊消息", Category: "消息与会话", Essential: true},
	{Key: "im:message.group_msg:get_as_user", Name: "以用户身份获取群聊消息", Description: "以当前用户权限读取群聊消息", Category: "消息与会话", Essential: true},
	{Key: "im:message.send_as_user", Name: "以用户身份发送消息", Description: "以当前用户身份发送私聊/群聊消息", Category: "消息与会话", Essential: false},
	{Key: "im:message:send_as_bot", Name: "以应用身份发送消息", Description: "以机器人身份发送消息", Category: "消息与会话", Essential: false},
	{Key: "im:message:recall", Name: "撤回消息", Description: "撤回已发送的消息", Category: "消息与会话", Essential: false},
	{Key: "im:message.reactions:write_only", Name: "添加表情回复", Description: "为消息添加 Emoji 点赞表情", Category: "消息与会话", Essential: false},
	{Key: "im:resource", Name: "上传与读取图片文件", Description: "上传图片并在聊天中发送图片消息", Category: "消息与会话", Essential: true},
	{Key: "im:chat", Name: "获取与更新群信息", Description: "获取群组属性并管理群组", Category: "群组与群成员", Essential: true},
	{Key: "im:chat:read", Name: "读取会话与私聊列表", Description: "拉取群聊与单聊列表及基本信息", Category: "群组与群成员", Essential: true},
	{Key: "im:chat:readonly", Name: "获取群信息 (只读)", Description: "查询群名称、头像与属性", Category: "群组与群成员", Essential: true},
	{Key: "im:chat.members:read", Name: "查看群成员", Description: "获取群内所有成员列表", Category: "群组与群成员", Essential: true},
	{Key: "im:chat:create", Name: "创建群组", Description: "创建群聊与单聊会话", Category: "群组与群成员", Essential: false},
	{Key: "contact:user.base:readonly", Name: "获取用户基本信息", Description: "获取用户名、头像等基本资料", Category: "通讯录与用户", Essential: true},
	{Key: "contact:user.basic_profile:readonly", Name: "批量获取用户基础资料", Description: "用于解析私聊与消息发送者名称", Category: "通讯录与用户", Essential: true},
	{Key: "contact:user:search", Name: "搜索企业联系人", Description: "按姓名搜索同事并获取单聊会话", Category: "通讯录与用户", Essential: false},
	{Key: "contact:contact.base:readonly", Name: "读取通讯录基础信息", Description: "以应用身份读取通讯录用户基础信息", Category: "通讯录与用户", Essential: false},
	{Key: "offline_access", Name: "离线访问 (Refresh Token)", Description: "允许应用在后台自动续期用户 Token", Category: "系统与凭证", Essential: true},
}

func DefaultScopesString() string {
	out := ""
	for i, s := range RecommendedScopes {
		if i > 0 {
			out += " "
		}
		out += s.Key
	}
	return out
}

func EssentialScopesString() string {
	out := ""
	for _, s := range RecommendedScopes {
		if !s.Essential {
			continue
		}
		if out != "" {
			out += " "
		}
		out += s.Key
	}
	return out
}
