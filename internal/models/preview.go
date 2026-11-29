package models

import (
	"path/filepath"
	"strings"
)

// PreviewKind identifies the type of content shown in the full-window media preview.
type PreviewKind uint8

const (
	PreviewKindImage PreviewKind = iota
	PreviewKindVideo
	PreviewKindText
	PreviewKindUnsupported
)

// MediaPreview holds the active item and loading state for the in-app media preview overlay.
type MediaPreview struct {
	Kind         PreviewKind
	MessageID    string
	FileKey      string
	FileName     string
	ResourceType string
	Data         []byte
	LocalPath    string
	TextContent  string
	Loading      bool
	Error        string
}

// ClassifyPreviewKind determines how a file should be previewed based on its filename extension.
func ClassifyPreviewKind(fileName string) PreviewKind {
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(fileName)))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico":
		return PreviewKindImage
	case ".mp4", ".mov", ".m4v", ".webm", ".mkv", ".avi":
		return PreviewKindVideo
	case ".txt", ".md", ".markdown", ".json", ".yaml", ".yml", ".xml", ".csv", ".log",
		".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".sh", ".toml", ".ini", ".conf", ".html", ".css":
		return PreviewKindText
	default:
		return PreviewKindUnsupported
	}
}
