//go:build !js && !wasm

package services

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const linkPreviewCacheTTL = 7 * 24 * time.Hour

// LinkPreviewStore persists fetched webpage SEO metadata and thumbnails in SQLite.
type LinkPreviewStore struct {
	db   *sql.DB
	path string
}

// OpenDefaultLinkPreviewStore opens the SQLite link preview cache in the user's cache directory.
func OpenDefaultLinkPreviewStore() (*LinkPreviewStore, error) {
	baseDir, err := os.UserCacheDir()
	if err != nil || baseDir == "" {
		baseDir = os.TempDir()
	}
	dir := filepath.Join(baseDir, "Larkite")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return OpenLinkPreviewStore(filepath.Join(dir, "link_previews.db"))
}

// OpenLinkPreviewStore opens (or creates) a SQLite link preview cache at dbPath.
func OpenLinkPreviewStore(dbPath string) (*LinkPreviewStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`
		PRAGMA journal_mode=WAL;
		CREATE TABLE IF NOT EXISTS link_previews (
			url TEXT PRIMARY KEY,
			site_name TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			image_url TEXT NOT NULL DEFAULT '',
			image_data BLOB,
			updated_at INTEGER NOT NULL
		);
	`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &LinkPreviewStore{db: db, path: dbPath}, nil
}

// FilePath returns the SQLite database file path on disk.
func (s *LinkPreviewStore) FilePath() string {
	if s == nil {
		return ""
	}
	return s.path
}

// Clear removes all cached link preview entries and compacts the database.
func (s *LinkPreviewStore) Clear() error {
	if s == nil || s.db == nil {
		return nil
	}
	if _, err := s.db.Exec(`DELETE FROM link_previews`); err != nil {
		return err
	}
	_, _ = s.db.Exec(`VACUUM`)
	return nil
}

// Close closes the underlying SQLite database.
func (s *LinkPreviewStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Get returns a cached LinkPreview for rawURL if present and not expired.
func (s *LinkPreviewStore) Get(rawURL string) (*LinkPreview, bool) {
	if s == nil || s.db == nil || rawURL == "" {
		return nil, false
	}
	var (
		p         LinkPreview
		updatedAt int64
	)
	err := s.db.QueryRow(
		`SELECT url, site_name, title, description, image_url, image_data, updated_at FROM link_previews WHERE url = ?`,
		rawURL,
	).Scan(&p.URL, &p.SiteName, &p.Title, &p.Description, &p.ImageURL, &p.ImageData, &updatedAt)
	if err != nil {
		return nil, false
	}
	if time.Since(time.Unix(updatedAt, 0)) > linkPreviewCacheTTL {
		return nil, false
	}
	return &p, true
}

// Put inserts or updates a LinkPreview in SQLite.
func (s *LinkPreviewStore) Put(p *LinkPreview) error {
	if s == nil || s.db == nil || p == nil || p.URL == "" {
		return nil
	}
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO link_previews (url, site_name, title, description, image_url, image_data, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.URL, p.SiteName, p.Title, p.Description, p.ImageURL, p.ImageData, time.Now().Unix(),
	)
	return err
}
