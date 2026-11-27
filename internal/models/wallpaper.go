package models

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// WallpaperItem represents either a built-in or user-imported chat background.
type WallpaperItem struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Format    string    `json:"format"` // "png", "jpg", "jpeg", "webp", "svg"
	Builtin   bool      `json:"builtin"`
	IsPattern bool      `json:"is_pattern,omitempty"`
	FilePath  string    `json:"file_path,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// WallpaperConfig stores display options for the active chat background.
type WallpaperConfig struct {
	Opacity float64 `json:"opacity"`
	Blur    bool    `json:"blur"`
}

// DefaultWallpaperConfig returns the default opacity and blur settings.
func DefaultWallpaperConfig() WallpaperConfig {
	return WallpaperConfig{
		Opacity: 0.25,
		Blur:    false,
	}
}

// Clamp normalizes Opacity to [0.05, 1.0].
func (c WallpaperConfig) Clamp() WallpaperConfig {
	if c.Opacity <= 0 {
		c.Opacity = 0.25
	} else if c.Opacity < 0.05 {
		c.Opacity = 0.05
	} else if c.Opacity > 1.0 {
		c.Opacity = 1.0
	}
	return c
}

// NewCustomWallpaperID generates a unique ID for a user-imported wallpaper.
func NewCustomWallpaperID() string {
	return fmt.Sprintf("custom:%d", time.Now().UnixNano())
}

// NormalizeWallpaperFormat extracts a lowercase image format from a filename or extension.
func NormalizeWallpaperFormat(name string) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	switch ext {
	case "svg", "png", "jpg", "jpeg", "webp", "gif", "bmp":
		return ext
	default:
		return ""
	}
}
