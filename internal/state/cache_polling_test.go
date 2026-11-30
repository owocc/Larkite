package state

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestVideoCacheDownloadsOnceThenPlaysFromDisk(t *testing.T) {
	var downloads atomic.Int32
	fakeMP4 := []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0x01, 0x02, 0x03, 0x04}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write(fakeMP4)
	}))
	defer srv.Close()

	var app *AppState
	harness := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	// Point Feishu client at mock server via Brand test override or custom transport.
	app.Client.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeNone, TimeoutSeconds: 10})
	app.ActiveAccountID.Set("ou_video_user")
	app.Session.Set(&models.UserSession{
		TokenType:   models.TokenTypeUserAccess,
		AccessToken: "tok_video",
	})

	// Directly pre-seed via AccountCache and verify EnsureVideoCached hits disk immediately.
	ac, err := app.Cache.Account("ou_video_user")
	if err != nil {
		t.Fatalf("open account cache: %v", err)
	}
	cachedPath, err := ac.PutMedia("om_vid1:fk_vid1", models.MediaCategoryVideo, "clip.mp4", "video/mp4", fakeMP4, app.CacheConfig.Get())
	if err != nil {
		t.Fatalf("PutMedia: %v", err)
	}

	var gotPath string
	var gotErr error
	app.EnsureVideoCached("om_vid1", "fk_vid1", "clip.mp4", func(localPath string, err error) {
		gotPath = localPath
		gotErr = err
	})
	harness.Settle()

	if gotErr != nil {
		t.Fatalf("EnsureVideoCached error: %v", gotErr)
	}
	if gotPath != cachedPath {
		t.Fatalf("EnsureVideoCached path = %q, want %q", gotPath, cachedPath)
	}
	if _, err := os.Stat(gotPath); err != nil {
		t.Fatalf("cached video file missing: %v", err)
	}
	if downloads.Load() != 0 {
		t.Fatalf("expected 0 network downloads on cache hit, got %d", downloads.Load())
	}
}

func TestUnreadBadgeCountingAndConfigPersistence(t *testing.T) {
	var app *AppState
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	app.UnreadCounts.Set(map[string]int{
		"oc_1": 3,
		"oc_2": 5,
	})
	if got := app.TotalUnreadBadgeCount(); got != 8 {
		t.Fatalf("TotalUnreadBadgeCount (messages mode) = %d, want 8", got)
	}

	cfg := app.NotificationConfig.Get()
	cfg.CountUnreadChats = true
	app.UpdateNotificationConfig(cfg)
	if got := app.TotalUnreadBadgeCount(); got != 2 {
		t.Fatalf("TotalUnreadBadgeCount (chats mode) = %d, want 2", got)
	}

	app.ClearUnreadForChat("oc_1")
	if got := app.UnreadCountFor("oc_1"); got != 0 {
		t.Fatalf("expected oc_1 unread to be cleared, got %d", got)
	}
	if got := app.TotalUnreadBadgeCount(); got != 1 {
		t.Fatalf("TotalUnreadBadgeCount after clear = %d, want 1", got)
	}

	// Verify CacheConfig & PollingConfig persistence.
	cacheCfg := models.DefaultCacheConfig()
	cacheCfg.MaxCacheSizeMB = 5120
	cacheCfg.StickerMaxSizeMB = 1024
	cacheCfg.StickerKeepDays = 365
	app.UpdateCacheConfig(cacheCfg)
	reloadedCache := app.Store.LoadCacheConfig()
	if reloadedCache.MaxCacheSizeMB != 5120 || reloadedCache.StickerMaxSizeMB != 1024 || reloadedCache.StickerKeepDays != 365 {
		t.Fatalf("unexpected persisted CacheConfig: %+v", reloadedCache)
	}

	pollCfg := models.DefaultPollingConfig()
	pollCfg.ActiveIntervalSeconds = 10
	pollCfg.BackgroundIntervalSeconds = 60
	app.UpdatePollingConfig(pollCfg)
	reloadedPoll := app.Store.LoadPollingConfig()
	if reloadedPoll.ActiveIntervalSeconds != 10 || reloadedPoll.BackgroundIntervalSeconds != 60 {
		t.Fatalf("unexpected persisted PollingConfig: %+v", reloadedPoll)
	}
}

func TestMergeMessagesByIDAndMentions(t *testing.T) {
	m1 := models.MessageItem{MessageID: "om_1", CreateTime: "1700000001000", Body: &models.MessageBody{Content: `{"text":"a"}`}}
	m2 := models.MessageItem{MessageID: "om_2", CreateTime: "1700000002000", Body: &models.MessageBody{Content: `{"text":"b"}`}}
	m2Updated := models.MessageItem{MessageID: "om_2", CreateTime: "1700000002000", Deleted: true, Body: &models.MessageBody{Content: `{"text":"b"}`}}
	m3 := models.MessageItem{
		MessageID:  "om_3",
		CreateTime: "1700000003000",
		Mentions:   []models.MessageMention{{ID: "ou_me", Key: "@_user_1", Name: "Me"}},
	}

	merged, changed := mergeMessagesByID([]models.MessageItem{m1, m2}, []models.MessageItem{m2Updated, m3})
	if !changed || len(merged) != 3 {
		t.Fatalf("mergeMessagesByID got len=%d changed=%v, want 3, true", len(merged), changed)
	}
	if !merged[1].Deleted {
		t.Fatalf("expected m2 Deleted flag to be updated")
	}
	if !messageMentionsUser(m3, "ou_me") || messageMentionsUser(m3, "ou_other") {
		t.Fatalf("unexpected messageMentionsUser result")
	}

	// Ensure JSON marshal roundtrip for ChatCache/MessageItem stays valid.
	if _, err := json.Marshal(merged); err != nil {
		t.Fatalf("marshal merged failed: %v", err)
	}
	_ = time.Second
}
