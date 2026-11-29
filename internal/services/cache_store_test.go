package services

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
)

func TestCacheManagerPerAccountIsolationAndSQLiteStructuredCache(t *testing.T) {
	root := t.TempDir()
	mgr, err := NewCacheManager(root, models.DefaultCacheConfig())
	if err != nil {
		t.Fatalf("NewCacheManager failed: %v", err)
	}
	defer mgr.Close()

	accA, err := mgr.Account("ou_account_a")
	if err != nil {
		t.Fatalf("Account A failed: %v", err)
	}
	accB, err := mgr.Account("ou_account_b")
	if err != nil {
		t.Fatalf("Account B failed: %v", err)
	}

	// Structured chats & messages for Account A.
	chatA := models.ChatItem{
		ChatID:      "oc_chat_1",
		Name:        "研发群",
		ChatMode:    "group",
		ChatType:    "private",
		Description: "内部讨论",
	}
	if err := accA.UpsertChats([]models.ChatItem{chatA}, map[string]bool{"oc_chat_1": true}); err != nil {
		t.Fatalf("UpsertChats failed: %v", err)
	}

	msgs := []models.MessageItem{
		{
			MessageID:  "om_1",
			ChatID:     "oc_chat_1",
			MsgType:    "text",
			CreateTime: "1700000001000",
			Sender:     &models.MessageSender{ID: "ou_u1", SenderName: "Alice"},
			Body:       &models.MessageBody{Content: `{"text":"hello 1"}`},
		},
		{
			MessageID:  "om_2",
			ChatID:     "oc_chat_1",
			MsgType:    "text",
			CreateTime: "1700000002000",
			Sender:     &models.MessageSender{ID: "ou_u2", SenderName: "Bob"},
			Body:       &models.MessageBody{Content: `{"text":"hello 2"}`},
		},
		{
			MessageID:  "om_3",
			ChatID:     "oc_chat_1",
			MsgType:    "text",
			CreateTime: "1700000003000",
			Sender:     &models.MessageSender{ID: "ou_u1", SenderName: "Alice"},
			Body:       &models.MessageBody{Content: `{"text":"hello 3"}`},
		},
	}
	if err := accA.UpsertMessages("oc_chat_1", msgs); err != nil {
		t.Fatalf("UpsertMessages failed: %v", err)
	}

	// Verify chronological ordering & LatestMessageTimeMs.
	loaded, err := accA.LoadMessages("oc_chat_1", 2)
	if err != nil || len(loaded) != 2 {
		t.Fatalf("LoadMessages(limit=2) got %d (err=%v), want 2", len(loaded), err)
	}
	if loaded[0].MessageID != "om_2" || loaded[1].MessageID != "om_3" {
		t.Fatalf("unexpected chronological order: %s, %s", loaded[0].MessageID, loaded[1].MessageID)
	}

	older, err := accA.LoadMessagesBefore("oc_chat_1", 1700000002000, 10)
	if err != nil || len(older) != 1 || older[0].MessageID != "om_1" {
		t.Fatalf("LoadMessagesBefore got %+v (err=%v), want [om_1]", older, err)
	}

	latestMs, latestID, ok := accA.LatestMessageTimeMs("oc_chat_1")
	if !ok || latestMs != 1700000003000 || latestID != "om_3" {
		t.Fatalf("LatestMessageTimeMs = (%d, %q, %v), want (1700000003000, om_3, true)", latestMs, latestID, ok)
	}

	// Recall & delete propagation.
	_ = accA.MarkMessageDeleted("om_2")
	afterRecall, _ := accA.LoadMessages("oc_chat_1", 10)
	if !afterRecall[1].Deleted {
		t.Fatalf("expected om_2 to be marked Deleted in SQLite")
	}
	_ = accA.DeleteMessage("om_1")
	afterDel, _ := accA.LoadMessages("oc_chat_1", 10)
	if len(afterDel) != 2 {
		t.Fatalf("expected 2 messages after DeleteMessage, got %d", len(afterDel))
	}

	// Account B must remain completely isolated.
	snapB, _ := accB.LoadChats()
	if len(snapB.Chats) != 0 {
		t.Fatalf("expected Account B to have 0 chats, got %d", len(snapB.Chats))
	}

	// Users & members cache in Account A.
	_ = accA.SaveChatMembers("oc_chat_1", 2, []models.ChatMemberItem{
		{MemberID: "ou_u1", Name: "Alice"},
		{MemberID: "ou_u2", Name: "Bob"},
	})
	members, total, syncedAt, ok := accA.LoadChatMembers("oc_chat_1")
	if !ok || total != 2 || len(members) != 2 || syncedAt.IsZero() {
		t.Fatalf("LoadChatMembers = (len=%d, total=%d, ok=%v), want 2", len(members), total, ok)
	}

	// Clearing Account A media/DB must not affect Account B media.
	_, err = accB.PutMedia("m_b:k1", models.MediaCategoryImage, "b.png", "image/png", []byte("png_data_b"), models.DefaultCacheConfig())
	if err != nil {
		t.Fatalf("PutMedia B failed: %v", err)
	}
	if err := mgr.ClearCategories("ou_account_a", []models.MediaCategory{models.MediaCategoryImage}, true); err != nil {
		t.Fatalf("ClearCategories A failed: %v", err)
	}
	if _, _, ok := accB.GetMedia("m_b:k1", models.MediaCategoryImage); !ok {
		t.Fatalf("expected Account B media to remain intact after clearing Account A")
	}
}

func TestStickerSeparateQuotaAndGeneralLRUEviction(t *testing.T) {
	root := t.TempDir()
	// General media limit = 1 MiB, Sticker limit = 2 MiB (stickers must NOT be evicted by general media overflow!)
	cfg := models.CacheConfig{
		MaxCacheSizeMB:         1,
		KeepMediaDays:          7,
		StickerMaxSizeMB:       2,
		StickerKeepDays:        365,
		StructuredCacheEnabled: true,
	}
	mgr, err := NewCacheManager(root, cfg)
	if err != nil {
		t.Fatalf("NewCacheManager failed: %v", err)
	}
	defer mgr.Close()

	ac, err := mgr.Account("ou_quota_test")
	if err != nil {
		t.Fatalf("Account failed: %v", err)
	}

	// Store 1.2 MiB of stickers first (under 2 MiB sticker cap, over 1 MiB general cap).
	stickerPayload := bytes.Repeat([]byte("S"), 600*1024)
	if _, err := ac.PutMedia("sticker:s1", models.MediaCategorySticker, "s1.png", "image/png", stickerPayload, cfg); err != nil {
		t.Fatalf("PutMedia sticker 1 failed: %v", err)
	}
	if _, err := ac.PutMedia("sticker:s2", models.MediaCategorySticker, "s2.png", "image/png", stickerPayload, cfg); err != nil {
		t.Fatalf("PutMedia sticker 2 failed: %v", err)
	}

	// Now overflow general media (2 x 700 KiB > 1 MiB cap).
	imgPayload := bytes.Repeat([]byte("I"), 700*1024)
	if _, err := ac.PutMedia("m1:img1", models.MediaCategoryImage, "a.png", "image/png", imgPayload, cfg); err != nil {
		t.Fatalf("PutMedia img1 failed: %v", err)
	}
	// Ensure second image has a newer timestamp so img1 is clearly the LRU victim.
	time.Sleep(1100 * time.Millisecond)
	if _, err := ac.PutMedia("m2:img2", models.MediaCategoryImage, "b.png", "image/png", imgPayload, cfg); err != nil {
		t.Fatalf("PutMedia img2 failed: %v", err)
	}

	// img1 should be evicted by general LRU; img2 should stay.
	if _, ok := ac.GetMediaPath("m1:img1", models.MediaCategoryImage); ok {
		t.Fatalf("expected older general image m1:img1 to be evicted under 1 MiB cap")
	}
	if _, ok := ac.GetMediaPath("m2:img2", models.MediaCategoryImage); !ok {
		t.Fatalf("expected newer general image m2:img2 to remain cached")
	}

	// Both stickers MUST still be intact because stickers have their own independent quota!
	if _, ok := ac.GetMediaPath("sticker:s1", models.MediaCategorySticker); !ok {
		t.Fatalf("expected sticker:s1 to survive general media eviction")
	}
	if _, ok := ac.GetMediaPath("sticker:s2", models.MediaCategorySticker); !ok {
		t.Fatalf("expected sticker:s2 to survive general media eviction")
	}

	// Test video file caching produces playable .mp4 path on disk.
	vidBytes := append([]byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2'}, bytes.Repeat([]byte("V"), 1024)...)
	vidPath, err := ac.PutMedia("m3:vid1", models.MediaCategoryVideo, "demo", "video/mp4", vidBytes, cfg)
	if err != nil {
		t.Fatalf("PutMedia video failed: %v", err)
	}
	if filepath.Ext(vidPath) != ".mp4" {
		t.Fatalf("expected cached video extension .mp4, got %q", filepath.Ext(vidPath))
	}
	if info, err := os.Stat(vidPath); err != nil || info.Size() != int64(len(vidBytes)) {
		t.Fatalf("expected cached video file on disk, err=%v", err)
	}
}
