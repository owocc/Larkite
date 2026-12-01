package state

import "github.com/larkite/larkite/internal/models"

const maxInMemoryChatMessages = 200

func trimChatMessagesTail(msgs []models.MessageItem, limit int) []models.MessageItem {
	if limit <= 0 || len(msgs) <= limit {
		return append([]models.MessageItem(nil), msgs...)
	}
	return append([]models.MessageItem(nil), msgs[len(msgs)-limit:]...)
}

func (s *AppState) getAccountMessagesCache(accountID, chatID string) []models.MessageItem {
	if s == nil || accountID == "" || chatID == "" {
		return nil
	}
	s.msgCacheMu.RLock()
	defer s.msgCacheMu.RUnlock()
	byChat := s.msgCache[accountID]
	if len(byChat) == 0 {
		return nil
	}
	msgs := byChat[chatID]
	if len(msgs) == 0 {
		return nil
	}
	return append([]models.MessageItem(nil), msgs...)
}

func (s *AppState) setAccountMessagesCache(accountID, chatID string, msgs []models.MessageItem) {
	if s == nil || accountID == "" || chatID == "" {
		return
	}
	s.msgCacheMu.Lock()
	defer s.msgCacheMu.Unlock()
	if s.msgCache == nil {
		s.msgCache = make(map[string]map[string][]models.MessageItem)
	}
	byChat := s.msgCache[accountID]
	if byChat == nil {
		byChat = make(map[string][]models.MessageItem)
		s.msgCache[accountID] = byChat
	}
	if len(msgs) == 0 {
		delete(byChat, chatID)
		return
	}
	byChat[chatID] = trimChatMessagesTail(msgs, maxInMemoryChatMessages)
}

func (s *AppState) mergeAccountMessagesCache(accountID, chatID string, incoming []models.MessageItem) []models.MessageItem {
	if s == nil || accountID == "" || chatID == "" {
		return nil
	}
	s.msgCacheMu.Lock()
	defer s.msgCacheMu.Unlock()
	if s.msgCache == nil {
		s.msgCache = make(map[string]map[string][]models.MessageItem)
	}
	byChat := s.msgCache[accountID]
	if byChat == nil {
		byChat = make(map[string][]models.MessageItem)
		s.msgCache[accountID] = byChat
	}
	merged, _ := mergeMessagesByID(byChat[chatID], incoming)
	if len(merged) == 0 {
		delete(byChat, chatID)
		return nil
	}
	trimmed := trimChatMessagesTail(merged, maxInMemoryChatMessages)
	byChat[chatID] = trimmed
	return append([]models.MessageItem(nil), trimmed...)
}

func (s *AppState) markAccountMessageDeleted(accountID, messageID string) {
	if s == nil || accountID == "" || messageID == "" {
		return
	}
	s.msgCacheMu.Lock()
	defer s.msgCacheMu.Unlock()
	byChat := s.msgCache[accountID]
	for chatID, msgs := range byChat {
		for i := range msgs {
			if msgs[i].MessageID == messageID {
				msgs[i].Deleted = true
				byChat[chatID] = msgs
				return
			}
		}
	}
}

func (s *AppState) removeAccountMessage(accountID, messageID string) {
	if s == nil || accountID == "" || messageID == "" {
		return
	}
	s.msgCacheMu.Lock()
	defer s.msgCacheMu.Unlock()
	byChat := s.msgCache[accountID]
	for chatID, msgs := range byChat {
		for i := range msgs {
			if msgs[i].MessageID == messageID {
				filtered := make([]models.MessageItem, 0, len(msgs)-1)
				filtered = append(filtered, msgs[:i]...)
				filtered = append(filtered, msgs[i+1:]...)
				if len(filtered) == 0 {
					delete(byChat, chatID)
				} else {
					byChat[chatID] = filtered
				}
				return
			}
		}
	}
}

func (s *AppState) clearAccountMessagesCache(accountID string) {
	if s == nil {
		return
	}
	s.msgCacheMu.Lock()
	defer s.msgCacheMu.Unlock()
	if accountID == "" {
		s.msgCache = make(map[string]map[string][]models.MessageItem)
		return
	}
	delete(s.msgCache, accountID)
}

func (s *AppState) isActiveMessageRequest(accountID, chatID, targetChatID string, reset bool, loadSeq uint64) bool {
	if s.ActiveAccountID.Get() != accountID {
		return false
	}
	sel := s.SelectedChat.Get()
	if sel == nil {
		return false
	}
	if sel.ChatID != chatID && (targetChatID == "" || sel.ChatID != targetChatID) {
		return false
	}
	if reset && loadSeq != 0 && s.messageLoadSeq.Load() != loadSeq {
		return false
	}
	return true
}
