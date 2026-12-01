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

// WallpaperBaseType identifies the optional base color layer behind a chat wallpaper.
type WallpaperBaseType string

const (
	WallpaperBaseNone     WallpaperBaseType = ""
	WallpaperBaseSolid    WallpaperBaseType = "solid"
	WallpaperBaseGradient WallpaperBaseType = "gradient"
)

const (
	DefaultWallpaperBaseColor    = "#dbeafe"
	DefaultWallpaperBaseColorEnd = "#ede9fe"
	DefaultWallpaperBaseAngle    = 135.0
)

// WallpaperConfig stores display options for the active chat background.
type WallpaperConfig struct {
	Opacity      float64           `json:"opacity"`
	Blur         bool              `json:"blur"`
	BaseType     WallpaperBaseType `json:"base_type,omitempty"`
	BaseColor    string            `json:"base_color,omitempty"`
	BaseColorEnd string            `json:"base_color_end,omitempty"`
	BaseAngle    float64           `json:"base_angle,omitempty"`
	PatternColor string            `json:"pattern_color,omitempty"`
}

// DefaultWallpaperConfig returns the default opacity, blur, and color settings.
func DefaultWallpaperConfig() WallpaperConfig {
	return WallpaperConfig{
		Opacity:   0.25,
		Blur:      false,
		BaseAngle: DefaultWallpaperBaseAngle,
	}
}

// HasBaseColor reports whether a custom solid or gradient base color is enabled.
func (c WallpaperConfig) HasBaseColor() bool {
	return c.BaseType == WallpaperBaseSolid || c.BaseType == WallpaperBaseGradient
}

// Clamp normalizes Opacity to [0.05, 1.0], BaseType, and BaseAngle to [0, 360].
func (c WallpaperConfig) Clamp() WallpaperConfig {
	if c.Opacity <= 0 {
		c.Opacity = 0.25
	} else if c.Opacity < 0.05 {
		c.Opacity = 0.05
	} else if c.Opacity > 1.0 {
		c.Opacity = 1.0
	}
	switch c.BaseType {
	case WallpaperBaseSolid, WallpaperBaseGradient:
	default:
		c.BaseType = WallpaperBaseNone
	}
	if c.BaseAngle < 0 {
		c.BaseAngle = 0
	} else if c.BaseAngle > 360 {
		c.BaseAngle = 360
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
