package models

import (
	"fmt"
	"time"
)

// MediaCategory classifies cached media files on disk so stickers can have
// an independent capacity quota and longer retention period than general media.
type MediaCategory string

const (
	MediaCategoryImage   MediaCategory = "image"
	MediaCategoryVideo   MediaCategory = "video"
	MediaCategorySticker MediaCategory = "sticker"
	MediaCategoryFile    MediaCategory = "file"
)

// CacheConfig stores Telegram-style storage & cache retention preferences.
type CacheConfig struct {
	// MaxCacheSizeMB is the maximum total size (in MiB) for general media cache
	// (images, videos, files). 0 means unlimited.
	MaxCacheSizeMB int64 `json:"max_cache_size_mb"`
	// KeepMediaDays is how many days to keep general cached media before automatic eviction.
	// 0 means keep forever.
	KeepMediaDays int `json:"keep_media_days"`

	// StickerMaxSizeMB is the dedicated maximum size (in MiB) for stickers / emoji packs.
	// Stickers are isolated from general media eviction. 0 means unlimited.
	StickerMaxSizeMB int64 `json:"sticker_max_size_mb"`
	// StickerKeepDays is how many days to keep cached stickers / emoji packs.
	// Defaults to a much longer retention period than general media; 0 means keep forever.
	StickerKeepDays int `json:"sticker_keep_days"`

	// StructuredCacheEnabled controls whether chats, messages, members, and users
	// are persisted in per-account SQLite databases to reduce API requests.
	StructuredCacheEnabled bool `json:"structured_cache_enabled"`
}

// DefaultCacheConfig returns sensible Telegram-inspired cache defaults:
// 2 GB general media kept for 30 days, and a separate 512 MB sticker pool kept for 180 days.
func DefaultCacheConfig() CacheConfig {
	return CacheConfig{
		MaxCacheSizeMB:         2048,
		KeepMediaDays:          30,
		StickerMaxSizeMB:       512,
		StickerKeepDays:        180,
		StructuredCacheEnabled: true,
	}
}

// Normalize ensures CacheConfig fields are within valid bounds.
func (c CacheConfig) Normalize() CacheConfig {
	if c.MaxCacheSizeMB < 0 {
		c.MaxCacheSizeMB = 0
	}
	if c.KeepMediaDays < 0 {
		c.KeepMediaDays = 0
	}
	if c.StickerMaxSizeMB < 0 {
		c.StickerMaxSizeMB = 0
	}
	if c.StickerKeepDays < 0 {
		c.StickerKeepDays = 0
	}
	return c
}

// GeneralLimitBytes returns the general media cache byte limit (0 = unlimited).
func (c CacheConfig) GeneralLimitBytes() int64 {
	if c.MaxCacheSizeMB <= 0 {
		return 0
	}
	return c.MaxCacheSizeMB * 1024 * 1024
}

// StickerLimitBytes returns the sticker cache byte limit (0 = unlimited).
func (c CacheConfig) StickerLimitBytes() int64 {
	if c.StickerMaxSizeMB <= 0 {
		return 0
	}
	return c.StickerMaxSizeMB * 1024 * 1024
}

// TTLForCategory returns the retention duration for a media category (0 = forever).
func (c CacheConfig) TTLForCategory(cat MediaCategory) time.Duration {
	days := c.KeepMediaDays
	if cat == MediaCategorySticker {
		days = c.StickerKeepDays
	}
	if days <= 0 {
		return 0
	}
	return time.Duration(days) * 24 * time.Hour
}

// AccountCacheStats summarizes disk and SQLite usage for a single account.
type AccountCacheStats struct {
	AccountID    string
	AccountDir   string
	ImageBytes   int64
	ImageCount   int
	VideoBytes   int64
	VideoCount   int
	StickerBytes int64
	StickerCount int
	FileBytes    int64
	FileCount    int
	DBBytes      int64
	ChatCount    int
	MessageCount int
	MemberCount  int
	UserCount    int
}

// MediaBytes returns total bytes across all cached media categories.
func (s AccountCacheStats) MediaBytes() int64 {
	return s.ImageBytes + s.VideoBytes + s.StickerBytes + s.FileBytes
}

// GeneralMediaBytes returns bytes counted toward the general media quota (excluding stickers).
func (s AccountCacheStats) GeneralMediaBytes() int64 {
	return s.ImageBytes + s.VideoBytes + s.FileBytes
}

// TotalBytes returns total cache size for this account (media + SQLite database).
func (s AccountCacheStats) TotalBytes() int64 {
	return s.MediaBytes() + s.DBBytes
}

// TotalCacheStats aggregates cache statistics across all accounts plus shared caches.
type TotalCacheStats struct {
	RootDir           string
	LinkPreviewBytes  int64
	Accounts          []AccountCacheStats
	TotalImageBytes   int64
	TotalVideoBytes   int64
	TotalStickerBytes int64
	TotalFileBytes    int64
	TotalDBBytes      int64
	TotalChatCount    int
	TotalMessageCount int
}

// TotalBytes returns the grand total bytes across all cached categories.
func (s TotalCacheStats) TotalBytes() int64 {
	return s.TotalImageBytes + s.TotalVideoBytes + s.TotalStickerBytes + s.TotalFileBytes + s.TotalDBBytes + s.LinkPreviewBytes
}

// FormatBytes formats a byte count into a human-readable string (B, KB, MB, GB).
func FormatBytes(b int64) string {
	if b <= 0 {
		return "0 B"
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case b >= gb:
		return fmt.Sprintf("%.2f GB", float64(b)/float64(gb))
	case b >= mb:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(mb))
	case b >= kb:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(kb))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// FormatCapacityMB formats a MiB capacity limit (0 = 无限制).
func FormatCapacityMB(mb int64) string {
	if mb <= 0 {
		return "无限制"
	}
	if mb >= 1024 && mb%1024 == 0 {
		return fmt.Sprintf("%d GB", mb/1024)
	}
	if mb >= 1024 {
		return fmt.Sprintf("%.1f GB", float64(mb)/1024.0)
	}
	return fmt.Sprintf("%d MB", mb)
}

// FormatKeepDays formats a retention duration in days (0 = 永久).
func FormatKeepDays(days int) string {
	switch {
	case days <= 0:
		return "永久"
	case days == 7:
		return "1 周"
	case days == 30:
		return "1 个月"
	case days == 90:
		return "3 个月"
	case days == 180:
		return "6 个月"
	case days == 365:
		return "1 年"
	default:
		return fmt.Sprintf("%d 天", days)
	}
}
