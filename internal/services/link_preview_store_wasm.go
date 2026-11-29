//go:build js || wasm

package services

import (
	"sync"
	"time"
)

const linkPreviewCacheTTL = 7 * 24 * time.Hour

type cachedLinkPreview struct {
	preview   LinkPreview
	updatedAt time.Time
}

// LinkPreviewStore caches fetched webpage SEO metadata and thumbnails in memory on Web/Wasm targets.
type LinkPreviewStore struct {
	mu    sync.RWMutex
	items map[string]cachedLinkPreview
}

// OpenDefaultLinkPreviewStore opens an in-memory link preview cache on Web/Wasm targets.
func OpenDefaultLinkPreviewStore() (*LinkPreviewStore, error) {
	return &LinkPreviewStore{
		items: make(map[string]cachedLinkPreview),
	}, nil
}

// OpenLinkPreviewStore opens an in-memory link preview cache on Web/Wasm targets.
func OpenLinkPreviewStore(_ string) (*LinkPreviewStore, error) {
	return OpenDefaultLinkPreviewStore()
}

// Close clears the in-memory link preview cache.
func (s *LinkPreviewStore) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.items = nil
	s.mu.Unlock()
	return nil
}

// FilePath returns empty string on Web/Wasm targets.
func (s *LinkPreviewStore) FilePath() string { return "" }

// Clear removes all cached link preview entries in memory.
func (s *LinkPreviewStore) Clear() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	s.items = make(map[string]cachedLinkPreview)
	s.mu.Unlock()
	return nil
}

// Get returns a cached LinkPreview for rawURL if present and not expired.
func (s *LinkPreviewStore) Get(rawURL string) (*LinkPreview, bool) {
	if s == nil || rawURL == "" {
		return nil, false
	}
	s.mu.RLock()
	entry, ok := s.items[rawURL]
	s.mu.RUnlock()
	if !ok || time.Since(entry.updatedAt) > linkPreviewCacheTTL {
		return nil, false
	}
	p := entry.preview
	if len(entry.preview.ImageData) > 0 {
		p.ImageData = append([]byte(nil), entry.preview.ImageData...)
	}
	return &p, true
}

// Put inserts or updates a LinkPreview in the in-memory cache.
func (s *LinkPreviewStore) Put(p *LinkPreview) error {
	if s == nil || p == nil || p.URL == "" {
		return nil
	}
	copied := *p
	if len(p.ImageData) > 0 {
		copied.ImageData = append([]byte(nil), p.ImageData...)
	}
	s.mu.Lock()
	if s.items == nil {
		s.items = make(map[string]cachedLinkPreview)
	}
	s.items[p.URL] = cachedLinkPreview{
		preview:   copied,
		updatedAt: time.Now(),
	}
	s.mu.Unlock()
	return nil
}
