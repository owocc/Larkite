package services

import (
	"encoding/json"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
)

const (
	keyThemeMode         = "Larkite_ThemeMode"
	keyThemePreset       = "Larkite_ThemePreset"
	keyAccentColor       = "Larkite_AccentColor"
	keyAppConfig         = "Larkite_AppConfig"
	keyCredentials       = "Larkite_AppCredentials"
	keyNetworkConfig     = "Larkite_NetworkConfig"
	keyAccounts          = "Larkite_Accounts"
	keyActiveAccountID   = "Larkite_ActiveAccountId"
	keySecretPrefix      = "Larkite_AppSecret"
	keyCredSecretPrefix  = "Larkite_CredSecret"
	keyP2PChatsPrefix    = "Larkite_P2PChats_"
	keyChatCachePrefix   = "Larkite_ChatCache_"
	keyMsgCachePrefix    = "Larkite_MsgCache_"
	keyActiveWallpaperID = "Larkite_ActiveWallpaperID"
	keyCustomWallpapers  = "Larkite_CustomWallpapers"
	keyWallpaperConfig   = "Larkite_WallpaperConfig"
	keyPowerSavingConfig = "Larkite_PowerSavingConfig"
	keyGeneralConfig     = "Larkite_GeneralConfig"
	keyChatStyleConfig   = "Larkite_ChatStyleConfig"
	keyDeveloperConfig   = "Larkite_DeveloperConfig"
	keyCacheConfig       = "Larkite_CacheConfig"
	keyPollingConfig     = "Larkite_PollingConfig"
	keyNotificationCfg   = "Larkite_NotificationConfig"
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

// NewConfigStoreWith creates a ConfigStore with explicit storage and secrets backends.
func NewConfigStoreWith(storage core.Storage, secrets core.Secrets) *ConfigStore {
	return &ConfigStore{
		storage: storage,
		secrets: secrets,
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

func (s *ConfigStore) LoadThemePreset() string {
	if v, ok := s.storage.GetItem(keyThemePreset); ok && v != "" {
		return v
	}
	return "default"
}

func (s *ConfigStore) SaveThemePreset(id string) {
	_ = s.storage.SetItem(keyThemePreset, id)
}

func (s *ConfigStore) LoadAccentColor() string {
	v, _ := s.storage.GetItem(keyAccentColor)
	return v
}

func (s *ConfigStore) SaveAccentColor(hex string) {
	if hex == "" {
		s.storage.RemoveItem(keyAccentColor)
		return
	}
	_ = s.storage.SetItem(keyAccentColor, hex)
}

func (s *ConfigStore) LoadActiveWallpaperID() string {
	v, _ := s.storage.GetItem(keyActiveWallpaperID)
	return v
}

func (s *ConfigStore) SaveActiveWallpaperID(id string) {
	if id == "" {
		s.storage.RemoveItem(keyActiveWallpaperID)
		return
	}
	_ = s.storage.SetItem(keyActiveWallpaperID, id)
}

func (s *ConfigStore) LoadCustomWallpapers() []models.WallpaperItem {
	var items []models.WallpaperItem
	if raw, ok := s.storage.GetItem(keyCustomWallpapers); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &items)
	}
	return items
}

func (s *ConfigStore) SaveCustomWallpapers(items []models.WallpaperItem) {
	if b, err := json.Marshal(items); err == nil {
		_ = s.storage.SetItem(keyCustomWallpapers, string(b))
	}
}

func (s *ConfigStore) LoadWallpaperConfig() models.WallpaperConfig {
	cfg := models.DefaultWallpaperConfig()
	if raw, ok := s.storage.GetItem(keyWallpaperConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg.Clamp()
}

func (s *ConfigStore) SaveWallpaperConfig(cfg models.WallpaperConfig) {
	if b, err := json.Marshal(cfg.Clamp()); err == nil {
		_ = s.storage.SetItem(keyWallpaperConfig, string(b))
	}
}

func (s *ConfigStore) LoadPowerSavingConfig() models.PowerSavingConfig {
	cfg := models.DefaultPowerSavingConfig()
	if raw, ok := s.storage.GetItem(keyPowerSavingConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg
}

func (s *ConfigStore) SavePowerSavingConfig(cfg models.PowerSavingConfig) {
	if b, err := json.Marshal(cfg); err == nil {
		_ = s.storage.SetItem(keyPowerSavingConfig, string(b))
	}
}

func (s *ConfigStore) LoadGeneralConfig() models.GeneralConfig {
	cfg := models.DefaultGeneralConfig()
	if raw, ok := s.storage.GetItem(keyGeneralConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg
}

func (s *ConfigStore) SaveGeneralConfig(cfg models.GeneralConfig) {
	if b, err := json.Marshal(cfg); err == nil {
		_ = s.storage.SetItem(keyGeneralConfig, string(b))
	}
}

func (s *ConfigStore) LoadChatStyleConfig() models.ChatStyleConfig {
	cfg := models.DefaultChatStyleConfig()
	if raw, ok := s.storage.GetItem(keyChatStyleConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg.Normalize()
}

func (s *ConfigStore) SaveChatStyleConfig(cfg models.ChatStyleConfig) {
	if b, err := json.Marshal(cfg.Normalize()); err == nil {
		_ = s.storage.SetItem(keyChatStyleConfig, string(b))
	}
}

func (s *ConfigStore) LoadDeveloperConfig() models.DeveloperConfig {
	cfg := models.DefaultDeveloperConfig()
	if raw, ok := s.storage.GetItem(keyDeveloperConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg
}

func (s *ConfigStore) SaveDeveloperConfig(cfg models.DeveloperConfig) {
	if b, err := json.Marshal(cfg); err == nil {
		_ = s.storage.SetItem(keyDeveloperConfig, string(b))
	}
}

func (s *ConfigStore) LoadCacheConfig() models.CacheConfig {
	cfg := models.DefaultCacheConfig()
	if raw, ok := s.storage.GetItem(keyCacheConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg.Normalize()
}

func (s *ConfigStore) SaveCacheConfig(cfg models.CacheConfig) {
	if b, err := json.Marshal(cfg.Normalize()); err == nil {
		_ = s.storage.SetItem(keyCacheConfig, string(b))
	}
}

func (s *ConfigStore) LoadPollingConfig() models.PollingConfig {
	cfg := models.DefaultPollingConfig()
	if raw, ok := s.storage.GetItem(keyPollingConfig); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg.Normalize()
}

func (s *ConfigStore) SavePollingConfig(cfg models.PollingConfig) {
	if b, err := json.Marshal(cfg.Normalize()); err == nil {
		_ = s.storage.SetItem(keyPollingConfig, string(b))
	}
}

func (s *ConfigStore) LoadNotificationConfig() models.NotificationConfig {
	cfg := models.DefaultNotificationConfig()
	if raw, ok := s.storage.GetItem(keyNotificationCfg); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg.Normalize()
}

func (s *ConfigStore) SaveNotificationConfig(cfg models.NotificationConfig) {
	if b, err := json.Marshal(cfg.Normalize()); err == nil {
		_ = s.storage.SetItem(keyNotificationCfg, string(b))
	}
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
	cfg.Brand = models.ParseBrand(string(cfg.Brand))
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

// LoadCredentials loads all saved application credentials, migrating any legacy
// single AppConfig on first run and ensuring at most one default credential.
func (s *ConfigStore) LoadCredentials() []models.AppCredential {
	var creds []models.AppCredential
	raw, ok := s.storage.GetItem(keyCredentials)
	if ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &creds)
	} else {
		// Migrate legacy single AppConfig if present.
		legacy := s.LoadConfig()
		if legacy.AppID != "" {
			now := time.Now()
			creds = []models.AppCredential{{
				ID:          models.NewCredentialID(),
				Name:        "默认应用凭证",
				Brand:       legacy.EffectiveBrand(),
				AppID:       legacy.AppID,
				AppSecret:   legacy.AppSecret,
				RedirectURI: legacy.RedirectURI,
				Scopes:      legacy.Scopes,
				Port:        legacy.Port,
				IsDefault:   true,
				CreatedAt:   now,
				UpdatedAt:   now,
			}}
			s.SaveCredentials(creds)
			return creds
		}
	}

	hasDefault := false
	for i := range creds {
		if creds[i].ID == "" {
			creds[i].ID = models.NewCredentialID()
		}
		creds[i].Brand = models.ParseBrand(string(creds[i].Brand))
		if creds[i].Port == 0 {
			creds[i].Port = 8989
		}
		if creds[i].RedirectURI == "" {
			creds[i].RedirectURI = "http://127.0.0.1:8989/callback"
		}
		if creds[i].Scopes == "" {
			creds[i].Scopes = models.DefaultScopesString()
		}
		if sec := s.readSecret(keyCredSecretPrefix + "_" + creds[i].ID); sec != "" {
			creds[i].AppSecret = sec
		}
		if creds[i].IsDefault {
			if hasDefault {
				creds[i].IsDefault = false
			} else {
				hasDefault = true
			}
		}
	}
	if !hasDefault && len(creds) > 0 {
		creds[0].IsDefault = true
	}
	return creds
}

// SaveCredentials persists all application credentials and stores their secrets securely.
func (s *ConfigStore) SaveCredentials(creds []models.AppCredential) {
	sanitized := make([]models.AppCredential, len(creds))
	var defaultCfg *models.AppConfig
	for i, c := range creds {
		if c.AppSecret != "" {
			s.writeSecret(keyCredSecretPrefix+"_"+c.ID, c.AppSecret)
		}
		if c.IsDefault && defaultCfg == nil {
			cfg := c.ToAppConfig()
			defaultCfg = &cfg
		}
		c.AppSecret = ""
		sanitized[i] = c
	}
	if b, err := json.Marshal(sanitized); err == nil {
		_ = s.storage.SetItem(keyCredentials, string(b))
	}
	if defaultCfg != nil {
		s.SaveConfig(*defaultCfg)
	}
}

// DeleteCredentialSecret removes any stored secret for a deleted credential.
func (s *ConfigStore) DeleteCredentialSecret(credID string) {
	if credID == "" {
		return
	}
	acct := keyCredSecretPrefix + "_" + credID
	_ = s.secrets.Delete(acct)
	s.storage.RemoveItem("secret_" + acct)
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
		accounts[i].Brand = accounts[i].EffectiveBrand()
		accounts[i].Config.Brand = accounts[i].Brand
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
