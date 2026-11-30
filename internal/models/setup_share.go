package models

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

const setupShareScheme = "larkite"
const setupShareHost = "setup"

// SetupSharePayload holds the credential fields encoded in a shareable setup URL or QR code.
type SetupSharePayload struct {
	Brand       LarkBrand `json:"brand,omitempty"`
	Name        string    `json:"name,omitempty"`
	AppID       string    `json:"app_id"`
	AppSecret   string    `json:"app_secret"`
	RedirectURI string    `json:"redirect_uri,omitempty"`
}

// EncodeSetupURL serializes a credential configuration into a larkite://setup?... URL.
func EncodeSetupURL(p SetupSharePayload) string {
	q := url.Values{}
	q.Set("brand", string(ParseBrand(string(p.Brand))))
	q.Set("app_id", strings.TrimSpace(p.AppID))
	q.Set("app_secret", strings.TrimSpace(p.AppSecret))
	if name := strings.TrimSpace(p.Name); name != "" {
		q.Set("name", name)
	}
	if redirect := strings.TrimSpace(p.RedirectURI); redirect != "" && redirect != "http://127.0.0.1:8989/callback" {
		q.Set("redirect_uri", redirect)
	}
	u := url.URL{
		Scheme:   setupShareScheme,
		Host:     setupShareHost,
		RawQuery: q.Encode(),
	}
	return u.String()
}

// ParseSetupImport parses a larkite://setup?... URL, query string, or JSON payload into SetupSharePayload.
func ParseSetupImport(raw string) (SetupSharePayload, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return SetupSharePayload{}, errors.New("请输入或扫描配置链接")
	}

	var p SetupSharePayload
	if strings.HasPrefix(trimmed, "{") {
		if err := json.Unmarshal([]byte(trimmed), &p); err != nil {
			return SetupSharePayload{}, errors.New("JSON 配置格式无效")
		}
	} else if u, err := url.Parse(trimmed); err == nil && (u.RawQuery != "" || strings.EqualFold(u.Scheme, setupShareScheme)) {
		p = payloadFromQuery(u.Query())
	} else if q, err := url.ParseQuery(trimmed); err == nil && (q.Get("app_id") != "" || q.Get("app_secret") != "") {
		p = payloadFromQuery(q)
	} else {
		return SetupSharePayload{}, errors.New("无法识别的配置格式，请使用 larkite://setup?... 链接或 JSON")
	}

	p.Brand = ParseBrand(string(p.Brand))
	p.Name = strings.TrimSpace(p.Name)
	p.AppID = strings.TrimSpace(p.AppID)
	p.AppSecret = strings.TrimSpace(p.AppSecret)
	p.RedirectURI = strings.TrimSpace(p.RedirectURI)

	if p.AppID == "" || p.AppSecret == "" {
		return SetupSharePayload{}, errors.New("配置中缺少有效的 App ID 或 App Secret")
	}
	return p, nil
}

func payloadFromQuery(q url.Values) SetupSharePayload {
	appID := q.Get("app_id")
	if appID == "" {
		appID = q.Get("appId")
	}
	appSecret := q.Get("app_secret")
	if appSecret == "" {
		appSecret = q.Get("appSecret")
	}
	redirectURI := q.Get("redirect_uri")
	if redirectURI == "" {
		redirectURI = q.Get("redirectUri")
	}
	return SetupSharePayload{
		Brand:       LarkBrand(q.Get("brand")),
		Name:        q.Get("name"),
		AppID:       appID,
		AppSecret:   appSecret,
		RedirectURI: redirectURI,
	}
}
