package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larkite/larkite/internal/assets/wallpapers"
	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestBuiltInWallpapersLoadAndParse(t *testing.T) {
	builtins := wallpapers.Builtins()
	if len(builtins) != 5 {
		t.Fatalf("expected 5 built-in wallpapers, got %d", len(builtins))
	}

	for _, b := range builtins {
		data, ok := wallpapers.ReadBuiltin(b.ID)
		if !ok || len(data) == 0 {
			t.Fatalf("failed to read built-in wallpaper %s", b.ID)
		}
		if b.Format == "svg" {
			prepared, tinted := wallpapers.PrepareSVGForTheme(data)
			if !tinted {
				t.Fatalf("expected pattern SVG %s to be tinted for theme", b.ID)
			}
			prepared = wallpapers.EnsureSVGCover(prepared)
			if !strings.Contains(string(prepared), `preserveAspectRatio="xMidYMid slice"`) {
				t.Fatalf("expected EnsureSVGCover to set xMidYMid slice on %s", b.ID)
			}
			if _, err := core.ParseSVG(prepared); err != nil {
				t.Fatalf("failed to parse prepared SVG %s: %v", b.ID, err)
			}
		}
	}
}

func TestWallpaperSelectionImportAndDelete(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpHome)

	var app *AppState
	var cxRoot *core.Scope
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cxRoot = cx
		app = NewAppState(cx)
		return core.View{}
	})

	app.SelectWallpaper("")
	if app.ActiveWallpaper() != nil {
		t.Fatalf("expected no active wallpaper initially")
	}
	if got := app.ActiveWallpaperLabel(); got != "默认无背景" {
		t.Fatalf("expected 默认无背景, got %q", got)
	}

	// Select a built-in SVG wallpaper.
	app.SelectWallpaper("builtin:pattern-1.svg")
	wp := app.ActiveWallpaper()
	if wp == nil || wp.ID != "builtin:pattern-1.svg" {
		t.Fatalf("expected builtin:pattern-1.svg active, got %+v", wp)
	}
	if svg, tinted := app.WallpaperSVG(*wp); svg == nil || !tinted {
		t.Fatalf("expected parsed & tinted SVG for builtin:pattern-1.svg")
	}

	// Import a custom SVG file.
	svgSrc := filepath.Join(tmpHome, "custom-bg.svg")
	svgContent := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><circle cx="50" cy="50" r="40" stroke="#000000" fill="none"/></svg>`)
	if err := os.WriteFile(svgSrc, svgContent, 0o644); err != nil {
		t.Fatalf("write temp svg: %v", err)
	}
	if err := app.ImportWallpaperFile(core.File{
		Name: "custom-bg.svg",
		Path: svgSrc,
		MIME: "image/svg+xml",
	}); err != nil {
		t.Fatalf("ImportWallpaperFile failed: %v", err)
	}

	all := app.AllWallpapers()
	if len(all) != 6 {
		t.Fatalf("expected 6 wallpapers after import, got %d", len(all))
	}
	if all[0].Builtin || all[0].Name != "custom-bg" || all[0].Format != "svg" {
		t.Fatalf("unexpected imported wallpaper at index 0: %+v", all[0])
	}
	if app.ActiveWallpaperID.Get() != all[0].ID {
		t.Fatalf("expected newly imported wallpaper %s to be active, got %s", all[0].ID, app.ActiveWallpaperID.Get())
	}

	// Reject unsupported format.
	if err := app.ImportWallpaperFile(core.File{Name: "notes.txt"}); err == nil {
		t.Fatalf("expected error for unsupported file format")
	}

	// Verify ConfigStore persisted custom wallpaper and active ID.
	store := services.NewConfigStore(cxRoot)
	if gotID := store.LoadActiveWallpaperID(); gotID != all[0].ID {
		t.Fatalf("persisted active wallpaper ID = %q, want %q", gotID, all[0].ID)
	}
	if gotCustom := store.LoadCustomWallpapers(); len(gotCustom) != 1 || gotCustom[0].ID != all[0].ID {
		t.Fatalf("persisted custom wallpapers = %+v, want 1 item", gotCustom)
	}

	// Delete imported wallpaper -> resets active wallpaper to empty.
	importedID := all[0].ID
	importedPath := all[0].FilePath
	app.DeleteCustomWallpaper(importedID)
	if len(app.CustomWallpapers.Get()) != 0 {
		t.Fatalf("expected 0 custom wallpapers after delete")
	}
	if app.ActiveWallpaperID.Get() != "" {
		t.Fatalf("expected active wallpaper cleared after deleting active item, got %q", app.ActiveWallpaperID.Get())
	}
	if _, err := os.Stat(importedPath); !os.IsNotExist(err) {
		t.Fatalf("expected imported file %s to be removed from disk", importedPath)
	}

	// Verify opacity & blur config persistence and clamping.
	app.SetWallpaperOpacity(0.65)
	app.SetWallpaperBlur(true)
	if cfg := app.WallpaperConfig.Get(); cfg.Opacity != 0.65 || !cfg.Blur {
		t.Fatalf("unexpected WallpaperConfig: %+v", cfg)
	}
	app.SetWallpaperOpacity(2.5)
	if cfg := app.WallpaperConfig.Get(); cfg.Opacity != 1.0 {
		t.Fatalf("expected opacity clamped to 1.0, got %v", cfg.Opacity)
	}
	if loadedCfg := store.LoadWallpaperConfig(); loadedCfg.Opacity != 1.0 || !loadedCfg.Blur {
		t.Fatalf("persisted WallpaperConfig = %+v, want Opacity=1.0 Blur=true", loadedCfg)
	}

	// Verify pre-blurred raster image generation & caching.
	pngWP := models.WallpaperItem{ID: "builtin:flowers_cutout.png", Format: "png", Builtin: true}
	blurred1, ok := app.WallpaperBlurredBytes(pngWP)
	if !ok || len(blurred1) == 0 {
		t.Fatalf("expected pre-blurred PNG bytes for builtin:flowers_cutout.png")
	}
	blurred2, ok := app.WallpaperBlurredBytes(pngWP)
	if !ok || len(blurred2) != len(blurred1) {
		t.Fatalf("expected cached pre-blurred PNG bytes")
	}

	// Verify model helper.
	if f := models.NormalizeWallpaperFormat("TEST.PNG"); f != "png" {
		t.Fatalf("NormalizeWallpaperFormat = %q, want png", f)
	}
}

func TestWallpaperBaseColorGradientAndPatternColor(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmpHome)

	var app *AppState
	var cxRoot *core.Scope
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cxRoot = cx
		app = NewAppState(cx)
		return core.View{}
	})

	app.SelectWallpaper("")
	app.SetWallpaperBaseType(models.WallpaperBaseSolid)
	cfg := app.WallpaperConfig.Get()
	if cfg.BaseType != models.WallpaperBaseSolid || cfg.BaseColor != models.DefaultWallpaperBaseColor {
		t.Fatalf("unexpected solid base config: %+v", cfg)
	}
	if got := app.ActiveWallpaperLabel(); got != "纯色背景" {
		t.Fatalf("ActiveWallpaperLabel = %q, want 纯色背景", got)
	}

	app.SetWallpaperBaseColor("  #1E293B ")
	if got := app.WallpaperConfig.Get().BaseColor; got != "#1e293b" {
		t.Fatalf("BaseColor = %q, want #1e293b", got)
	}

	app.SetWallpaperGradient("#f472b6", "#fb923c", 225)
	cfg = app.WallpaperConfig.Get()
	if cfg.BaseType != models.WallpaperBaseGradient || cfg.BaseColor != "#f472b6" || cfg.BaseColorEnd != "#fb923c" || cfg.BaseAngle != 225 {
		t.Fatalf("unexpected gradient config: %+v", cfg)
	}
	if got := app.ActiveWallpaperLabel(); got != "渐变背景" {
		t.Fatalf("ActiveWallpaperLabel = %q, want 渐变背景", got)
	}

	app.SetWallpaperBaseAngle(500)
	if got := app.WallpaperConfig.Get().BaseAngle; got != 360 {
		t.Fatalf("expected BaseAngle clamped to 360, got %v", got)
	}

	app.SetWallpaperPatternColor("#FFFFFF")
	if got := app.WallpaperConfig.Get().PatternColor; got != "#ffffff" {
		t.Fatalf("PatternColor = %q, want #ffffff", got)
	}

	store := services.NewConfigStore(cxRoot)
	loaded := store.LoadWallpaperConfig()
	if loaded.BaseType != models.WallpaperBaseGradient || loaded.BaseColor != "#f472b6" || loaded.BaseColorEnd != "#fb923c" || loaded.BaseAngle != 360 || loaded.PatternColor != "#ffffff" {
		t.Fatalf("persisted WallpaperConfig mismatch: %+v", loaded)
	}

	app.ResetWallpaperColors()
	cfg = app.WallpaperConfig.Get()
	if cfg.BaseType != models.WallpaperBaseNone || cfg.PatternColor != "" {
		t.Fatalf("expected ResetWallpaperColors to clear BaseType and PatternColor, got %+v", cfg)
	}
}
