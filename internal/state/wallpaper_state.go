package state

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/larkite/larkite/internal/assets/wallpapers"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
)

type cachedWallpaperSVG struct {
	svg    *core.SVG
	tinted bool
}

// AllWallpapers returns user-imported wallpapers followed by built-in wallpapers.
func (s *AppState) AllWallpapers() []models.WallpaperItem {
	custom := s.CustomWallpapers.Get()
	builtins := wallpapers.Builtins()

	out := make([]models.WallpaperItem, 0, len(custom)+len(builtins))
	out = append(out, custom...)
	for _, b := range builtins {
		out = append(out, models.WallpaperItem{
			ID:        b.ID,
			Name:      b.Name,
			Format:    b.Format,
			Builtin:   true,
			IsPattern: b.IsPattern,
		})
	}
	return out
}

// ActiveWallpaper returns the currently selected wallpaper, or nil if none is active.
func (s *AppState) ActiveWallpaper() *models.WallpaperItem {
	id := s.ActiveWallpaperID.Get()
	if id == "" {
		return nil
	}
	for _, item := range s.AllWallpapers() {
		if item.ID == id {
			cp := item
			return &cp
		}
	}
	return nil
}

// ActiveWallpaperLabel returns a human-readable label for the current wallpaper.
func (s *AppState) ActiveWallpaperLabel() string {
	if item := s.ActiveWallpaper(); item != nil {
		return item.Name
	}
	switch s.WallpaperConfig.Get().BaseType {
	case models.WallpaperBaseSolid:
		return "纯色背景"
	case models.WallpaperBaseGradient:
		return "渐变背景"
	default:
		return "默认无背景"
	}
}

// SelectWallpaper activates a wallpaper by ID (empty string clears the background).
func (s *AppState) SelectWallpaper(id string) {
	s.ActiveWallpaperID.Set(id)
	s.Store.SaveActiveWallpaperID(id)
}

// SetWallpaperOpacity updates and persists the background opacity (0.05 - 1.0).
func (s *AppState) SetWallpaperOpacity(opacity float64) {
	cfg := s.WallpaperConfig.Get()
	cfg.Opacity = opacity
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperBlur toggles and persists the background blur effect.
func (s *AppState) SetWallpaperBlur(blur bool) {
	cfg := s.WallpaperConfig.Get()
	cfg.Blur = blur
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperBaseType updates the chat background base layer mode (none, solid, gradient)
// and ensures default colors are populated when switching to solid or gradient.
func (s *AppState) SetWallpaperBaseType(baseType models.WallpaperBaseType) {
	cfg := s.WallpaperConfig.Get()
	prevType := cfg.BaseType
	cfg.BaseType = baseType
	if baseType == models.WallpaperBaseSolid || baseType == models.WallpaperBaseGradient {
		if cfg.BaseColor == "" {
			cfg.BaseColor = models.DefaultWallpaperBaseColor
		}
	}
	if baseType == models.WallpaperBaseGradient {
		if cfg.BaseColorEnd == "" {
			cfg.BaseColorEnd = models.DefaultWallpaperBaseColorEnd
		}
		if prevType != models.WallpaperBaseGradient && cfg.BaseAngle == 0 {
			cfg.BaseAngle = models.DefaultWallpaperBaseAngle
		}
	}
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperBaseColor updates and persists the solid or gradient start base color.
func (s *AppState) SetWallpaperBaseColor(hex string) {
	cfg := s.WallpaperConfig.Get()
	cfg.BaseColor = normalizeWallpaperHex(hex)
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperBaseColorEnd updates and persists the gradient end base color.
func (s *AppState) SetWallpaperBaseColorEnd(hex string) {
	cfg := s.WallpaperConfig.Get()
	cfg.BaseColorEnd = normalizeWallpaperHex(hex)
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperBaseAngle updates and persists the linear gradient angle (0 - 360).
func (s *AppState) SetWallpaperBaseAngle(angle float64) {
	cfg := s.WallpaperConfig.Get()
	cfg.BaseAngle = angle
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperGradient applies a 2-color linear gradient base background atomically.
func (s *AppState) SetWallpaperGradient(startHex, endHex string, angle float64) {
	cfg := s.WallpaperConfig.Get()
	cfg.BaseType = models.WallpaperBaseGradient
	if norm := normalizeWallpaperHex(startHex); norm != "" {
		cfg.BaseColor = norm
	}
	if norm := normalizeWallpaperHex(endHex); norm != "" {
		cfg.BaseColorEnd = norm
	}
	cfg.BaseAngle = angle
	s.saveWallpaperConfig(cfg)
}

// SetWallpaperPatternColor updates and persists the SVG pattern tint color
// (empty string follows the active theme's text color).
func (s *AppState) SetWallpaperPatternColor(hex string) {
	cfg := s.WallpaperConfig.Get()
	cfg.PatternColor = normalizeWallpaperHex(hex)
	s.saveWallpaperConfig(cfg)
}

// ResetWallpaperColors clears custom base color/gradient and pattern color settings.
func (s *AppState) ResetWallpaperColors() {
	cfg := s.WallpaperConfig.Get()
	cfg.BaseType = models.WallpaperBaseNone
	cfg.PatternColor = ""
	s.saveWallpaperConfig(cfg)
}

func (s *AppState) saveWallpaperConfig(cfg models.WallpaperConfig) {
	cfg = cfg.Clamp()
	s.WallpaperConfig.Set(cfg)
	s.Store.SaveWallpaperConfig(cfg)
}

func normalizeWallpaperHex(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if c, ok := theme.ParseHexColor(trimmed); ok {
		return theme.FormatHex(c)
	}
	return ""
}

// ImportWallpaperFile reads a user-picked image or SVG file, persists a copy
// into the app's wallpaper directory, adds it to the gallery, and selects it.
func (s *AppState) ImportWallpaperFile(file core.File) error {
	ext := models.NormalizeWallpaperFormat(file.Name)
	if ext == "" {
		ext = inferFormatFromMIME(file.MIME)
	}
	if ext == "" {
		return fmt.Errorf("不支持的文件格式，请选择 SVG、PNG、JPG 或 WEBP")
	}

	data, err := readPickedFileBytes(file)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}
	if len(data) == 0 {
		return fmt.Errorf("所选文件为空")
	}
	if ext == "svg" {
		if _, err := core.ParseSVG(data); err != nil {
			return fmt.Errorf("SVG 解析失败: %w", err)
		}
	}

	id := models.NewCustomWallpaperID()
	dir, err := wallpaperStorageDir()
	if err != nil {
		return err
	}
	safeName := strings.ReplaceAll(id, ":", "_") + "." + ext
	dstPath := filepath.Join(dir, safeName)
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return fmt.Errorf("保存背景文件失败: %w", err)
	}

	displayName := strings.TrimSuffix(filepath.Base(file.Name), filepath.Ext(file.Name))
	if displayName == "" {
		displayName = "自定义背景"
	}

	item := models.WallpaperItem{
		ID:        id,
		Name:      displayName,
		Format:    ext,
		Builtin:   false,
		FilePath:  dstPath,
		CreatedAt: time.Now(),
	}

	s.wallpaperMu.Lock()
	s.wallpaperDataCache[id] = data
	s.wallpaperMu.Unlock()

	cur := s.CustomWallpapers.Get()
	next := make([]models.WallpaperItem, 0, len(cur)+1)
	next = append(next, item)
	next = append(next, cur...)
	s.CustomWallpapers.Set(next)
	s.Store.SaveCustomWallpapers(next)
	s.SelectWallpaper(id)
	return nil
}

// DeleteCustomWallpaper removes an imported wallpaper from the gallery and disk.
func (s *AppState) DeleteCustomWallpaper(id string) {
	cur := s.CustomWallpapers.Get()
	next := make([]models.WallpaperItem, 0, len(cur))
	var removedPath string
	found := false
	for _, item := range cur {
		if item.ID == id {
			found = true
			removedPath = item.FilePath
			continue
		}
		next = append(next, item)
	}
	if !found {
		return
	}

	if removedPath != "" {
		_ = os.Remove(removedPath)
	}
	if cachePath, err := wallpaperBlurCachePath(id); err == nil {
		_ = os.Remove(cachePath)
	}

	s.wallpaperMu.Lock()
	delete(s.wallpaperDataCache, id)
	delete(s.wallpaperBlurredCache, id)
	delete(s.wallpaperSVGCache, id)
	s.wallpaperMu.Unlock()

	s.CustomWallpapers.Set(next)
	s.Store.SaveCustomWallpapers(next)
	if s.ActiveWallpaperID.Get() == id {
		s.SelectWallpaper("")
	}
}

// WallpaperBytes returns the raw file bytes for a built-in or custom wallpaper.
func (s *AppState) WallpaperBytes(item models.WallpaperItem) ([]byte, bool) {
	s.wallpaperMu.RLock()
	if data, ok := s.wallpaperDataCache[item.ID]; ok {
		s.wallpaperMu.RUnlock()
		return data, true
	}
	s.wallpaperMu.RUnlock()

	var data []byte
	var ok bool
	if item.Builtin {
		data, ok = wallpapers.ReadBuiltin(item.ID)
	} else if item.FilePath != "" {
		if b, err := os.ReadFile(item.FilePath); err == nil {
			data = b
			ok = true
		}
	}
	if !ok || len(data) == 0 {
		return nil, false
	}

	s.wallpaperMu.Lock()
	s.wallpaperDataCache[item.ID] = data
	s.wallpaperMu.Unlock()
	return data, true
}

// WallpaperBlurredBytes returns a pre-blurred, downscaled PNG version of a
// raster wallpaper, computed once and cached in memory and as a temporary cache
// file on disk to avoid per-frame blur shaders and repeated recomputation.
func (s *AppState) WallpaperBlurredBytes(item models.WallpaperItem) ([]byte, bool) {
	if item.Format == "svg" {
		return nil, false
	}
	s.wallpaperMu.RLock()
	if blurred, ok := s.wallpaperBlurredCache[item.ID]; ok {
		s.wallpaperMu.RUnlock()
		return blurred, true
	}
	s.wallpaperMu.RUnlock()

	cachePath, cacheErr := wallpaperBlurCachePath(item.ID)
	if cacheErr == nil {
		if cached, err := os.ReadFile(cachePath); err == nil && len(cached) > 0 {
			s.wallpaperMu.Lock()
			s.wallpaperBlurredCache[item.ID] = cached
			s.wallpaperMu.Unlock()
			return cached, true
		}
	}

	raw, ok := s.WallpaperBytes(item)
	if !ok {
		return nil, false
	}
	blurred, err := preblurImageToPNG(raw)
	if err != nil {
		return raw, true
	}

	if cacheErr == nil {
		_ = os.WriteFile(cachePath, blurred, 0o644)
	}

	s.wallpaperMu.Lock()
	s.wallpaperBlurredCache[item.ID] = blurred
	s.wallpaperMu.Unlock()
	return blurred, true
}

// WallpaperSVG returns the parsed SVG and whether it should be tinted with theme text color.
func (s *AppState) WallpaperSVG(item models.WallpaperItem) (*core.SVG, bool) {
	if item.Format != "svg" {
		return nil, false
	}
	s.wallpaperMu.RLock()
	if cached, ok := s.wallpaperSVGCache[item.ID]; ok {
		s.wallpaperMu.RUnlock()
		return cached.svg, cached.tinted
	}
	s.wallpaperMu.RUnlock()

	data, ok := s.WallpaperBytes(item)
	if !ok {
		return nil, false
	}

	prepared, tinted := wallpapers.PrepareSVGForTheme(data)
	prepared = wallpapers.EnsureSVGCover(prepared)
	svg, err := core.ParseSVG(prepared)
	if err != nil {
		return nil, false
	}

	s.wallpaperMu.Lock()
	s.wallpaperSVGCache[item.ID] = cachedWallpaperSVG{svg: svg, tinted: tinted}
	s.wallpaperMu.Unlock()
	return svg, tinted
}

func wallpaperStorageDir() (string, error) {
	baseDir, err := os.UserConfigDir()
	if err != nil || baseDir == "" {
		baseDir = os.TempDir()
	}
	dir := filepath.Join(baseDir, "Larkite", "wallpapers")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建背景目录失败: %w", err)
	}
	return dir, nil
}

func wallpaperBlurCachePath(id string) (string, error) {
	baseDir, err := os.UserCacheDir()
	if err != nil || baseDir == "" {
		baseDir = os.TempDir()
	}
	dir := filepath.Join(baseDir, "Larkite", "wallpaper_blur")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(id))
	return filepath.Join(dir, hex.EncodeToString(sum[:16])+".png"), nil
}

func readPickedFileBytes(file core.File) ([]byte, error) {
	if file.Path != "" {
		if b, err := os.ReadFile(file.Path); err == nil {
			return b, nil
		}
	}
	rc, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, 32*1024*1024))
}

func inferFormatFromMIME(mime string) string {
	m := strings.ToLower(strings.TrimSpace(mime))
	switch {
	case strings.Contains(m, "svg"):
		return "svg"
	case strings.Contains(m, "png"):
		return "png"
	case strings.Contains(m, "jpeg"), strings.Contains(m, "jpg"):
		return "jpg"
	case strings.Contains(m, "webp"):
		return "webp"
	case strings.Contains(m, "gif"):
		return "gif"
	default:
		return ""
	}
}
