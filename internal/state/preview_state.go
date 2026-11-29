package state

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

const maxTextPreviewBytes = 512 * 1024

// CloseMediaPreview dismisses the full-window media preview overlay.
func (s *AppState) CloseMediaPreview() {
	if s == nil || s.ActiveMediaPreview == nil {
		return
	}
	s.ActiveMediaPreview.Set(nil)
}

// OpenImagePreview opens the full-window preview for an image message or image attachment.
func (s *AppState) OpenImagePreview(messageID, imageKey, fileName string) {
	if s == nil || messageID == "" || imageKey == "" {
		return
	}
	if fileName == "" {
		fileName = strings.TrimSpace(imageKey) + ".png"
	}
	if data, _, _ := s.GetCachedResource(messageID, imageKey); len(data) > 0 {
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindImage,
			MessageID:    messageID,
			FileKey:      imageKey,
			FileName:     fileName,
			ResourceType: "image",
			Data:         data,
		})
		return
	}

	s.ActiveMediaPreview.Set(&models.MediaPreview{
		Kind:         models.PreviewKindImage,
		MessageID:    messageID,
		FileKey:      imageKey,
		FileName:     fileName,
		ResourceType: "image",
		Loading:      true,
	})
	s.FetchMessageResource(messageID, imageKey, "image", func(data []byte, err error) {
		cur := s.ActiveMediaPreview.Get()
		if cur == nil || cur.MessageID != messageID || cur.FileKey != imageKey {
			return
		}
		if err != nil {
			s.ActiveMediaPreview.Set(&models.MediaPreview{
				Kind:         models.PreviewKindImage,
				MessageID:    messageID,
				FileKey:      imageKey,
				FileName:     fileName,
				ResourceType: "image",
				Error:        err.Error(),
			})
			return
		}
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindImage,
			MessageID:    messageID,
			FileKey:      imageKey,
			FileName:     fileName,
			ResourceType: "image",
			Data:         data,
		})
	})
}

// OpenVideoPreview opens the full-window preview for a video, downloading it to the account cache first if needed.
func (s *AppState) OpenVideoPreview(messageID, fileKey, fileName string) {
	if s == nil || messageID == "" || fileKey == "" {
		return
	}
	if fileName == "" {
		fileName = "视频文件.mp4"
	}
	if localPath := s.GetCachedVideoPath(messageID, fileKey); localPath != "" {
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindVideo,
			MessageID:    messageID,
			FileKey:      fileKey,
			FileName:     fileName,
			ResourceType: "file",
			LocalPath:    localPath,
		})
		return
	}

	s.ActiveMediaPreview.Set(&models.MediaPreview{
		Kind:         models.PreviewKindVideo,
		MessageID:    messageID,
		FileKey:      fileKey,
		FileName:     fileName,
		ResourceType: "file",
		Loading:      true,
	})
	s.EnsureVideoCached(messageID, fileKey, fileName, func(localPath string, err error) {
		cur := s.ActiveMediaPreview.Get()
		if cur == nil || cur.MessageID != messageID || cur.FileKey != fileKey {
			return
		}
		if err != nil {
			s.ActiveMediaPreview.Set(&models.MediaPreview{
				Kind:         models.PreviewKindVideo,
				MessageID:    messageID,
				FileKey:      fileKey,
				FileName:     fileName,
				ResourceType: "file",
				Error:        err.Error(),
			})
			return
		}
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindVideo,
			MessageID:    messageID,
			FileKey:      fileKey,
			FileName:     fileName,
			ResourceType: "file",
			LocalPath:    localPath,
		})
	})
}

// OpenFilePreview opens the full-window preview for an arbitrary file attachment:
// images, videos, and plain text files preview directly in-app; unsupported formats present a download button.
func (s *AppState) OpenFilePreview(messageID, fileKey, fileName string) {
	if s == nil || messageID == "" || fileKey == "" {
		return
	}
	kind := models.ClassifyPreviewKind(fileName)
	switch kind {
	case models.PreviewKindImage:
		if data, _, _ := s.GetCachedResource(messageID, fileKey); len(data) > 0 {
			s.ActiveMediaPreview.Set(&models.MediaPreview{
				Kind:         models.PreviewKindImage,
				MessageID:    messageID,
				FileKey:      fileKey,
				FileName:     fileName,
				ResourceType: "file",
				Data:         data,
			})
			return
		}
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindImage,
			MessageID:    messageID,
			FileKey:      fileKey,
			FileName:     fileName,
			ResourceType: "file",
			Loading:      true,
		})
		s.FetchMessageResource(messageID, fileKey, "file", func(data []byte, err error) {
			cur := s.ActiveMediaPreview.Get()
			if cur == nil || cur.MessageID != messageID || cur.FileKey != fileKey {
				return
			}
			if err != nil {
				s.ActiveMediaPreview.Set(&models.MediaPreview{
					Kind:         models.PreviewKindImage,
					MessageID:    messageID,
					FileKey:      fileKey,
					FileName:     fileName,
					ResourceType: "file",
					Error:        err.Error(),
				})
				return
			}
			s.ActiveMediaPreview.Set(&models.MediaPreview{
				Kind:         models.PreviewKindImage,
				MessageID:    messageID,
				FileKey:      fileKey,
				FileName:     fileName,
				ResourceType: "file",
				Data:         data,
			})
		})

	case models.PreviewKindVideo:
		s.OpenVideoPreview(messageID, fileKey, fileName)

	case models.PreviewKindText:
		applyText := func(data []byte) {
			if len(data) > maxTextPreviewBytes || !utf8.Valid(data) {
				s.ActiveMediaPreview.Set(&models.MediaPreview{
					Kind:         models.PreviewKindUnsupported,
					MessageID:    messageID,
					FileKey:      fileKey,
					FileName:     fileName,
					ResourceType: "file",
					Data:         data,
				})
				return
			}
			s.ActiveMediaPreview.Set(&models.MediaPreview{
				Kind:         models.PreviewKindText,
				MessageID:    messageID,
				FileKey:      fileKey,
				FileName:     fileName,
				ResourceType: "file",
				Data:         data,
				TextContent:  string(data),
			})
		}
		if data, _, _ := s.GetCachedResource(messageID, fileKey); len(data) > 0 {
			applyText(data)
			return
		}
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindText,
			MessageID:    messageID,
			FileKey:      fileKey,
			FileName:     fileName,
			ResourceType: "file",
			Loading:      true,
		})
		s.FetchMessageResource(messageID, fileKey, "file", func(data []byte, err error) {
			cur := s.ActiveMediaPreview.Get()
			if cur == nil || cur.MessageID != messageID || cur.FileKey != fileKey {
				return
			}
			if err != nil {
				s.ActiveMediaPreview.Set(&models.MediaPreview{
					Kind:         models.PreviewKindText,
					MessageID:    messageID,
					FileKey:      fileKey,
					FileName:     fileName,
					ResourceType: "file",
					Error:        err.Error(),
				})
				return
			}
			applyText(data)
		})

	default:
		s.ActiveMediaPreview.Set(&models.MediaPreview{
			Kind:         models.PreviewKindUnsupported,
			MessageID:    messageID,
			FileKey:      fileKey,
			FileName:     fileName,
			ResourceType: "file",
		})
	}
}

// DownloadPreviewItem saves a previewed image, cached video, or file to a user-chosen path.
func (s *AppState) DownloadPreviewItem(cx *core.Scope, item *models.MediaPreview) {
	if s == nil || cx == nil || item == nil {
		return
	}
	saveBytes := func(data []byte) {
		name := strings.TrimSpace(item.FileName)
		if name == "" {
			name = "download.bin"
		}
		cx.SaveFile(core.SaveOptions{Name: name, Data: data}, func(saved bool, path string, err error) {
			if err != nil {
				s.Notify("保存失败", err.Error(), ui.ToastError)
			} else if saved {
				s.Notify("已保存", fmt.Sprintf("已保存至 %s", path), ui.ToastSuccess)
			}
		})
	}
	if len(item.Data) > 0 {
		saveBytes(item.Data)
		return
	}
	if item.LocalPath != "" {
		if data, err := os.ReadFile(item.LocalPath); err == nil && len(data) > 0 {
			saveBytes(data)
			return
		}
	}
	resType := item.ResourceType
	if resType == "" {
		resType = "file"
	}
	s.FetchMessageResource(item.MessageID, item.FileKey, resType, func(data []byte, err error) {
		if err != nil {
			s.Notify("下载失败", err.Error(), ui.ToastError)
			return
		}
		saveBytes(data)
	})
}
