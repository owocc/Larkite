package state

import (
	"context"
	"errors"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/nsgo-dev/nsgo/core"
)

// UpdatePollingConfig persists polling preferences and restarts the polling loop with the new interval.
func (s *AppState) UpdatePollingConfig(cfg models.PollingConfig) {
	cfg = cfg.Normalize()
	s.PollingConfig.Set(cfg)
	s.Store.SavePollingConfig(cfg)
	s.RestartPolling()
}

// StartPolling starts the adaptive background/foreground polling goroutine if enabled and logged in.
func (s *AppState) StartPolling() {
	if s == nil {
		return
	}
	s.pollMu.Lock()
	if s.pollCancel != nil {
		s.pollMu.Unlock()
		return
	}
	cfg := s.PollingConfig.Get().Normalize()
	if !cfg.Enabled || !s.IsLoggedIn() {
		s.pollMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.pollCancel = cancel
	s.pollMu.Unlock()

	go s.runPollLoop(ctx)
}

// StopPolling cancels any running polling goroutine.
func (s *AppState) StopPolling() {
	if s == nil {
		return
	}
	s.pollMu.Lock()
	cancel := s.pollCancel
	s.pollCancel = nil
	s.pollConsecErrors = 0
	s.pollMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// RestartPolling stops and restarts the polling loop to apply updated account or interval settings.
func (s *AppState) RestartPolling() {
	s.StopPolling()
	s.StartPolling()
}

// PollNow triggers an immediate incremental sync cycle outside the regular timer.
func (s *AppState) PollNow() {
	if s == nil || !s.IsLoggedIn() {
		return
	}
	go s.executePollCycle(context.Background(), true)
}

func (s *AppState) currentPollDelay() time.Duration {
	cfg := s.PollingConfig.Get().Normalize()
	base := cfg.ActiveInterval()
	if s.isAppInBackground() {
		base = cfg.BackgroundInterval()
	}

	s.pollMu.Lock()
	errs := s.pollConsecErrors
	s.pollMu.Unlock()

	if errs > 0 {
		mult := 1 << min(errs, 3) // 2x, 4x, 8x capped at 5x below
		if mult > 5 {
			mult = 5
		}
		base = min(base*time.Duration(mult), 5*time.Minute)
	}
	return base
}

func (s *AppState) isAppInBackground() bool {
	if s == nil || s.RootScope == nil {
		return false
	}
	env := s.RootScope.Env()
	return env.Minimized() || env.Lifecycle() == core.LifecycleBackground
}

func (s *AppState) runPollLoop(ctx context.Context) {
	for {
		delay := s.currentPollDelay()
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		s.executePollCycle(ctx, false)
	}
}

func (s *AppState) executePollCycle(ctx context.Context, forceChatList bool) {
	if ctx.Err() != nil {
		return
	}
	s.pollMu.Lock()
	if s.pollInFlight {
		s.pollMu.Unlock()
		return
	}
	s.pollInFlight = true
	s.pollMu.Unlock()

	defer func() {
		s.pollMu.Lock()
		s.pollInFlight = false
		s.pollMu.Unlock()
	}()

	// Snapshot reactive state safely on the UI thread before performing network I/O.
	type pollSnapshot struct {
		token         string
		accountID     string
		currentUserID string
		includeP2P    bool
		selectedChat  *models.ChatItem
		chats         []models.ChatItem
		lastMessages  map[string]models.MessageItem
		cfg           models.PollingConfig
		appActive     bool
	}
	snapCh := make(chan pollSnapshot, 1)
	s.RootScope.Post(func() {
		sess := s.Session.Get()
		var snap pollSnapshot
		if sess != nil && sess.AccessToken != "" {
			snap.token = sess.AccessToken
			snap.includeP2P = sess.TokenType != models.TokenTypeTenantAccess
			if sess.User != nil {
				snap.currentUserID = sess.User.OpenID
			}
		}
		snap.accountID = s.ActiveAccountID.Get()
		if sel := s.SelectedChat.Get(); sel != nil {
			cp := *sel
			snap.selectedChat = &cp
		}
		snap.chats = append([]models.ChatItem(nil), s.Chats.Get()...)
		lm := s.LastMessages.Get()
		snap.lastMessages = make(map[string]models.MessageItem, len(lm))
		for k, v := range lm {
			snap.lastMessages[k] = v
		}
		snap.cfg = s.PollingConfig.Get().Normalize()
		snap.appActive = !s.isAppInBackground()
		s.IsPolling.Set(true)
		snapCh <- snap
	})

	var snap pollSnapshot
	select {
	case <-ctx.Done():
		return
	case snap = <-snapCh:
	}

	if snap.token == "" || snap.accountID == "" {
		s.RootScope.Post(func() { s.IsPolling.Set(false) })
		return
	}

	var ac *services.AccountCache
	if s.Cache != nil {
		ac, _ = s.Cache.Account(snap.accountID)
	}

	var pollErr error

	// 1. Incremental sync for the currently selected chat.
	if snap.selectedChat != nil && snap.selectedChat.ChatID != "" {
		if err := s.pollChatIncremental(ctx, ac, snap.token, snap.accountID, snap.currentUserID, *snap.selectedChat, true, snap.appActive); err != nil {
			pollErr = err
		}
	}

	// 2. Periodically refresh top chats (lightweight: 1 request, reuses SQLite hydrated metadata)
	// and check top inactive chats for new messages + notifications.
	s.pollMu.Lock()
	needChatList := forceChatList || time.Since(s.lastChatListPoll) >= snap.cfg.ChatListInterval()
	s.pollMu.Unlock()

	if needChatList && ctx.Err() == nil {
		if err := s.pollChatListAndInactive(ctx, ac, snap.token, snap.accountID, snap.currentUserID, snap.includeP2P, snap.selectedChat, snap.chats, snap.cfg, snap.appActive); err != nil {
			if pollErr == nil {
				pollErr = err
			}
		} else {
			s.pollMu.Lock()
			s.lastChatListPoll = time.Now()
			s.pollMu.Unlock()
		}
	}

	if errors.Is(pollErr, services.ErrUnauthorized) {
		if refreshErr := s.RefreshActiveToken(ctx); refreshErr == nil {
			pollErr = nil
		}
	}

	s.pollMu.Lock()
	if pollErr != nil {
		s.pollConsecErrors++
	} else {
		s.pollConsecErrors = 0
		s.pollBaselineReady = true
	}
	s.pollMu.Unlock()

	s.RootScope.Post(func() {
		s.IsPolling.Set(false)
		if pollErr != nil {
			s.PollError.Set(pollErr.Error())
			if errors.Is(pollErr, services.ErrUnauthorized) {
				s.StopPolling()
			}
		} else {
			s.PollError.Set("")
			s.LastPollAt.Set(time.Now())
		}
	})
}

func (s *AppState) pollChatIncremental(
	ctx context.Context,
	ac *services.AccountCache,
	token, accountID, currentUserID string,
	chat models.ChatItem,
	isSelectedChat, appActive bool,
) error {
	targetChatID := chat.ChatID
	if targetChatID == "" || strings.HasPrefix(targetChatID, "ou_") {
		return nil
	}

	var startTimeSec int64
	var knownLatestID string
	var knownLatestMs int64
	pageSize := 15
	if ac != nil {
		if latestMs, latestID, ok := ac.LatestMessageTimeMs(targetChatID); ok && latestMs > 0 {
			knownLatestMs = latestMs
			knownLatestID = latestID
			startTimeSec = max(1, (latestMs/1000)-2)
		} else if !isSelectedChat {
			// For an uncached inactive chat, fetch just the latest 1 message to establish a lightweight baseline.
			pageSize = 1
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	data, err := s.Client.FetchChatMessagesInRange(reqCtx, token, targetChatID, "ByCreateTimeDesc", "", pageSize, startTimeSec, 0)
	if err != nil {
		return err
	}
	if len(data.Items) == 0 {
		return nil
	}

	fetched := append([]models.MessageItem(nil), data.Items...)
	sort.Slice(fetched, func(i, j int) bool {
		return fetched[i].CreatedAt().Before(fetched[j].CreatedAt())
	})

	// Determine truly new incoming messages (strictly newer than knownLatestMs or unseen ID).
	var newIncoming []models.MessageItem
	for _, m := range fetched {
		if m.MessageID == "" || m.MessageID == knownLatestID {
			continue
		}
		ms := parseCreateTimeMs(m.CreateTime)
		if knownLatestMs > 0 && ms < knownLatestMs {
			continue
		}
		if ac != nil && knownLatestMs > 0 && ms == knownLatestMs {
			continue
		}
		newIncoming = append(newIncoming, m)
	}

	if ac != nil {
		_ = ac.UpsertMessages(targetChatID, fetched)
	}

	latest := fetched[len(fetched)-1]
	s.pollMu.Lock()
	baselineReady := s.pollBaselineReady
	s.pollMu.Unlock()

	// Only notify when we already had a baseline (prevents flooding historical messages on first launch).
	allowNotify := baselineReady && (knownLatestMs > 0)

	s.RootScope.Post(func() {
		if s.ActiveAccountID.Get() != accountID {
			return
		}
		// Update sender name index from fetched messages.
		s.mergeSenderNames(fetched)

		// Update LastMessages preview map.
		lm := cloneLastMessages(s.LastMessages.Get())
		prevLast, hadPrev := lm[targetChatID]
		if !hadPrev || parseCreateTimeMs(latest.CreateTime) >= parseCreateTimeMs(prevLast.CreateTime) {
			lm[targetChatID] = latest
			s.LastMessages.Set(lm)
		}

		// Always keep per-account in-memory message cache warm for polled chats.
		cachedMerged := s.mergeAccountMessagesCache(accountID, targetChatID, fetched)

		// Merge into active message view if still viewing this chat.
		sel := s.SelectedChat.Get()
		currentlySelected := sel != nil && sel.ChatID == targetChatID
		if currentlySelected {
			existing := s.Messages.Get()
			merged, changed := mergeMessagesByID(existing, fetched)
			if changed {
				s.Messages.Set(merged)
				s.Store.SaveChatMessagesCache(accountID, targetChatID, merged)
			}
		} else if len(cachedMerged) > 0 {
			s.Store.SaveChatMessagesCache(accountID, targetChatID, cachedMerged)
		}

		// Dispatch unread counts & OS notifications for genuinely new non-self messages.
		if !allowNotify || len(newIncoming) == 0 {
			return
		}
		unreadAdded := 0
		for _, m := range newIncoming {
			if m.Deleted || m.MsgType == "system" {
				continue
			}
			senderID := ""
			if m.Sender != nil {
				senderID = m.Sender.ID
			}
			if currentUserID != "" && senderID == currentUserID {
				continue
			}
			if !s.markNotificationOnce(m.MessageID) {
				continue
			}
			if !currentlySelected || !appActive {
				unreadAdded++
			}
			senderName := ""
			if m.Sender != nil && m.Sender.SenderName != "" {
				senderName = m.Sender.SenderName
			} else if senderID != "" {
				senderName = s.ResolveSenderName(senderID)
			}
			chatName := chat.DisplayName(s.currentUserName(), currentUserID)
			ev := services.NotificationEvent{
				ChatID:       targetChatID,
				ChatName:     chatName,
				IsP2P:        chat.IsP2P(),
				MessageID:    m.MessageID,
				SenderName:   senderName,
				BodyPreview:  m.ParseContent(),
				MentionsSelf: messageMentionsUser(m, currentUserID),
				IsActiveChat: currentlySelected,
				AppActive:    appActive,
			}
			s.Notifier.SendMessageNotification(s.NotificationConfig.Get(), ev, nil)
		}
		if unreadAdded > 0 {
			nextUnread := make(map[string]int, len(s.UnreadCounts.Get())+1)
			for k, v := range s.UnreadCounts.Get() {
				nextUnread[k] = v
			}
			nextUnread[targetChatID] += unreadAdded
			s.UnreadCounts.Set(nextUnread)
			s.syncAppBadge()
		}
	})
	return nil
}

func (s *AppState) pollChatListAndInactive(
	ctx context.Context,
	ac *services.AccountCache,
	token, accountID, currentUserID string,
	includeP2P bool,
	selectedChat *models.ChatItem,
	prevChats []models.ChatItem,
	cfg models.PollingConfig,
	appActive bool,
) error {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	data, err := s.Client.FetchChatList(reqCtx, token, "ByActiveTimeDesc", "", 20, includeP2P)
	if err != nil {
		return err
	}
	if len(data.Items) == 0 {
		return nil
	}

	var cachedSnap services.CachedChatSnapshot
	if ac != nil {
		cachedSnap, _ = ac.LoadChats()
	}

	prevRank := make(map[string]int, len(prevChats))
	for i, c := range prevChats {
		prevRank[c.ChatID] = i
	}

	// Merge fresh chat list items with already-hydrated SQLite metadata (0 extra N+1 calls for known chats!).
	hydrated := make([]models.ChatItem, len(data.Items))
	newlyHydrated := make(map[string]bool)
	var uncachedPeerIDs []string

	for i, item := range data.Items {
		if existing, ok := cachedSnap.ByID[item.ChatID]; ok {
			merged := existing
			if item.Name != "" {
				merged.Name = item.Name
			}
			if item.Avatar != "" {
				merged.Avatar = item.Avatar
			}
			if item.Description != "" {
				merged.Description = item.Description
			}
			merged.External = item.External
			hydrated[i] = merged
			continue
		}
		// Brand-new chat not yet in SQLite: hydrate once.
		c := item
		if info, iErr := s.Client.FetchChatInfo(reqCtx, token, item.ChatID); iErr == nil && info != nil {
			c = *info
			if c.ChatID == "" {
				c.ChatID = item.ChatID
			}
			newlyHydrated[c.ChatID] = true
		}
		if c.IsP2P() {
			tid := c.P2PTargetID
			if tid == "" && c.OwnerID != "" && c.OwnerID != currentUserID {
				tid = c.OwnerID
			}
			if tid != "" {
				uncachedPeerIDs = append(uncachedPeerIDs, tid)
			}
		}
		hydrated[i] = c
	}

	if includeP2P && len(uncachedPeerIDs) > 0 {
		if users, uErr := s.Client.FetchUsersBasicBatch(reqCtx, token, uncachedPeerIDs); uErr == nil && len(users) > 0 {
			if ac != nil {
				_ = ac.UpsertUsers(users)
			}
			for i := range hydrated {
				if !hydrated[i].IsP2P() {
					continue
				}
				tid := hydrated[i].P2PTargetID
				if tid == "" && hydrated[i].OwnerID != "" && hydrated[i].OwnerID != currentUserID {
					tid = hydrated[i].OwnerID
				}
				if u, ok := users[tid]; ok {
					if dn := u.DisplayName(); dn != "" {
						hydrated[i].Name = dn
					}
					if hydrated[i].Avatar == "" {
						if av := u.BestAvatarURL(); av != "" {
							hydrated[i].Avatar = av
						}
					}
				}
			}
		}
	}

	if ac != nil {
		_ = ac.UpsertChats(hydrated, newlyHydrated)
		_ = ac.SetSyncMeta("chats_synced_at", strconv.FormatInt(time.Now().Unix(), 10))
	}

	// Update UI chat ordering while keeping any loaded pagination tail chats.
	s.RootScope.Post(func() {
		if s.ActiveAccountID.Get() != accountID {
			return
		}
		existing := s.Chats.Get()
		seen := make(map[string]bool, len(hydrated))
		merged := make([]models.ChatItem, 0, len(existing)+len(hydrated))
		for _, c := range hydrated {
			seen[c.ChatID] = true
			merged = append(merged, c)
		}
		for _, old := range existing {
			if old.ChatID != "" && !seen[old.ChatID] {
				merged = append(merged, old)
			}
		}
		s.Chats.Set(merged)
	})

	// Pick top non-selected chats to check for new messages (prioritizing chats that jumped up in rank).
	limit := cfg.CheckTopInactiveChats
	if limit <= 0 {
		return nil
	}
	selectedID := ""
	if selectedChat != nil {
		selectedID = selectedChat.ChatID
	}

	var promoted, others []models.ChatItem
	for i, c := range hydrated {
		if c.ChatID == "" || c.ChatID == selectedID {
			continue
		}
		if oldIdx, ok := prevRank[c.ChatID]; !ok || i < oldIdx {
			promoted = append(promoted, c)
		} else {
			others = append(others, c)
		}
	}
	candidates := append(promoted, others...)
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	for _, c := range candidates {
		if ctx.Err() != nil {
			break
		}
		if err := s.pollChatIncremental(ctx, ac, token, accountID, currentUserID, c, false, appActive); err != nil {
			log.Printf("[Larkite][Poll] incremental poll chat=%s failed: %v", c.ChatID, err)
		}
	}
	return nil
}

func (s *AppState) markNotificationOnce(messageID string) bool {
	if messageID == "" {
		return false
	}
	s.seenNotifiedMu.Lock()
	defer s.seenNotifiedMu.Unlock()
	if s.seenNotifiedIDs == nil {
		s.seenNotifiedIDs = make(map[string]struct{})
	}
	if _, exists := s.seenNotifiedIDs[messageID]; exists {
		return false
	}
	// Bound memory to prevent unbounded growth in long-running sessions.
	if len(s.seenNotifiedIDs) > 2000 {
		s.seenNotifiedIDs = make(map[string]struct{})
	}
	s.seenNotifiedIDs[messageID] = struct{}{}
	return true
}

func (s *AppState) currentUserName() string {
	if sess := s.Session.Get(); sess != nil && sess.User != nil {
		return sess.User.DisplayName()
	}
	return "飞书用户"
}

func (s *AppState) mergeSenderNames(msgs []models.MessageItem) {
	if len(msgs) == 0 {
		return
	}
	curr := s.MemberNameIndex.Get()
	var idx map[string]string
	for _, m := range msgs {
		if m.Sender != nil && m.Sender.ID != "" && m.Sender.SenderName != "" {
			if curr[m.Sender.ID] != m.Sender.SenderName {
				if idx == nil {
					idx = make(map[string]string, len(curr)+len(msgs))
					for k, v := range curr {
						idx[k] = v
					}
				}
				idx[m.Sender.ID] = m.Sender.SenderName
			}
		}
	}
	if idx != nil {
		s.MemberNameIndex.Set(idx)
	}
}

func cloneLastMessages(src map[string]models.MessageItem) map[string]models.MessageItem {
	dst := make(map[string]models.MessageItem, len(src)+1)
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func mergeMessagesByID(existing, incoming []models.MessageItem) ([]models.MessageItem, bool) {
	if len(incoming) == 0 {
		return existing, false
	}
	byID := make(map[string]models.MessageItem, len(existing)+len(incoming))
	for _, m := range existing {
		if m.MessageID != "" {
			byID[m.MessageID] = m
		}
	}
	changed := false
	for _, m := range incoming {
		if m.MessageID == "" {
			continue
		}
		prev, ok := byID[m.MessageID]
		if !ok || prev.Deleted != m.Deleted || prev.Updated != m.Updated || prev.UpdateTime != m.UpdateTime {
			changed = true
		}
		byID[m.MessageID] = m
	}
	if !changed {
		return existing, false
	}
	merged := make([]models.MessageItem, 0, len(byID))
	for _, m := range byID {
		merged = append(merged, m)
	}
	sort.Slice(merged, func(i, j int) bool {
		ti, tj := parseCreateTimeMs(merged[i].CreateTime), parseCreateTimeMs(merged[j].CreateTime)
		if ti != tj {
			return ti < tj
		}
		return merged[i].MessageID < merged[j].MessageID
	})
	return merged, true
}

func parseCreateTimeMs(raw string) int64 {
	ms, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || ms < 0 {
		return 0
	}
	return ms
}

func messageMentionsUser(m models.MessageItem, currentUserID string) bool {
	if len(m.Mentions) == 0 {
		return false
	}
	for _, mention := range m.Mentions {
		if mention.ID == "all" || mention.Key == "@_all" {
			return true
		}
		if currentUserID != "" && mention.ID == currentUserID {
			return true
		}
	}
	return false
}
