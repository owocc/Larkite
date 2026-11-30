package services

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestExtractFirstURL(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://github.com/telegramdesktop/tdesktop", "https://github.com/telegramdesktop/tdesktop"},
		{"看看这个 https://core.telegram.org/widgets/share。", "https://core.telegram.org/widgets/share。"},
		{"check (https://example.com/a(b))!", "https://example.com/a(b)"},
		{"just plain text", ""},
		{"ftp://example.com/file", ""},
	}
	for _, tc := range cases {
		if got := ExtractFirstURL(tc.in); got != tc.want {
			t.Errorf("ExtractFirstURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseHTMLMeta(t *testing.T) {
	raw := `<!doctype html>
<html>
<head>
  <title>Fallback Title</title>
  <meta property="og:site_name" content="GitHub">
  <meta property="og:title" content="GitHub - telegramdesktop/tdesktop: Telegram Desktop messaging app">
  <meta property="og:description" content="Telegram Desktop messaging app.">
  <meta property="og:image" content="/assets/preview.png">
</head>
<body><p>hello</p></body>
</html>`
	p := ParseHTMLMeta("https://github.com/telegramdesktop/tdesktop", []byte(raw))
	if p == nil {
		t.Fatalf("expected non-nil LinkPreview")
	}
	if p.SiteName != "GitHub" {
		t.Errorf("SiteName = %q, want GitHub", p.SiteName)
	}
	if p.Title != "GitHub - telegramdesktop/tdesktop: Telegram Desktop messaging app" {
		t.Errorf("Title = %q", p.Title)
	}
	if p.Description != "Telegram Desktop messaging app." {
		t.Errorf("Description = %q", p.Description)
	}
	if p.ImageURL != "https://github.com/assets/preview.png" {
		t.Errorf("ImageURL = %q, want resolved absolute URL", p.ImageURL)
	}
}

func TestFetchLinkPreview(t *testing.T) {
	imgBytes := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head>
				<meta property="og:title" content="Sharing Button">
				<meta name="description" content="A Telegram Sharing Button">
				<meta property="og:image" content="/thumb.png">
			</head></html>`))
		case "/thumb.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imgBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewFeishuClient()
	p, err := client.FetchLinkPreview(context.Background(), srv.URL+"/page")
	if err != nil {
		t.Fatalf("FetchLinkPreview failed: %v", err)
	}
	if p.Title != "Sharing Button" || p.Description != "A Telegram Sharing Button" {
		t.Fatalf("unexpected metadata: %+v", p)
	}
	if len(p.ImageData) != len(imgBytes) {
		t.Fatalf("expected %d image bytes, got %d", len(imgBytes), len(p.ImageData))
	}
}

func TestLinkPreviewStoreSQLite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "link_previews.db")
	store, err := OpenLinkPreviewStore(dbPath)
	if err != nil {
		t.Fatalf("OpenLinkPreviewStore failed: %v", err)
	}
	defer store.Close()

	if _, ok := store.Get("https://example.com"); ok {
		t.Fatalf("expected cache miss for unstored URL")
	}

	in := &LinkPreview{
		URL:         "https://github.com/telegramdesktop/tdesktop",
		SiteName:    "GitHub",
		Title:       "Telegram Desktop",
		Description: "Telegram Desktop messaging app",
		ImageURL:    "https://github.com/og.png",
		ImageData:   []byte{0x89, 0x50, 0x4e, 0x47},
	}
	if err := store.Put(in); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	got, ok := store.Get(in.URL)
	if !ok || got == nil {
		t.Fatalf("expected cache hit after Put")
	}
	if got.SiteName != in.SiteName || got.Title != in.Title || got.Description != in.Description || got.ImageURL != in.ImageURL {
		t.Fatalf("unexpected cached metadata: %+v", got)
	}
	if !bytes.Equal(got.ImageData, in.ImageData) {
		t.Fatalf("image bytes mismatch: got %x, want %x", got.ImageData, in.ImageData)
	}
}
