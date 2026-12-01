//go:build !js && !wasm

package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/larkite/larkite/internal/models"
	_ "modernc.org/sqlite"
)

// ResolveCacheRootDir returns the dedicated Larkite cache root directory.
// Placing everything under a "cache" subfolder ensures platform-managed dirs
// like Windows' Logs folder inside CacheDir are never touched when clearing cache.
func ResolveCacheRootDir(appCacheDir string) string {
	base := strings.TrimSpace(appCacheDir)
	if base == "" {
		if d, err := os.UserCacheDir(); err == nil && d != "" {
			base = filepath.Join(d, "Larkite")
		} else {
			base = filepath.Join(os.TempDir(), "Larkite")
		}
	}
	return filepath.Join(base, "cache")
}

// SanitizeAccountDirName converts an account ID into a safe, collision-resistant directory name.
func SanitizeAccountDirName(accountID string) string {
	trimmed := strings.TrimSpace(accountID)
	if trimmed == "" {
		return "default"
	}
	var b strings.Builder
	needsHash := false
	for _, r := range trimmed {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
			needsHash = true
		}
	}
	safe := b.String()
	if len(safe) > 48 {
		safe = safe[:48]
		needsHash = true
	}
	if safe == "" || safe == "." || safe == ".." {
		safe = "acc"
		needsHash = true
	}
	if needsHash {
		sum := sha256.Sum256([]byte(trimmed))
		safe += "_" + hex.EncodeToString(sum[:4])
	}
	return safe
}

// CacheManager manages per-account SQLite structured caches and media disk caches.
type CacheManager struct {
	rootDir  string
	mu       sync.Mutex
	closed   bool
	cfg      models.CacheConfig
	accounts map[string]*AccountCache
	linkDB   string
}

// NewCacheManager initializes a CacheManager rooted at rootDir.
func NewCacheManager(rootDir string, cfg models.CacheConfig) (*CacheManager, error) {
	if rootDir == "" {
		rootDir = ResolveCacheRootDir("")
	}
	if err := os.MkdirAll(filepath.Join(rootDir, "accounts"), 0o755); err != nil {
		return nil, err
	}
	return &CacheManager{
		rootDir:  rootDir,
		cfg:      cfg.Normalize(),
		accounts: make(map[string]*AccountCache),
	}, nil
}

// SetLinkPreviewDBPath registers the link preview SQLite file path so Stats() can report its size.
func (m *CacheManager) SetLinkPreviewDBPath(p string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.linkDB = p
	m.mu.Unlock()
}

// RootDir returns the root cache directory on disk.
func (m *CacheManager) RootDir() string {
	if m == nil {
		return ""
	}
	return m.rootDir
}

// AccountDir returns the cache directory path for a specific account.
func (m *CacheManager) AccountDir(accountID string) string {
	if m == nil {
		return ""
	}
	return filepath.Join(m.rootDir, "accounts", SanitizeAccountDirName(accountID))
}

// Config returns the active cache configuration.
func (m *CacheManager) Config() models.CacheConfig {
	if m == nil {
		return models.DefaultCacheConfig()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

// UpdateConfig updates the cache configuration and immediately enforces retention & capacity limits.
func (m *CacheManager) UpdateConfig(cfg models.CacheConfig) {
	if m == nil {
		return
	}
	cfg = cfg.Normalize()
	m.mu.Lock()
	m.cfg = cfg
	open := make([]*AccountCache, 0, len(m.accounts))
	for _, ac := range m.accounts {
		open = append(open, ac)
	}
	m.mu.Unlock()

	for _, ac := range open {
		_ = ac.EnforceLimits(cfg)
	}
}

// Account returns (lazily opening) the per-account SQLite & media cache.
func (m *CacheManager) Account(accountID string) (*AccountCache, error) {
	if m == nil {
		return nil, fmt.Errorf("cache manager is nil")
	}
	if strings.TrimSpace(accountID) == "" {
		accountID = "default"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, fmt.Errorf("cache manager is closed")
	}
	if ac, ok := m.accounts[accountID]; ok && ac != nil {
		return ac, nil
	}
	dir := filepath.Join(m.rootDir, "accounts", SanitizeAccountDirName(accountID))
	ac, err := OpenAccountCache(accountID, dir)
	if err != nil {
		return nil, err
	}
	m.accounts[accountID] = ac
	return ac, nil
}

// Close closes all open account SQLite databases and prevents further lazy re-opens.
func (m *CacheManager) Close() error {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	var firstErr error
	for id, ac := range m.accounts {
		if err := ac.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(m.accounts, id)
	}
	return firstErr
}

// RemoveAccount closes and deletes all cached files and SQLite data for accountID.
func (m *CacheManager) RemoveAccount(accountID string) error {
	if m == nil || strings.TrimSpace(accountID) == "" {
		return nil
	}
	m.mu.Lock()
	if ac, ok := m.accounts[accountID]; ok {
		_ = ac.Close()
		delete(m.accounts, accountID)
	}
	dir := filepath.Join(m.rootDir, "accounts", SanitizeAccountDirName(accountID))
	m.mu.Unlock()
	return os.RemoveAll(dir)
}

// ClearCategories removes selected media categories and/or structured SQLite data.
// When accountID is empty, it clears across all discovered cached accounts.
func (m *CacheManager) ClearCategories(accountID string, cats []models.MediaCategory, clearStructuredDB bool) error {
	if m == nil {
		return nil
	}
	targets := m.resolveTargetAccountIDs(accountID)
	var firstErr error
	for _, id := range targets {
		ac, err := m.Account(id)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if len(cats) > 0 {
			if err := ac.ClearMedia(cats); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		if clearStructuredDB {
			if err := ac.ClearStructuredCache(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// EnforceAll enforces TTL and capacity limits across all cached accounts.
func (m *CacheManager) EnforceAll() error {
	if m == nil {
		return nil
	}
	cfg := m.Config()
	targets := m.resolveTargetAccountIDs("")
	var firstErr error
	for _, id := range targets {
		ac, err := m.Account(id)
		if err != nil {
			continue
		}
		if err := ac.EnforceLimits(cfg); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Stats returns aggregated and per-account cache usage statistics.
func (m *CacheManager) Stats(knownAccountIDs ...string) models.TotalCacheStats {
	out := models.TotalCacheStats{}
	if m == nil {
		return out
	}
	out.RootDir = m.rootDir

	m.mu.Lock()
	linkDB := m.linkDB
	m.mu.Unlock()
	if linkDB != "" {
		out.LinkPreviewBytes = sqliteFilesSize(linkDB)
	}

	ids := m.resolveTargetAccountIDs("")
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	for _, id := range knownAccountIDs {
		if id != "" && !seen[id] {
			dir := m.AccountDir(id)
			if _, err := os.Stat(dir); err == nil {
				ids = append(ids, id)
				seen[id] = true
			}
		}
	}
	sort.Strings(ids)

	for _, id := range ids {
		ac, err := m.Account(id)
		if err != nil {
			continue
		}
		st := ac.Stats()
		out.Accounts = append(out.Accounts, st)
		out.TotalImageBytes += st.ImageBytes
		out.TotalVideoBytes += st.VideoBytes
		out.TotalStickerBytes += st.StickerBytes
		out.TotalFileBytes += st.FileBytes
		out.TotalDBBytes += st.DBBytes
		out.TotalChatCount += st.ChatCount
		out.TotalMessageCount += st.MessageCount
	}
	return out
}

func (m *CacheManager) resolveTargetAccountIDs(accountID string) []string {
	if strings.TrimSpace(accountID) != "" {
		return []string{accountID}
	}
	seen := make(map[string]bool)
	var ids []string

	m.mu.Lock()
	for id := range m.accounts {
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	m.mu.Unlock()

	entries, err := os.ReadDir(filepath.Join(m.rootDir, "accounts"))
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dirName := e.Name()
			// Check if an open account already maps to this dirName.
			matched := false
			for _, id := range ids {
				if SanitizeAccountDirName(id) == dirName {
					matched = true
					break
				}
			}
			if !matched {
				// Try reading account_id from sync_meta if DB exists; fallback to dirName.
				accID := peekAccountID(filepath.Join(m.rootDir, "accounts", dirName, "account.db"), dirName)
				if !seen[accID] {
					seen[accID] = true
					ids = append(ids, accID)
				}
			}
		}
	}
	return ids
}

func peekAccountID(dbPath, fallback string) string {
	if _, err := os.Stat(dbPath); err != nil {
		return fallback
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fallback
	}
	defer db.Close()
	var val string
	if err := db.QueryRow(`SELECT value FROM sync_meta WHERE key = 'account_id'`).Scan(&val); err == nil && val != "" {
		return val
	}
	return fallback
}

func sqliteFilesSize(dbPath string) int64 {
	var total int64
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if info, err := os.Stat(dbPath + suffix); err == nil && !info.IsDir() {
			total += info.Size()
		}
	}
	return total
}

// AccountCache holds one account's SQLite structured database and categorized disk media cache.
type AccountCache struct {
	accountID string
	dir       string
	dbPath    string
	mediaDir  string
	mu        sync.Mutex
	db        *sql.DB
}

// OpenAccountCache opens (or initializes) an AccountCache at dir.
func OpenAccountCache(accountID, dir string) (*AccountCache, error) {
	mediaDir := filepath.Join(dir, "media")
	for _, sub := range []string{"images", "videos", "stickers", "files"} {
		if err := os.MkdirAll(filepath.Join(mediaDir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	dbPath := filepath.Join(dir, "account.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	schema := `
		PRAGMA journal_mode=WAL;
		PRAGMA synchronous=NORMAL;

		CREATE TABLE IF NOT EXISTS sync_meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		);

		CREATE TABLE IF NOT EXISTS chats (
			chat_id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			avatar TEXT NOT NULL DEFAULT '',
			owner_id TEXT NOT NULL DEFAULT '',
			p2p_target_id TEXT NOT NULL DEFAULT '',
			chat_mode TEXT NOT NULL DEFAULT '',
			chat_type TEXT NOT NULL DEFAULT '',
			external INTEGER NOT NULL DEFAULT 0,
			sort_order INTEGER NOT NULL DEFAULT 0,
			member_total INTEGER NOT NULL DEFAULT 0,
			last_message_id TEXT NOT NULL DEFAULT '',
			last_message_time INTEGER NOT NULL DEFAULT 0,
			last_message_json TEXT NOT NULL DEFAULT '',
			hydrated_at INTEGER NOT NULL DEFAULT 0,
			members_synced_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0,
			raw_json TEXT NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_chats_order ON chats(last_message_time DESC, sort_order ASC);
		CREATE INDEX IF NOT EXISTS idx_chats_p2p ON chats(p2p_target_id);

		CREATE TABLE IF NOT EXISTS messages (
			message_id TEXT PRIMARY KEY,
			chat_id TEXT NOT NULL,
			root_id TEXT NOT NULL DEFAULT '',
			parent_id TEXT NOT NULL DEFAULT '',
			thread_id TEXT NOT NULL DEFAULT '',
			msg_type TEXT NOT NULL DEFAULT '',
			create_time_ms INTEGER NOT NULL DEFAULT 0,
			update_time_ms INTEGER NOT NULL DEFAULT 0,
			deleted INTEGER NOT NULL DEFAULT 0,
			updated INTEGER NOT NULL DEFAULT 0,
			sender_id TEXT NOT NULL DEFAULT '',
			sender_type TEXT NOT NULL DEFAULT '',
			sender_name TEXT NOT NULL DEFAULT '',
			body_content TEXT NOT NULL DEFAULT '',
			mentions_json TEXT NOT NULL DEFAULT '',
			raw_json TEXT NOT NULL DEFAULT ''
		);
		CREATE INDEX IF NOT EXISTS idx_messages_chat_time ON messages(chat_id, create_time_ms DESC);
		CREATE INDEX IF NOT EXISTS idx_messages_sender_time ON messages(sender_id, create_time_ms DESC);
		CREATE INDEX IF NOT EXISTS idx_messages_root ON messages(root_id);

		CREATE TABLE IF NOT EXISTS chat_members (
			chat_id TEXT NOT NULL,
			member_id TEXT NOT NULL,
			name TEXT NOT NULL DEFAULT '',
			member_id_type TEXT NOT NULL DEFAULT '',
			tenant_key TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (chat_id, member_id)
		);
		CREATE INDEX IF NOT EXISTS idx_chat_members_member ON chat_members(member_id);

		CREATE TABLE IF NOT EXISTS users (
			open_id TEXT PRIMARY KEY,
			name TEXT NOT NULL DEFAULT '',
			en_name TEXT NOT NULL DEFAULT '',
			avatar_url TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT 0
		);

		CREATE TABLE IF NOT EXISTS media_entries (
			cache_key TEXT PRIMARY KEY,
			category TEXT NOT NULL,
			rel_path TEXT NOT NULL,
			file_name TEXT NOT NULL DEFAULT '',
			mime_type TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL DEFAULT 0,
			last_accessed_at INTEGER NOT NULL DEFAULT 0,
			expires_at INTEGER NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_media_cat_lru ON media_entries(category, last_accessed_at ASC);
		CREATE INDEX IF NOT EXISTS idx_media_expires ON media_entries(expires_at);
	`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	ac := &AccountCache{
		accountID: accountID,
		dir:       dir,
		dbPath:    dbPath,
		mediaDir:  mediaDir,
		db:        db,
	}
	_ = ac.SetSyncMeta("account_id", accountID)
	return ac, nil
}

// Dir returns this account's cache directory path.
func (a *AccountCache) Dir() string { return a.dir }

// Close closes the underlying SQLite connection.
func (a *AccountCache) Close() error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	err := a.db.Close()
	a.db = nil
	return err
}

// SetSyncMeta writes a key-value entry into sync_meta.
func (a *AccountCache) SetSyncMeta(key, value string) error {
	if a == nil || key == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	_, err := a.db.Exec(
		`INSERT OR REPLACE INTO sync_meta(key, value, updated_at) VALUES(?, ?, ?)`,
		key, value, time.Now().Unix(),
	)
	return err
}

// GetSyncMeta reads a key-value entry from sync_meta.
func (a *AccountCache) GetSyncMeta(key string) (string, time.Time, bool) {
	if a == nil || key == "" {
		return "", time.Time{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return "", time.Time{}, false
	}
	var val string
	var ts int64
	if err := a.db.QueryRow(`SELECT value, updated_at FROM sync_meta WHERE key = ?`, key).Scan(&val, &ts); err != nil {
		return "", time.Time{}, false
	}
	return val, time.Unix(ts, 0), true
}

// SaveAccountProfile persists a structured snapshot of the account's profile into SQLite.
func (a *AccountCache) SaveAccountProfile(acc models.AccountSession) error {
	if a == nil {
		return nil
	}
	profile := map[string]any{
		"id":         acc.ID,
		"name":       acc.Name,
		"en_name":    acc.EnName,
		"avatar_url": acc.AvatarURL,
		"email":      acc.Email,
		"mobile":     acc.Mobile,
		"tenant_key": acc.TenantKey,
		"brand":      acc.EffectiveBrand(),
		"token_type": acc.TokenType,
	}
	b, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	return a.SetSyncMeta("account_profile", string(b))
}

// UpsertChats inserts or updates chats while preserving existing last_message and hydration timestamps.
func (a *AccountCache) UpsertChats(chats []models.ChatItem, hydratedIDs map[string]bool) error {
	if a == nil || len(chats) == 0 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	stmt, err := tx.Prepare(`
		INSERT INTO chats (
			chat_id, name, description, avatar, owner_id, p2p_target_id,
			chat_mode, chat_type, external, sort_order, hydrated_at, updated_at, raw_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(chat_id) DO UPDATE SET
			name = CASE WHEN excluded.name != '' THEN excluded.name ELSE chats.name END,
			description = CASE WHEN excluded.description != '' THEN excluded.description ELSE chats.description END,
			avatar = CASE WHEN excluded.avatar != '' THEN excluded.avatar ELSE chats.avatar END,
			owner_id = CASE WHEN excluded.owner_id != '' THEN excluded.owner_id ELSE chats.owner_id END,
			p2p_target_id = CASE WHEN excluded.p2p_target_id != '' THEN excluded.p2p_target_id ELSE chats.p2p_target_id END,
			chat_mode = CASE WHEN excluded.chat_mode != '' THEN excluded.chat_mode ELSE chats.chat_mode END,
			chat_type = CASE WHEN excluded.chat_type != '' THEN excluded.chat_type ELSE chats.chat_type END,
			external = excluded.external,
			sort_order = excluded.sort_order,
			hydrated_at = CASE WHEN excluded.hydrated_at > 0 THEN excluded.hydrated_at ELSE chats.hydrated_at END,
			updated_at = excluded.updated_at,
			raw_json = excluded.raw_json
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, c := range chats {
		if c.ChatID == "" {
			continue
		}
		raw, _ := json.Marshal(c)
		ext := 0
		if c.External {
			ext = 1
		}
		var hydratedAt int64
		if hydratedIDs != nil && hydratedIDs[c.ChatID] {
			hydratedAt = now
		}
		if _, err := stmt.Exec(
			c.ChatID, c.Name, c.Description, c.Avatar, c.OwnerID, c.P2PTargetID,
			c.ChatMode, c.ChatType, ext, i, hydratedAt, now, string(raw),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UpdateChatLastMessage updates a chat's cached last-message preview and activity timestamp.
func (a *AccountCache) UpdateChatLastMessage(chatID string, msg models.MessageItem) error {
	if a == nil || chatID == "" || msg.MessageID == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	raw, _ := json.Marshal(msg)
	tsMs := messageTimeMs(msg.CreateTime)
	_, err := a.db.Exec(
		`UPDATE chats
		 SET last_message_id = ?, last_message_time = ?, last_message_json = ?, updated_at = ?
		 WHERE chat_id = ? AND last_message_time <= ?`,
		msg.MessageID, tsMs, string(raw), time.Now().Unix(), chatID, tsMs,
	)
	return err
}

// CachedChatSnapshot bundles cached chats, hydration timestamps, and last message previews.
type CachedChatSnapshot struct {
	Chats        []models.ChatItem
	HydratedAt   map[string]time.Time
	LastMessages map[string]models.MessageItem
	ByID         map[string]models.ChatItem
}

// LoadChats loads all cached chats from SQLite ordered by recent activity.
func (a *AccountCache) LoadChats() (CachedChatSnapshot, error) {
	snap := CachedChatSnapshot{
		HydratedAt:   make(map[string]time.Time),
		LastMessages: make(map[string]models.MessageItem),
		ByID:         make(map[string]models.ChatItem),
	}
	if a == nil {
		return snap, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return snap, nil
	}

	rows, err := a.db.Query(`
		SELECT chat_id, name, description, avatar, owner_id, p2p_target_id,
		       chat_mode, chat_type, external, last_message_json, hydrated_at, raw_json
		FROM chats
		ORDER BY sort_order ASC, last_message_time DESC, updated_at DESC
	`)
	if err != nil {
		return snap, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			c          models.ChatItem
			ext        int
			lastMsgStr string
			hydratedAt int64
			rawStr     string
		)
		if err := rows.Scan(
			&c.ChatID, &c.Name, &c.Description, &c.Avatar, &c.OwnerID, &c.P2PTargetID,
			&c.ChatMode, &c.ChatType, &ext, &lastMsgStr, &hydratedAt, &rawStr,
		); err != nil {
			continue
		}
		if rawStr != "" {
			var parsed models.ChatItem
			if json.Unmarshal([]byte(rawStr), &parsed) == nil && parsed.ChatID != "" {
				// Overlay canonical columns so updates to Name/P2PTargetID/Avatar are kept.
				if c.Name != "" {
					parsed.Name = c.Name
				}
				if c.Avatar != "" {
					parsed.Avatar = c.Avatar
				}
				if c.P2PTargetID != "" {
					parsed.P2PTargetID = c.P2PTargetID
				}
				if c.ChatMode != "" {
					parsed.ChatMode = c.ChatMode
				}
				if c.ChatType != "" {
					parsed.ChatType = c.ChatType
				}
				c = parsed
			}
		}
		c.External = ext != 0
		if c.ChatID == "" {
			continue
		}
		snap.Chats = append(snap.Chats, c)
		snap.ByID[c.ChatID] = c
		if hydratedAt > 0 {
			snap.HydratedAt[c.ChatID] = time.Unix(hydratedAt, 0)
		}
		if lastMsgStr != "" {
			var lm models.MessageItem
			if json.Unmarshal([]byte(lastMsgStr), &lm) == nil && lm.MessageID != "" {
				snap.LastMessages[c.ChatID] = lm
			}
		}
	}
	return snap, nil
}

// UpsertMessages stores or updates messages for chatID in SQLite and updates the chat's last message.
func (a *AccountCache) UpsertMessages(chatID string, msgs []models.MessageItem) error {
	if a == nil || chatID == "" || len(msgs) == 0 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO messages (
			message_id, chat_id, root_id, parent_id, thread_id, msg_type,
			create_time_ms, update_time_ms, deleted, updated,
			sender_id, sender_type, sender_name, body_content, mentions_json, raw_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	var latest models.MessageItem
	var latestMs int64
	for _, m := range msgs {
		if m.MessageID == "" {
			continue
		}
		cid := m.ChatID
		if cid == "" {
			cid = chatID
		}
		createMs := messageTimeMs(m.CreateTime)
		updateMs := messageTimeMs(m.UpdateTime)
		delInt := 0
		if m.Deleted {
			delInt = 1
		}
		updInt := 0
		if m.Updated {
			updInt = 1
		}
		var senderID, senderType, senderName string
		if m.Sender != nil {
			senderID = m.Sender.ID
			senderType = m.Sender.SenderType
			senderName = m.Sender.SenderName
		}
		var bodyContent string
		if m.Body != nil {
			bodyContent = m.Body.Content
		}
		mentionsRaw, _ := json.Marshal(m.Mentions)
		rawJSON, _ := json.Marshal(m)

		if _, err := stmt.Exec(
			m.MessageID, cid, m.RootID, m.ParentID, m.ThreadID, m.MsgType,
			createMs, updateMs, delInt, updInt,
			senderID, senderType, senderName, bodyContent, string(mentionsRaw), string(rawJSON),
		); err != nil {
			return err
		}
		if createMs >= latestMs {
			latestMs = createMs
			latest = m
		}
	}

	if latest.MessageID != "" {
		raw, _ := json.Marshal(latest)
		_, _ = tx.Exec(
			`UPDATE chats
			 SET last_message_id = ?, last_message_time = ?, last_message_json = ?, updated_at = ?
			 WHERE chat_id = ? AND last_message_time <= ?`,
			latest.MessageID, latestMs, string(raw), time.Now().Unix(), chatID, latestMs,
		)
	}

	return tx.Commit()
}

// LoadMessages returns the latest limit messages for chatID in chronological (ascending) order.
func (a *AccountCache) LoadMessages(chatID string, limit int) ([]models.MessageItem, error) {
	if a == nil || chatID == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 40
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil, nil
	}

	rows, err := a.db.Query(`
		SELECT raw_json, deleted, updated
		FROM messages
		WHERE chat_id = ?
		ORDER BY create_time_ms DESC
		LIMIT ?
	`, chatID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanChronologicalMessages(rows), nil
}

// LoadMessagesBefore returns up to limit cached messages strictly older than beforeTimeMs
// in chronological (ascending) order.
func (a *AccountCache) LoadMessagesBefore(chatID string, beforeTimeMs int64, limit int) ([]models.MessageItem, error) {
	if a == nil || chatID == "" || beforeTimeMs <= 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = 40
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil, nil
	}

	rows, err := a.db.Query(`
		SELECT raw_json, deleted, updated
		FROM messages
		WHERE chat_id = ? AND create_time_ms < ?
		ORDER BY create_time_ms DESC
		LIMIT ?
	`, chatID, beforeTimeMs, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanChronologicalMessages(rows), nil
}

func scanChronologicalMessages(rows *sql.Rows) []models.MessageItem {
	var desc []models.MessageItem
	for rows.Next() {
		var (
			rawStr  string
			deleted int
			updated int
		)
		if err := rows.Scan(&rawStr, &deleted, &updated); err != nil {
			continue
		}
		var m models.MessageItem
		if json.Unmarshal([]byte(rawStr), &m) == nil && m.MessageID != "" {
			if deleted != 0 {
				m.Deleted = true
			}
			if updated != 0 {
				m.Updated = true
			}
			desc = append(desc, m)
		}
	}
	// Reverse to chronological ascending order.
	for i, j := 0, len(desc)-1; i < j; i, j = i+1, j-1 {
		desc[i], desc[j] = desc[j], desc[i]
	}
	return desc
}

// LatestMessageTimeMs returns the create_time_ms and message_id of the newest cached message in chatID.
func (a *AccountCache) LatestMessageTimeMs(chatID string) (int64, string, bool) {
	if a == nil || chatID == "" {
		return 0, "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, "", false
	}
	var ms int64
	var msgID string
	err := a.db.QueryRow(
		`SELECT create_time_ms, message_id FROM messages WHERE chat_id = ? ORDER BY create_time_ms DESC LIMIT 1`,
		chatID,
	).Scan(&ms, &msgID)
	if err != nil || msgID == "" {
		return 0, "", false
	}
	return ms, msgID, true
}

// MarkMessageDeleted marks a cached message as recalled/deleted.
func (a *AccountCache) MarkMessageDeleted(messageID string) error {
	if a == nil || messageID == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	_, err := a.db.Exec(`UPDATE messages SET deleted = 1 WHERE message_id = ?`, messageID)
	return err
}

// DeleteMessage removes a single message from the SQLite cache.
func (a *AccountCache) DeleteMessage(messageID string) error {
	if a == nil || messageID == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	_, err := a.db.Exec(`DELETE FROM messages WHERE message_id = ?`, messageID)
	return err
}

// SaveChatMembers persists members for chatID and records the sync timestamp.
func (a *AccountCache) SaveChatMembers(chatID string, total int, members []models.ChatMemberItem) error {
	if a == nil || chatID == "" {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Unix()
	if _, err := tx.Exec(`DELETE FROM chat_members WHERE chat_id = ?`, chatID); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO chat_members(chat_id, member_id, name, member_id_type, tenant_key, updated_at)
		VALUES(?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, m := range members {
		if m.MemberID == "" {
			continue
		}
		if _, err := stmt.Exec(chatID, m.MemberID, m.Name, m.MemberIDType, m.TenantKey, now); err != nil {
			return err
		}
	}
	_, _ = tx.Exec(`UPDATE chats SET member_total = ?, members_synced_at = ? WHERE chat_id = ?`, total, now, chatID)
	return tx.Commit()
}

// LoadChatMembers retrieves cached chat members and the last sync timestamp.
func (a *AccountCache) LoadChatMembers(chatID string) ([]models.ChatMemberItem, int, time.Time, bool) {
	if a == nil || chatID == "" {
		return nil, 0, time.Time{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil, 0, time.Time{}, false
	}
	var total int
	var syncedUnix int64
	_ = a.db.QueryRow(`SELECT member_total, members_synced_at FROM chats WHERE chat_id = ?`, chatID).Scan(&total, &syncedUnix)

	rows, err := a.db.Query(
		`SELECT member_id, name, member_id_type, tenant_key FROM chat_members WHERE chat_id = ? ORDER BY name ASC`,
		chatID,
	)
	if err != nil {
		return nil, 0, time.Time{}, false
	}
	defer rows.Close()

	var out []models.ChatMemberItem
	for rows.Next() {
		var m models.ChatMemberItem
		if rows.Scan(&m.MemberID, &m.Name, &m.MemberIDType, &m.TenantKey) == nil && m.MemberID != "" {
			out = append(out, m)
		}
	}
	if len(out) == 0 && syncedUnix == 0 {
		return nil, 0, time.Time{}, false
	}
	if total == 0 {
		total = len(out)
	}
	var syncedAt time.Time
	if syncedUnix > 0 {
		syncedAt = time.Unix(syncedUnix, 0)
	}
	return out, total, syncedAt, true
}

// UpsertUsers caches resolved user names and avatars in SQLite.
func (a *AccountCache) UpsertUsers(users map[string]models.BasicUserItem) error {
	if a == nil || len(users) == 0 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO users(open_id, name, en_name, avatar_url, updated_at)
		VALUES(?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now().Unix()
	for id, u := range users {
		if id == "" {
			id = u.EffectiveID()
		}
		if id == "" {
			continue
		}
		if _, err := stmt.Exec(id, u.Name, u.EnName, u.BestAvatarURL(), now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LoadUsers retrieves cached BasicUserItems and their updated timestamps for openIDs.
func (a *AccountCache) LoadUsers(openIDs []string) (map[string]models.BasicUserItem, map[string]time.Time) {
	users := make(map[string]models.BasicUserItem)
	updated := make(map[string]time.Time)
	if a == nil || len(openIDs) == 0 {
		return users, updated
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return users, updated
	}

	for _, id := range openIDs {
		if id == "" {
			continue
		}
		var name, enName, avatarURL string
		var ts int64
		err := a.db.QueryRow(
			`SELECT name, en_name, avatar_url, updated_at FROM users WHERE open_id = ?`, id,
		).Scan(&name, &enName, &avatarURL, &ts)
		if err != nil {
			continue
		}
		u := models.BasicUserItem{
			UserID: id,
			OpenID: id,
			Name:   name,
			EnName: enName,
		}
		if avatarURL != "" {
			u.Avatar = &models.ContactAvatar{Avatar240: avatarURL, AvatarOrigin: avatarURL}
		}
		users[id] = u
		if ts > 0 {
			updated[id] = time.Unix(ts, 0)
		}
	}
	return users, updated
}

// LoadAllUserNames returns all cached user/member display names for fast sender resolution.
func (a *AccountCache) LoadAllUserNames() map[string]string {
	out := make(map[string]string)
	if a == nil {
		return out
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return out
	}
	if rows, err := a.db.Query(`SELECT open_id, name, en_name FROM users`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name, enName string
			if rows.Scan(&id, &name, &enName) == nil && id != "" {
				if name != "" {
					out[id] = name
				} else if enName != "" {
					out[id] = enName
				}
			}
		}
	}
	if rows, err := a.db.Query(`SELECT member_id, name FROM chat_members WHERE name != ''`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, name string
			if rows.Scan(&id, &name) == nil && id != "" && out[id] == "" {
				out[id] = name
			}
		}
	}
	return out
}

// PutMedia stores media bytes in the account's categorized disk cache, indexes it in SQLite,
// and enforces TTL and category capacity limits (keeping stickers in an isolated quota pool).
func (a *AccountCache) PutMedia(
	cacheKey string,
	cat models.MediaCategory,
	fileName, mimeType string,
	data []byte,
	cfg models.CacheConfig,
) (string, error) {
	if a == nil || cacheKey == "" || len(data) == 0 {
		return "", fmt.Errorf("invalid media cache write")
	}
	cfg = cfg.Normalize()
	subDir := mediaSubdir(cat)
	ext := inferMediaExtension(cat, fileName, mimeType, data)
	sum := sha256.Sum256([]byte(string(cat) + ":" + cacheKey))
	diskName := hex.EncodeToString(sum[:16]) + ext
	relPath := filepath.Join(subDir, diskName)
	absPath := filepath.Join(a.mediaDir, relPath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return "", err
	}
	tmpPath := absPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, absPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	now := time.Now()
	var expiresAt int64
	if ttl := cfg.TTLForCategory(cat); ttl > 0 {
		expiresAt = now.Add(ttl).Unix()
	}

	a.mu.Lock()
	if a.db != nil {
		_, _ = a.db.Exec(`
			INSERT OR REPLACE INTO media_entries (
				cache_key, category, rel_path, file_name, mime_type,
				size_bytes, created_at, last_accessed_at, expires_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, cacheKey, string(cat), relPath, fileName, mimeType, int64(len(data)), now.Unix(), now.Unix(), expiresAt)
	}
	a.mu.Unlock()

	_ = a.EnforceLimits(cfg)
	return absPath, nil
}

// GetMediaPath returns the on-disk path of a cached media item if present, unexpired, and valid.
func (a *AccountCache) GetMediaPath(cacheKey string, cat models.MediaCategory) (string, bool) {
	if a == nil || cacheKey == "" {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return "", false
	}
	var (
		relPath      string
		lastAccessed int64
		expiresAt    int64
	)
	query := `SELECT rel_path, last_accessed_at, expires_at FROM media_entries WHERE cache_key = ?`
	args := []any{cacheKey}
	if cat != "" {
		query += ` AND category = ?`
		args = append(args, string(cat))
	}
	if err := a.db.QueryRow(query, args...).Scan(&relPath, &lastAccessed, &expiresAt); err != nil {
		return "", false
	}

	now := time.Now().Unix()
	absPath := filepath.Join(a.mediaDir, relPath)
	if expiresAt > 0 && now > expiresAt {
		_ = os.Remove(absPath)
		_, _ = a.db.Exec(`DELETE FROM media_entries WHERE cache_key = ?`, cacheKey)
		return "", false
	}
	info, err := os.Stat(absPath)
	if err != nil || info.IsDir() || info.Size() == 0 {
		_, _ = a.db.Exec(`DELETE FROM media_entries WHERE cache_key = ?`, cacheKey)
		return "", false
	}
	// Touch LRU timestamp (throttled to avoid write amplification on hot reads).
	if now-lastAccessed > 3600 {
		_, _ = a.db.Exec(`UPDATE media_entries SET last_accessed_at = ? WHERE cache_key = ?`, now, cacheKey)
	}
	return absPath, true
}

// GetMedia reads cached media bytes and returns (data, absPath, true) when available.
func (a *AccountCache) GetMedia(cacheKey string, cat models.MediaCategory) ([]byte, string, bool) {
	absPath, ok := a.GetMediaPath(cacheKey, cat)
	if !ok {
		return nil, "", false
	}
	data, err := os.ReadFile(absPath)
	if err != nil || len(data) == 0 {
		return nil, "", false
	}
	return data, absPath, true
}

// EnforceLimits removes expired media files and performs LRU eviction separately for:
//   - Stickers (against cfg.StickerMaxSizeMB)
//   - General media: images, videos, files (against cfg.MaxCacheSizeMB)
func (a *AccountCache) EnforceLimits(cfg models.CacheConfig) error {
	if a == nil {
		return nil
	}
	cfg = cfg.Normalize()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}

	now := time.Now().Unix()

	// 1. Recompute expiration checks using current config TTLs as well as stored expires_at.
	rows, err := a.db.Query(`SELECT cache_key, category, rel_path, created_at, expires_at FROM media_entries`)
	if err == nil {
		type delItem struct {
			key, rel string
		}
		var expired []delItem
		for rows.Next() {
			var key, catStr, rel string
			var createdAt, expiresAt int64
			if rows.Scan(&key, &catStr, &rel, &createdAt, &expiresAt) != nil {
				continue
			}
			isExpired := false
			if ttl := cfg.TTLForCategory(models.MediaCategory(catStr)); ttl > 0 {
				if createdAt+int64(ttl.Seconds()) < now {
					isExpired = true
				}
			} else if expiresAt > 0 && expiresAt < now && cfg.TTLForCategory(models.MediaCategory(catStr)) > 0 {
				isExpired = true
			}
			if isExpired {
				expired = append(expired, delItem{key: key, rel: rel})
			}
		}
		rows.Close()
		for _, item := range expired {
			_ = os.Remove(filepath.Join(a.mediaDir, item.rel))
			_, _ = a.db.Exec(`DELETE FROM media_entries WHERE cache_key = ?`, item.key)
		}
	}

	// 2. Enforce dedicated Sticker quota (isolated from general media).
	if stickerLimit := cfg.StickerLimitBytes(); stickerLimit > 0 {
		a.evictPoolLocked([]string{string(models.MediaCategorySticker)}, stickerLimit)
	}

	// 3. Enforce general media quota (images, videos, files — stickers excluded).
	if generalLimit := cfg.GeneralLimitBytes(); generalLimit > 0 {
		a.evictPoolLocked([]string{
			string(models.MediaCategoryImage),
			string(models.MediaCategoryVideo),
			string(models.MediaCategoryFile),
		}, generalLimit)
	}
	return nil
}

func (a *AccountCache) evictPoolLocked(categories []string, limitBytes int64) {
	if len(categories) == 0 || limitBytes <= 0 {
		return
	}
	placeholders := make([]string, len(categories))
	args := make([]any, len(categories))
	for i, c := range categories {
		placeholders[i] = "?"
		args[i] = c
	}
	inClause := strings.Join(placeholders, ",")

	var total int64
	_ = a.db.QueryRow(
		`SELECT COALESCE(SUM(size_bytes), 0) FROM media_entries WHERE category IN (`+inClause+`)`,
		args...,
	).Scan(&total)
	if total <= limitBytes {
		return
	}

	rows, err := a.db.Query(
		`SELECT cache_key, rel_path, size_bytes FROM media_entries WHERE category IN (`+inClause+`) ORDER BY last_accessed_at ASC, created_at ASC`,
		args...,
	)
	if err != nil {
		return
	}
	type evictItem struct {
		key, rel string
		size     int64
	}
	var victims []evictItem
	for rows.Next() && total > limitBytes {
		var it evictItem
		if rows.Scan(&it.key, &it.rel, &it.size) == nil {
			victims = append(victims, it)
			total -= it.size
		}
	}
	rows.Close()

	for _, v := range victims {
		_ = os.Remove(filepath.Join(a.mediaDir, v.rel))
		_, _ = a.db.Exec(`DELETE FROM media_entries WHERE cache_key = ?`, v.key)
	}
}

// ClearMedia removes cached media files for the requested categories.
func (a *AccountCache) ClearMedia(cats []models.MediaCategory) error {
	if a == nil || len(cats) == 0 {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	for _, cat := range cats {
		rows, err := a.db.Query(`SELECT rel_path FROM media_entries WHERE category = ?`, string(cat))
		if err == nil {
			var rels []string
			for rows.Next() {
				var rel string
				if rows.Scan(&rel) == nil {
					rels = append(rels, rel)
				}
			}
			rows.Close()
			for _, rel := range rels {
				_ = os.Remove(filepath.Join(a.mediaDir, rel))
			}
		}
		_, _ = a.db.Exec(`DELETE FROM media_entries WHERE category = ?`, string(cat))
		// Also clean any orphaned files in the category folder.
		catDir := filepath.Join(a.mediaDir, mediaSubdir(cat))
		if entries, err := os.ReadDir(catDir); err == nil {
			for _, e := range entries {
				_ = os.RemoveAll(filepath.Join(catDir, e.Name()))
			}
		}
	}
	return nil
}

// ClearStructuredCache clears cached chats, messages, members, and users from SQLite and compacts the DB.
func (a *AccountCache) ClearStructuredCache() error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return nil
	}
	_, err := a.db.Exec(`
		DELETE FROM messages;
		DELETE FROM chat_members;
		DELETE FROM users;
		DELETE FROM chats;
		DELETE FROM sync_meta WHERE key != 'account_id';
	`)
	_, _ = a.db.Exec(`VACUUM;`)
	return err
}

// Stats computes media and structured SQLite cache statistics for this account.
func (a *AccountCache) Stats() models.AccountCacheStats {
	st := models.AccountCacheStats{
		AccountID:  a.accountID,
		AccountDir: a.dir,
	}
	if a == nil {
		return st
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st.DBBytes = sqliteFilesSize(a.dbPath)
	if a.db == nil {
		return st
	}

	if rows, err := a.db.Query(`SELECT category, COUNT(*), COALESCE(SUM(size_bytes), 0) FROM media_entries GROUP BY category`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var cat string
			var cnt int
			var sum int64
			if rows.Scan(&cat, &cnt, &sum) != nil {
				continue
			}
			switch models.MediaCategory(cat) {
			case models.MediaCategoryImage:
				st.ImageCount = cnt
				st.ImageBytes = sum
			case models.MediaCategoryVideo:
				st.VideoCount = cnt
				st.VideoBytes = sum
			case models.MediaCategorySticker:
				st.StickerCount = cnt
				st.StickerBytes = sum
			case models.MediaCategoryFile:
				st.FileCount = cnt
				st.FileBytes = sum
			}
		}
	}

	_ = a.db.QueryRow(`SELECT COUNT(*) FROM chats`).Scan(&st.ChatCount)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&st.MessageCount)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM chat_members`).Scan(&st.MemberCount)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&st.UserCount)
	return st
}

func mediaSubdir(cat models.MediaCategory) string {
	switch cat {
	case models.MediaCategoryImage:
		return "images"
	case models.MediaCategoryVideo:
		return "videos"
	case models.MediaCategorySticker:
		return "stickers"
	default:
		return "files"
	}
}

func inferMediaExtension(cat models.MediaCategory, fileName, mimeType string, data []byte) string {
	if ext := strings.ToLower(filepath.Ext(strings.TrimSpace(fileName))); ext != "" && len(ext) <= 8 {
		return ext
	}
	if mimeType != "" {
		if mediaType, _, err := mime.ParseMediaType(mimeType); err == nil {
			switch mediaType {
			case "video/mp4":
				return ".mp4"
			case "video/quicktime":
				return ".mov"
			case "video/webm":
				return ".webm"
			case "image/png":
				return ".png"
			case "image/jpeg":
				return ".jpg"
			case "image/gif":
				return ".gif"
			case "image/webp":
				return ".webp"
			case "audio/ogg", "audio/opus":
				return ".opus"
			}
			if exts, err := mime.ExtensionsByType(mediaType); err == nil && len(exts) > 0 {
				return exts[0]
			}
		}
	}
	// Magic byte sniffing for common media containers.
	if len(data) >= 12 {
		if string(data[:4]) == "\x89PNG" {
			return ".png"
		}
		if data[0] == 0xFF && data[1] == 0xD8 {
			return ".jpg"
		}
		if string(data[:4]) == "GIF8" {
			return ".gif"
		}
		if string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
			return ".webp"
		}
		if string(data[4:8]) == "ftyp" {
			return ".mp4"
		}
	}
	switch cat {
	case models.MediaCategoryVideo:
		return ".mp4"
	case models.MediaCategoryImage, models.MediaCategorySticker:
		return ".png"
	default:
		return ".bin"
	}
}

func messageTimeMs(raw string) int64 {
	ms, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || ms < 0 {
		return 0
	}
	return ms
}
