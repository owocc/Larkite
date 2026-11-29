package datastorage

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDataStoragePageControlsAndIndependentStickerQuota(t *testing.T) {
	var appState *state.AppState
	openedPolling := false

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return Page(cx, appState, func() { openedPolling = true })
	}, nsgotest.Size(680, 2200), nsgotest.Environment(core.Environment{
		OS:    core.OSMacOS,
		Idiom: core.IdiomDesktop,
	}))

	if app.Find("settings-data-storage-page") == nil {
		t.Fatal("expected settings-data-storage-page to render")
	}
	if app.Find("cache-usage-ring") == nil {
		t.Fatal("expected cache-usage-ring canvas to render")
	}
	if app.Find("btn-cache-open-dir") == nil {
		t.Fatal("expected btn-cache-open-dir to render")
	}

	// Change general max cache capacity via chip -> 5120 MB (5 GB).
	app.Press("slider-cache-max-general-chip-5120")
	app.Settle()
	if got := appState.CacheConfig.Get().MaxCacheSizeMB; got != 5120 {
		t.Fatalf("MaxCacheSizeMB = %d, want 5120", got)
	}

	// Change general retention TTL -> 7 days.
	app.Press("cache-general-ttl-7")
	app.Settle()
	if got := appState.CacheConfig.Get().KeepMediaDays; got != 7 {
		t.Fatalf("KeepMediaDays = %d, want 7", got)
	}

	// Change sticker independent capacity -> 1024 MB and longer retention -> 365 days.
	app.Press("slider-cache-max-sticker-chip-1024")
	app.Press("cache-sticker-ttl-365")
	app.Settle()

	cfg := appState.CacheConfig.Get()
	if cfg.StickerMaxSizeMB != 1024 || cfg.StickerKeepDays != 365 {
		t.Fatalf("expected independent sticker config (1024 MB, 365 days), got (%d MB, %d days)", cfg.StickerMaxSizeMB, cfg.StickerKeepDays)
	}
	// General media settings must remain independent of sticker changes.
	if cfg.MaxCacheSizeMB != 5120 || cfg.KeepMediaDays != 7 {
		t.Fatalf("general cache config unexpectedly changed: %+v", cfg)
	}

	// Verify persistence in ConfigStore.
	persisted := appState.Store.LoadCacheConfig()
	if persisted != cfg {
		t.Fatalf("persisted CacheConfig %+v != active %+v", persisted, cfg)
	}

	// Quick navigation to polling settings works.
	app.Press("nav-data-to-polling")
	if !openedPolling {
		t.Fatal("expected nav-data-to-polling callback to fire")
	}

	// Verify Summary formatting helper.
	if got := Summary(models.TotalCacheStats{TotalImageBytes: 2 * 1024 * 1024}); got != "2.0 MB" {
		t.Fatalf("Summary() = %q, want 2.0 MB", got)
	}
}
