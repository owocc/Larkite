package state

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"
)

func (s *AppState) activeAccountCache() *services.AccountCache {
	if s == nil || s.Cache == nil {
		return nil
	}
	accountID := s.ActiveAccountID.Get()
	if accountID == "" {
		return nil
	}
	ac, err := s.Cache.Account(accountID)
	if err != nil {
		log.Printf("[Larkite][Cache] open account cache (%s) failed: %v", accountID, err)
		return nil
	}
	return ac
}

func (s *AppState) structuredCacheEnabled() bool {
	return s.Cache != nil && s.CacheConfig.Get().StructuredCacheEnabled
}

// UpdateCacheConfig updates, persists, and enforces cache capacity and retention settings.
func (s *AppState) UpdateCacheConfig(cfg models.CacheConfig) {
	cfg = cfg.Normalize()
	s.CacheConfig.Set(cfg)
	s.Store.SaveCacheConfig(cfg)
	if s.Cache != nil {
		go func() {
			s.Cache.UpdateConfig(cfg)
			if s.RootScope != nil && !s.disposed.Load() {
				s.RootScope.Post(func() {
					s.RefreshCacheStats()
				})
			}
		}()
	}
}

// RefreshCacheStats recalculates disk and SQLite cache usage across accounts.
func (s *AppState) RefreshCacheStats() {
	if s == nil || s.Cache == nil || s.disposed.Load() {
		return
	}
	var knownIDs []string
	for _, acc := range s.Accounts.Get() {
		if acc.ID != "" {
			knownIDs = append(knownIDs, acc.ID)
		}
	}
	if active := s.ActiveAccountID.Get(); active != "" {
		knownIDs = append(knownIDs, active)
	}
	go func() {
		if s.disposed.Load() {
			return
		}
		stats := s.Cache.Stats(knownIDs...)
		if s.disposed.Load() {
			return
		}
		s.RootScope.Post(func() {
			if s.disposed.Load() {
				return
			}
			s.CacheStats.Set(stats)
		})
	}()
}

// ClearCache clears selected media categories, optional structured SQLite data, and optional link previews.
// Passing accountID == "" clears across all accounts.
func (s *AppState) ClearCache(accountID string, cats []models.MediaCategory, clearStructuredDB, clearLinkPreviews bool, onDone func(error)) {
	if s == nil {
		return
	}
	clearAllInMemoryMedia := len(cats) > 0 && (accountID == "" || accountID == s.ActiveAccountID.Get())
	if clearAllInMemoryMedia {
		s.clearInMemoryResources()
	}
	if clearStructuredDB {
		s.clearAccountMessagesCache(accountID)
	}
	if clearLinkPreviews {
		s.linkPreviewMu.Lock()
		s.linkPreviewCache = make(map[string]*services.LinkPreview)
		s.linkPreviewFailed = make(map[string]bool)
		s.linkPreviewMu.Unlock()
	}

	go func() {
		var err error
		if s.Cache != nil {
			err = s.Cache.ClearCategories(accountID, cats, clearStructuredDB)
		}
		if clearLinkPreviews && s.LinkCache != nil {
			if lErr := s.LinkCache.Clear(); lErr != nil && err == nil {
				err = lErr
			}
		}
		s.RootScope.Post(func() {
			if clearAllInMemoryMedia {
				s.ResourceRev.Update(func(n int) int { return n + 1 })
			}
			if clearLinkPreviews {
				s.LinkPreviewRev.Update(func(n int) int { return n + 1 })
			}
			s.RefreshCacheStats()
			if onDone != nil {
				onDone(err)
			}
		})
	}()
}

// CleanExpiredCache removes expired media files and enforces size caps across accounts.
func (s *AppState) CleanExpiredCache(onDone func(error)) {
	if s == nil || s.Cache == nil {
		if onDone != nil {
			onDone(nil)
		}
		return
	}
	go func() {
		err := s.Cache.EnforceAll()
		s.RootScope.Post(func() {
			s.RefreshCacheStats()
			if onDone != nil {
				onDone(err)
			}
		})
	}()
}

// CacheDirectory returns the root cache directory, or a specific account's cache directory when accountID is non-empty.
func (s *AppState) CacheDirectory(accountID string) string {
	if s == nil || s.Cache == nil {
		return ""
	}
	if strings.TrimSpace(accountID) != "" {
		return s.Cache.AccountDir(accountID)
	}
	return s.Cache.RootDir()
}

// OpenCacheDirectory opens the cache directory (root or per-account) in the OS file manager.
func (s *AppState) OpenCacheDirectory(cx *core.Scope, accountID string) {
	dir := s.CacheDirectory(accountID)
	if dir == "" {
		s.Notify("无法打开目录", "当前平台不支持本地缓存目录", ui.ToastWarning)
		return
	}
	// Ensure account cache directory exists before revealing it.
	if accountID != "" && s.Cache != nil {
		_, _ = s.Cache.Account(accountID)
	}
	scope := cx
	if scope == nil {
		scope = s.RootScope
	}
	desktop.RevealFile(scope, dir, func(err error) {
		if err != nil {
			scope.SetClipboard(dir)
			s.Notify("已复制缓存路径", fmt.Sprintf("无法直接打开文件管理器（%v），已复制路径：%s", err, dir), ui.ToastInfo)
		}
	})
}

func (s *AppState) clearInMemoryResources() {
	s.resourceMu.Lock()
	s.resourceCache = make(map[string][]byte)
	s.resourcePaths = make(map[string]string)
	s.resourceLoading = make(map[string]bool)
	s.resourceErr = make(map[string]string)
	s.resourceMu.Unlock()
}

func diskMediaKey(messageID, fileKey string, cat models.MediaCategory) string {
	if cat == models.MediaCategorySticker {
		return "sticker:" + fileKey
	}
	return messageID + ":" + fileKey
}

// LoadStickerResource loads a sticker into the dedicated sticker cache pool (longer TTL & separate quota).
func (s *AppState) LoadStickerResource(messageID, fileKey string) {
	s.LoadMessageResourceCategorized(messageID, fileKey, "file", models.MediaCategorySticker, "")
}

// LoadMessageResourceCategorized loads a message attachment from memory -> account disk cache -> Feishu API.
func (s *AppState) LoadMessageResourceCategorized(messageID, fileKey, resourceType string, cat models.MediaCategory, fileName string) {
	if messageID == "" || fileKey == "" {
		return
	}
	memKey := messageID + ":" + fileKey
	s.resourceMu.Lock()
	if _, ok := s.resourceCache[memKey]; ok || s.resourceLoading[memKey] {
		s.resourceMu.Unlock()
		return
	}
	delete(s.resourceErr, memKey)
	s.resourceLoading[memKey] = true
	s.resourceMu.Unlock()

	sess := s.Session.Get()
	token := ""
	if sess != nil {
		token = sess.AccessToken
	}
	accountID := s.ActiveAccountID.Get()
	cacheCfg := s.CacheConfig.Get()
	diskKey := diskMediaKey(messageID, fileKey, cat)

	go func() {
		// 1. Check per-account disk cache first (works even offline!).
		if s.Cache != nil && accountID != "" {
			if ac, err := s.Cache.Account(accountID); err == nil && ac != nil {
				if cachedData, absPath, ok := ac.GetMedia(diskKey, cat); ok && len(cachedData) > 0 {
					s.resourceMu.Lock()
					delete(s.resourceLoading, memKey)
					s.resourceCache[memKey] = cachedData
					if absPath != "" {
						s.resourcePaths[memKey] = absPath
					}
					s.resourceMu.Unlock()
					s.RootScope.Post(func() {
						s.ResourceRev.Update(func(n int) int { return n + 1 })
					})
					return
				}
			}
		}

		if token == "" {
			s.resourceMu.Lock()
			delete(s.resourceLoading, memKey)
			s.resourceErr[memKey] = services.ErrUnauthorized.Error()
			s.resourceMu.Unlock()
			s.RootScope.Post(func() {
				s.ResourceRev.Update(func(n int) int { return n + 1 })
			})
			return
		}

		// 2. Fetch from Feishu OpenAPI and store in per-account disk cache.
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		data, contentType, err := s.Client.DownloadMessageResource(ctx, token, messageID, fileKey, resourceType)
		var savedPath string
		if err == nil && len(data) > 0 && s.Cache != nil && accountID != "" {
			if ac, cErr := s.Cache.Account(accountID); cErr == nil && ac != nil {
				if p, pErr := ac.PutMedia(diskKey, cat, fileName, contentType, data, cacheCfg); pErr == nil {
					savedPath = p
				}
			}
		}

		s.resourceMu.Lock()
		delete(s.resourceLoading, memKey)
		if err != nil {
			s.resourceErr[memKey] = err.Error()
		} else {
			s.resourceCache[memKey] = data
			if savedPath != "" {
				s.resourcePaths[memKey] = savedPath
			}
		}
		s.resourceMu.Unlock()
		s.RootScope.Post(func() {
			s.ResourceRev.Update(func(n int) int { return n + 1 })
		})
	}()
}

// GetCachedVideoPath returns the local disk path of a cached video if already downloaded.
func (s *AppState) GetCachedVideoPath(messageID, fileKey string) string {
	if messageID == "" || fileKey == "" {
		return ""
	}
	memKey := messageID + ":" + fileKey
	s.resourceMu.RLock()
	p := s.resourcePaths[memKey]
	s.resourceMu.RUnlock()
	if p != "" {
		return p
	}
	if ac := s.activeAccountCache(); ac != nil {
		if diskPath, ok := ac.GetMediaPath(diskMediaKey(messageID, fileKey, models.MediaCategoryVideo), models.MediaCategoryVideo); ok {
			s.resourceMu.Lock()
			s.resourcePaths[memKey] = diskPath
			s.resourceMu.Unlock()
			return diskPath
		}
	}
	return ""
}

// EnsureVideoCached ensures a video message attachment is downloaded into the account's
// disk cache directory and returns its local file path for direct playback with core.Video.
func (s *AppState) EnsureVideoCached(messageID, fileKey, fileName string, onDone func(localPath string, err error)) {
	if messageID == "" || fileKey == "" {
		if onDone != nil {
			onDone("", fmt.Errorf("缺少视频资源标识"))
		}
		return
	}
	if existing := s.GetCachedVideoPath(messageID, fileKey); existing != "" {
		if onDone != nil {
			onDone(existing, nil)
		}
		return
	}
	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" {
		if onDone != nil {
			onDone("", services.ErrUnauthorized)
		}
		return
	}
	token := sess.AccessToken
	accountID := s.ActiveAccountID.Get()
	cacheCfg := s.CacheConfig.Get()
	memKey := messageID + ":" + fileKey
	diskKey := diskMediaKey(messageID, fileKey, models.MediaCategoryVideo)

	go func() {
		// Double-check disk cache off the UI thread.
		if s.Cache != nil && accountID != "" {
			if ac, err := s.Cache.Account(accountID); err == nil && ac != nil {
				if p, ok := ac.GetMediaPath(diskKey, models.MediaCategoryVideo); ok {
					s.resourceMu.Lock()
					s.resourcePaths[memKey] = p
					s.resourceMu.Unlock()
					s.RootScope.Post(func() {
						s.ResourceRev.Update(func(n int) int { return n + 1 })
						if onDone != nil {
							onDone(p, nil)
						}
					})
					return
				}
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		data, contentType, err := s.Client.DownloadMessageResource(ctx, token, messageID, fileKey, "file")
		if err != nil {
			s.RootScope.Post(func() {
				if onDone != nil {
					onDone("", err)
				}
			})
			return
		}
		if len(data) == 0 {
			s.RootScope.Post(func() {
				if onDone != nil {
					onDone("", fmt.Errorf("视频文件为空"))
				}
			})
			return
		}

		var localPath string
		if s.Cache != nil && accountID != "" {
			if ac, cErr := s.Cache.Account(accountID); cErr == nil && ac != nil {
				localPath, err = ac.PutMedia(diskKey, models.MediaCategoryVideo, fileName, contentType, data, cacheCfg)
			}
		}
		if err != nil || localPath == "" {
			s.RootScope.Post(func() {
				if err == nil {
					err = fmt.Errorf("写入视频缓存失败")
				}
				if onDone != nil {
					onDone("", err)
				}
			})
			return
		}

		s.resourceMu.Lock()
		s.resourcePaths[memKey] = localPath
		s.resourceMu.Unlock()

		s.RootScope.Post(func() {
			s.ResourceRev.Update(func(n int) int { return n + 1 })
			if onDone != nil {
				onDone(localPath, nil)
			}
		})
	}()
}

// UpdateNotificationConfig persists notification preferences and refreshes the OS badge.
func (s *AppState) UpdateNotificationConfig(cfg models.NotificationConfig) {
	cfg = cfg.Normalize()
	s.NotificationConfig.Set(cfg)
	s.Store.SaveNotificationConfig(cfg)
	s.syncAppBadge()
}

// RefreshNotificationPermission queries the current OS notification permission status.
func (s *AppState) RefreshNotificationPermission() {
	if s == nil || s.Notifier == nil {
		return
	}
	s.Notifier.QueryPermission(func(p core.NotificationPermission) {
		s.NotificationPermission.Set(p)
	})
}

// RequestNotificationPermission prompts the OS for notification permission.
func (s *AppState) RequestNotificationPermission(onDone func(core.NotificationPermission)) {
	if s == nil || s.Notifier == nil {
		if onDone != nil {
			onDone(core.NotificationsUnavailable)
		}
		return
	}
	s.Notifier.RequestPermission(func(p core.NotificationPermission) {
		s.NotificationPermission.Set(p)
		if onDone != nil {
			onDone(p)
		}
	})
}

// PreviewNotificationTone plays the selected sound tone for settings preview.
func (s *AppState) PreviewNotificationTone(tone models.NotificationSoundTone) {
	if s == nil || s.Notifier == nil {
		return
	}
	cfg := s.NotificationConfig.Get().Normalize()
	s.Notifier.PlayTone(tone, cfg.SoundVolume)
}

// SendTestNotification triggers a test OS notification and plays the configured tone.
func (s *AppState) SendTestNotification() {
	if s == nil || s.Notifier == nil {
		return
	}
	cfg := s.NotificationConfig.Get().Normalize()
	s.Notifier.SendTestNotification(cfg, func(shown bool) {
		if !shown {
			s.Notify("测试通知未弹出", "系统未授予通知权限或当前运行模式不支持系统横幅", ui.ToastWarning)
		}
	})
}

// ClearUnreadForChat resets the unread count for chatID and updates the OS app badge.
func (s *AppState) ClearUnreadForChat(chatID string) {
	if chatID == "" {
		return
	}
	curr := s.UnreadCounts.Get()
	if curr[chatID] == 0 {
		return
	}
	next := make(map[string]int, len(curr))
	for k, v := range curr {
		if k != chatID && v > 0 {
			next[k] = v
		}
	}
	s.UnreadCounts.Set(next)
	s.syncAppBadge()
}

// UnreadCountFor returns the unread message count for chatID.
func (s *AppState) UnreadCountFor(chatID string) int {
	if chatID == "" {
		return 0
	}
	return s.UnreadCounts.Get()[chatID]
}

// TotalUnreadBadgeCount computes the badge count according to NotificationConfig.
func (s *AppState) TotalUnreadBadgeCount() int {
	cfg := s.NotificationConfig.Get().Normalize()
	if !cfg.BadgeEnabled {
		return 0
	}
	counts := s.UnreadCounts.Get()
	total := 0
	for _, n := range counts {
		if n <= 0 {
			continue
		}
		if cfg.CountUnreadChats {
			total++
		} else {
			total += n
		}
	}
	return total
}

func (s *AppState) syncAppBadge() {
	if s == nil || s.Notifier == nil {
		return
	}
	s.Notifier.SetBadge(s.TotalUnreadBadgeCount())
}

// SelectChatByID finds a chat in the current list and selects it (used by notification click handlers).
func (s *AppState) SelectChatByID(chatID string) {
	if chatID == "" {
		return
	}
	for _, c := range s.Chats.Get() {
		if c.ChatID == chatID {
			copyChat := c
			s.SelectChat(&copyChat)
			return
		}
	}
}
