package services

import (
	"encoding/json"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	keyThemeMode       = "Larkite_ThemeMode"
	keyAppConfig       = "Larkite_AppConfig"
	keyNetworkConfig   = "Larkite_NetworkConfig"
	keyAccounts        = "Larkite_Accounts"
	keyActiveAccountID = "Larkite_ActiveAccountId"
	keySecretPrefix    = "Larkite_AppSecret"
	keyP2PChatsPrefix  = "Larkite_P2PChats_"
	keyChatCachePrefix = "Larkite_ChatCache_"
	keyMsgCachePrefix  = "Larkite_MsgCache_"
)

// ChatCache persists the chat list, resolved member names, and last message previews.
type ChatCache struct {
	Chats        []models.ChatItem             `json:"chats"`
	MemberNames  map[string]string             `json:"member_names,omitempty"`
	LastMessages map[string]models.MessageItem `json:"last_messages,omitempty"`
	UpdatedAt    time.Time                     `json:"updated_at"`
}

// ThemeMode selects light, dark, or system appearance.
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

// ConfigStore persists app configuration, accounts, and secrets across platforms
// using NSGo's core.Storage and core.Secrets.
type ConfigStore struct {
	storage core.Storage
	secrets core.Secrets
}

func NewConfigStore(cx *core.Scope) *ConfigStore {
	return &ConfigStore{
		storage: cx.Storage(),
		secrets: cx.Secrets(),
	}
}

func (s *ConfigStore) LoadThemeMode() ThemeMode {
	if v, ok := s.storage.GetItem(keyThemeMode); ok {
		switch ThemeMode(v) {
		case ThemeLight, ThemeDark, ThemeSystem:
			return ThemeMode(v)
		}
	}
	return ThemeSystem
}

func (s *ConfigStore) SaveThemeMode(mode ThemeMode) {
	_ = s.storage.SetItem(keyThemeMode, string(mode))
}

func (s *ConfigStore) LoadConfig() models.AppConfig {
	cfg := models.DefaultAppConfig()
	if raw, ok := s.storage.GetItem(keyAppConfig); ok {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.Port == 0 {
		cfg.Port = 8989
	}
	if cfg.RedirectURI == "" {
		cfg.RedirectURI = "http://127.0.0.1:8989/callback"
	}
	if cfg.Scopes == "" {
		cfg.Scopes = models.DefaultScopesString()
	}
	if sec := s.readSecret(keySecretPrefix); sec != "" {
		cfg.AppSecret = sec
	}
	return cfg
}

func (s *ConfigStore) SaveConfig(cfg models.AppConfig) {
	if cfg.AppSecret != "" {
		s.writeSecret(keySecretPrefix, cfg.AppSecret)
	}
	sanitized := cfg
	sanitized.AppSecret = ""
	if b, err := json.Marshal(sanitized); err == nil {
		_ = s.storage.SetItem(keyAppConfig, string(b))
	}
}

func (s *ConfigStore) LoadNetworkConfig() models.NetworkConfig {
	cfg := models.DefaultNetworkConfig()
	if raw, ok := s.storage.GetItem(keyNetworkConfig); ok {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	if cfg.ProxyMode != models.ProxyModeSystem && cfg.ProxyMode != models.ProxyModeNone && cfg.ProxyMode != models.ProxyModeCustom {
		cfg.ProxyMode = models.ProxyModeSystem
	}
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 25
	}
	return cfg
}

func (s *ConfigStore) SaveNetworkConfig(cfg models.NetworkConfig) {
	if b, err := json.Marshal(cfg); err == nil {
		_ = s.storage.SetItem(keyNetworkConfig, string(b))
	}
}

func (s *ConfigStore) LoadAccounts() ([]models.AccountSession, string) {
	var accounts []models.AccountSession
	if raw, ok := s.storage.GetItem(keyAccounts); ok {
		_ = json.Unmarshal([]byte(raw), &accounts)
	}
	for i := range accounts {
		if sec := s.readSecret(keySecretPrefix + "_" + accounts[i].ID); sec != "" {
			accounts[i].Config.AppSecret = sec
		}
	}
	activeID, _ := s.storage.GetItem(keyActiveAccountID)
	return accounts, activeID
}

func (s *ConfigStore) SaveAccounts(accounts []models.AccountSession, activeID string) {
	sanitized := make([]models.AccountSession, len(accounts))
	for i, acc := range accounts {
		if acc.Config.AppSecret != "" {
			s.writeSecret(keySecretPrefix+"_"+acc.ID, acc.Config.AppSecret)
		}
		acc.Config.AppSecret = ""
		sanitized[i] = acc
	}
	if b, err := json.Marshal(sanitized); err == nil {
		_ = s.storage.SetItem(keyAccounts, string(b))
	}
	if activeID != "" {
		_ = s.storage.SetItem(keyActiveAccountID, activeID)
	} else {
		s.storage.RemoveItem(keyActiveAccountID)
	}
}

func (s *ConfigStore) LoadP2PChats(accountID string) []models.ChatItem {
	if accountID == "" {
		return nil
	}
	raw, ok := s.storage.GetItem(keyP2PChatsPrefix + accountID)
	if !ok {
		return nil
	}
	var chats []models.ChatItem
	_ = json.Unmarshal([]byte(raw), &chats)
	return chats
}

func (s *ConfigStore) SaveP2PChats(accountID string, chats []models.ChatItem) {
	if accountID == "" {
		return
	}
	var p2p []models.ChatItem
	for _, c := range chats {
		if c.IsP2P() {
			p2p = append(p2p, c)
		}
	}
	if b, err := json.Marshal(p2p); err == nil {
		_ = s.storage.SetItem(keyP2PChatsPrefix+accountID, string(b))
	}
}

func (s *ConfigStore) LoadChatCache(accountID string) ChatCache {
	var cache ChatCache
	if accountID == "" {
		return cache
	}
	raw, ok := s.storage.GetItem(keyChatCachePrefix + accountID)
	if !ok {
		return cache
	}
	_ = json.Unmarshal([]byte(raw), &cache)
	// Filter out any legacy entries with empty ChatID
	if len(cache.Chats) > 0 {
		clean := cache.Chats[:0]
		for _, c := range cache.Chats {
			if c.ChatID != "" {
				clean = append(clean, c)
			}
		}
		cache.Chats = clean
	}
	return cache
}

func (s *ConfigStore) SaveChatCache(accountID string, cache ChatCache) {
	if accountID == "" {
		return
	}
	if b, err := json.Marshal(cache); err == nil {
		_ = s.storage.SetItem(keyChatCachePrefix+accountID, string(b))
	}
}

func (s *ConfigStore) LoadChatMessagesCache(accountID, chatID string) []models.MessageItem {
	if accountID == "" || chatID == "" {
		return nil
	}
	raw, ok := s.storage.GetItem(keyMsgCachePrefix + accountID + "_" + chatID)
	if !ok {
		return nil
	}
	var msgs []models.MessageItem
	_ = json.Unmarshal([]byte(raw), &msgs)
	return msgs
}

func (s *ConfigStore) SaveChatMessagesCache(accountID, chatID string, msgs []models.MessageItem) {
	if accountID == "" || chatID == "" {
		return
	}
	if len(msgs) > 40 {
		msgs = msgs[len(msgs)-40:]
	}
	if b, err := json.Marshal(msgs); err == nil {
		_ = s.storage.SetItem(keyMsgCachePrefix+accountID+"_"+chatID, string(b))
	}
}

func (s *ConfigStore) readSecret(account string) string {
	if val, ok, err := s.secrets.Get(account); err == nil && ok {
		return val
	}
	// Fallback for platforms without native Secret Service (e.g. Web/headless)
	if val, ok := s.storage.GetItem("secret_" + account); ok {
		return val
	}
	return ""
}

func (s *ConfigStore) writeSecret(account, value string) {
	if err := s.secrets.Set(account, value); err == nil {
		return
	}
	_ = s.storage.SetItem("secret_"+account, value)
}
