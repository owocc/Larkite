//go:build js || wasm

package services

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/larkite/larkite/internal/models"
)

func ResolveCacheRootDir(_ string) string { return "" }

func SanitizeAccountDirName(accountID string) string {
	if strings.TrimSpace(accountID) == "" {
		return "default"
	}
	return strings.TrimSpace(accountID)
}

type CacheManager struct {
	mu       sync.Mutex
	cfg      models.CacheConfig
	accounts map[string]*AccountCache
}

func NewCacheManager(_ string, cfg models.CacheConfig) (*CacheManager, error) {
	return &CacheManager{
		cfg:      cfg.Normalize(),
		accounts: make(map[string]*AccountCache),
	}, nil
}

func (m *CacheManager) SetLinkPreviewDBPath(_ string) {}
func (m *CacheManager) RootDir() string               { return "" }
func (m *CacheManager) AccountDir(_ string) string    { return "" }

func (m *CacheManager) Config() models.CacheConfig {
	if m == nil {
		return models.DefaultCacheConfig()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

func (m *CacheManager) UpdateConfig(cfg models.CacheConfig) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.cfg = cfg.Normalize()
	m.mu.Unlock()
}

func (m *CacheManager) Account(accountID string) (*AccountCache, error) {
	if m == nil {
		return nil, fmt.Errorf("cache manager is nil")
	}
	if strings.TrimSpace(accountID) == "" {
		accountID = "default"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if ac, ok := m.accounts[accountID]; ok {
		return ac, nil
	}
	ac := &AccountCache{
		accountID: accountID,
		meta:      make(map[string]string),
		chats:     make(map[string]models.ChatItem),
		messages:  make(map[string]map[string]models.MessageItem),
		members:   make(map[string][]models.ChatMemberItem),
		users:     make(map[string]models.BasicUserItem),
		media:     make(map[string]wasmMediaEntry),
	}
	m.accounts[accountID] = ac
	return ac, nil
}

func (m *CacheManager) Close() error { return nil }

func (m *CacheManager) RemoveAccount(accountID string) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	delete(m.accounts, accountID)
	m.mu.Unlock()
	return nil
}

func (m *CacheManager) ClearCategories(accountID string, cats []models.MediaCategory, clearStructuredDB bool) error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	var targets []*AccountCache
	if accountID != "" {
		if ac, ok := m.accounts[accountID]; ok {
			targets = append(targets, ac)
		}
	} else {
		for _, ac := range m.accounts {
			targets = append(targets, ac)
		}
	}
	m.mu.Unlock()
	for _, ac := range targets {
		if len(cats) > 0 {
			_ = ac.ClearMedia(cats)
		}
		if clearStructuredDB {
			_ = ac.ClearStructuredCache()
		}
	}
	return nil
}

func (m *CacheManager) EnforceAll() error { return nil }

func (m *CacheManager) Stats(_ ...string) models.TotalCacheStats {
	out := models.TotalCacheStats{}
	if m == nil {
		return out
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ac := range m.accounts {
		st := ac.Stats()
		out.Accounts = append(out.Accounts, st)
		out.TotalImageBytes += st.ImageBytes
		out.TotalVideoBytes += st.VideoBytes
		out.TotalStickerBytes += st.StickerBytes
		out.TotalFileBytes += st.FileBytes
		out.TotalChatCount += st.ChatCount
		out.TotalMessageCount += st.MessageCount
	}
	return out
}

type wasmMediaEntry struct {
	cat  models.MediaCategory
	data []byte
}

type CachedChatSnapshot struct {
	Chats        []models.ChatItem
	HydratedAt   map[string]time.Time
	LastMessages map[string]models.MessageItem
	ByID         map[string]models.ChatItem
}

type AccountCache struct {
	accountID string
	mu        sync.Mutex
	meta      map[string]string
	chats     map[string]models.ChatItem
	messages  map[string]map[string]models.MessageItem
	members   map[string][]models.ChatMemberItem
	users     map[string]models.BasicUserItem
	media     map[string]wasmMediaEntry
}

func (a *AccountCache) Dir() string  { return "" }
func (a *AccountCache) Close() error { return nil }

func (a *AccountCache) SetSyncMeta(key, value string) error {
	a.mu.Lock()
	a.meta[key] = value
	a.mu.Unlock()
	return nil
}

func (a *AccountCache) GetSyncMeta(key string) (string, time.Time, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.meta[key]
	return v, time.Now(), ok
}

func (a *AccountCache) SaveAccountProfile(_ models.AccountSession) error { return nil }

func (a *AccountCache) UpsertChats(chats []models.ChatItem, _ map[string]bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, c := range chats {
		if c.ChatID != "" {
			a.chats[c.ChatID] = c
		}
	}
	return nil
}

func (a *AccountCache) UpdateChatLastMessage(_ string, _ models.MessageItem) error { return nil }

func (a *AccountCache) LoadChats() (CachedChatSnapshot, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	snap := CachedChatSnapshot{
		HydratedAt:   make(map[string]time.Time),
		LastMessages: make(map[string]models.MessageItem),
		ByID:         make(map[string]models.ChatItem),
	}
	for id, c := range a.chats {
		snap.Chats = append(snap.Chats, c)
		snap.ByID[id] = c
	}
	return snap, nil
}

func (a *AccountCache) UpsertMessages(chatID string, msgs []models.MessageItem) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.messages[chatID] == nil {
		a.messages[chatID] = make(map[string]models.MessageItem)
	}
	for _, m := range msgs {
		if m.MessageID != "" {
			a.messages[chatID][m.MessageID] = m
		}
	}
	return nil
}

func (a *AccountCache) LoadMessages(chatID string, limit int) ([]models.MessageItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []models.MessageItem
	for _, m := range a.messages[chatID] {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt().Before(out[j].CreatedAt()) })
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (a *AccountCache) LoadMessagesBefore(chatID string, beforeTimeMs int64, limit int) ([]models.MessageItem, error) {
	all, _ := a.LoadMessages(chatID, 0)
	var out []models.MessageItem
	for _, m := range all {
		if ms, err := strconv.ParseInt(m.CreateTime, 10, 64); err == nil && ms < beforeTimeMs {
			out = append(out, m)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

func (a *AccountCache) LatestMessageTimeMs(chatID string) (int64, string, bool) {
	msgs, _ := a.LoadMessages(chatID, 1)
	if len(msgs) == 0 {
		return 0, "", false
	}
	ms, _ := strconv.ParseInt(msgs[0].CreateTime, 10, 64)
	return ms, msgs[0].MessageID, true
}

func (a *AccountCache) MarkMessageDeleted(messageID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for cid, mm := range a.messages {
		if m, ok := mm[messageID]; ok {
			m.Deleted = true
			a.messages[cid][messageID] = m
		}
	}
	return nil
}

func (a *AccountCache) DeleteMessage(messageID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for cid := range a.messages {
		delete(a.messages[cid], messageID)
	}
	return nil
}

func (a *AccountCache) SaveChatMembers(chatID string, _ int, members []models.ChatMemberItem) error {
	a.mu.Lock()
	a.members[chatID] = append([]models.ChatMemberItem(nil), members...)
	a.mu.Unlock()
	return nil
}

func (a *AccountCache) LoadChatMembers(chatID string) ([]models.ChatMemberItem, int, time.Time, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	m := a.members[chatID]
	if len(m) == 0 {
		return nil, 0, time.Time{}, false
	}
	return append([]models.ChatMemberItem(nil), m...), len(m), time.Now(), true
}

func (a *AccountCache) UpsertUsers(users map[string]models.BasicUserItem) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, v := range users {
		a.users[k] = v
	}
	return nil
}

func (a *AccountCache) LoadUsers(openIDs []string) (map[string]models.BasicUserItem, map[string]time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	u := make(map[string]models.BasicUserItem)
	t := make(map[string]time.Time)
	for _, id := range openIDs {
		if v, ok := a.users[id]; ok {
			u[id] = v
			t[id] = time.Now()
		}
	}
	return u, t
}

func (a *AccountCache) LoadAllUserNames() map[string]string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make(map[string]string, len(a.users))
	for k, u := range a.users {
		if dn := u.DisplayName(); dn != "" {
			out[k] = dn
		}
	}
	return out
}

func (a *AccountCache) PutMedia(cacheKey string, cat models.MediaCategory, _, _ string, data []byte, _ models.CacheConfig) (string, error) {
	a.mu.Lock()
	a.media[cacheKey] = wasmMediaEntry{cat: cat, data: append([]byte(nil), data...)}
	a.mu.Unlock()
	return "", nil
}

func (a *AccountCache) GetMediaPath(_ string, _ models.MediaCategory) (string, bool) {
	return "", false
}

func (a *AccountCache) GetMedia(cacheKey string, cat models.MediaCategory) ([]byte, string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	e, ok := a.media[cacheKey]
	if !ok || (cat != "" && e.cat != cat) {
		return nil, "", false
	}
	return append([]byte(nil), e.data...), "", true
}

func (a *AccountCache) EnforceLimits(_ models.CacheConfig) error { return nil }

func (a *AccountCache) ClearMedia(cats []models.MediaCategory) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	set := make(map[models.MediaCategory]bool)
	for _, c := range cats {
		set[c] = true
	}
	for k, v := range a.media {
		if set[v.cat] {
			delete(a.media, k)
		}
	}
	return nil
}

func (a *AccountCache) ClearStructuredCache() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.chats = make(map[string]models.ChatItem)
	a.messages = make(map[string]map[string]models.MessageItem)
	a.members = make(map[string][]models.ChatMemberItem)
	a.users = make(map[string]models.BasicUserItem)
	return nil
}

func (a *AccountCache) Stats() models.AccountCacheStats {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := models.AccountCacheStats{AccountID: a.accountID, ChatCount: len(a.chats), UserCount: len(a.users)}
	for _, mm := range a.messages {
		st.MessageCount += len(mm)
	}
	for _, e := range a.media {
		sz := int64(len(e.data))
		switch e.cat {
		case models.MediaCategoryImage:
			st.ImageCount++
			st.ImageBytes += sz
		case models.MediaCategoryVideo:
			st.VideoCount++
			st.VideoBytes += sz
		case models.MediaCategorySticker:
			st.StickerCount++
			st.StickerBytes += sz
		case models.MediaCategoryFile:
			st.FileCount++
			st.FileBytes += sz
		}
	}
	return st
}
