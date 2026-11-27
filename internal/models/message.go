package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MessageListResponse wraps Feishu /im/v1/messages.
type MessageListResponse struct {
	Code int              `json:"code"`
	Msg  string           `json:"msg"`
	Data *MessageListData `json:"data"`
}

// SingleMessageResponse wraps single message send/reply responses.
type SingleMessageResponse struct {
	Code int          `json:"code"`
	Msg  string       `json:"msg"`
	Data *MessageItem `json:"data"`
}

type MessageListData struct {
	Items     []MessageItem `json:"items"`
	PageToken string        `json:"page_token"`
	HasMore   bool          `json:"has_more"`
}

type MessageSender struct {
	ID         string `json:"id"`
	IDType     string `json:"id_type"`
	SenderType string `json:"sender_type"`
	TenantKey  string `json:"tenant_key"`
	SenderName string `json:"sender_name,omitempty"`
}

type MessageMention struct {
	Key       string `json:"key"`
	ID        string `json:"id"`
	IDType    string `json:"id_type"`
	Name      string `json:"name"`
	TenantKey string `json:"tenant_key"`
}

type MessageBody struct {
	Content string `json:"content"`
}

type MessageItem struct {
	MessageID      string           `json:"message_id"`
	RootID         string           `json:"root_id"`
	ParentID       string           `json:"parent_id"`
	ThreadID       string           `json:"thread_id"`
	MsgType        string           `json:"msg_type"`
	CreateTime     string           `json:"create_time"`
	UpdateTime     string           `json:"update_time"`
	Deleted        bool             `json:"deleted"`
	Updated        bool             `json:"updated"`
	ChatID         string           `json:"chat_id"`
	Sender         *MessageSender   `json:"sender"`
	Body           *MessageBody     `json:"body"`
	Mentions       []MessageMention `json:"mentions"`
	UpperMessageID string           `json:"upper_message_id"`
}

func (m MessageItem) CreatedAt() time.Time {
	if ms, err := strconv.ParseInt(m.CreateTime, 10, 64); err == nil && ms > 0 {
		return time.UnixMilli(ms)
	}
	return time.Now()
}

func (m MessageItem) FormattedTime() string {
	return m.CreatedAt().Format("15:04")
}

// ParseContent extracts a human-readable message body from Feishu's JSON content string.
func (m MessageItem) ParseContent() string {
	if m.Deleted {
		return "此消息已撤回"
	}
	if m.Body == nil || m.Body.Content == "" {
		return "[" + m.MsgType + "]"
	}

	var raw map[string]any
	if err := json.Unmarshal([]byte(m.Body.Content), &raw); err != nil {
		return m.Body.Content
	}

	switch m.MsgType {
	case "text":
		if txt, ok := raw["text"].(string); ok {
			return replaceMentions(txt, m.Mentions)
		}
	case "post":
		return extractPostText(raw, m.Mentions)
	case "image":
		return "[图片]"
	case "file":
		if name, ok := raw["file_name"].(string); ok && name != "" {
			return "[文件] " + name
		}
		return "[文件]"
	case "audio":
		return "[语音消息]"
	case "media":
		if name, ok := raw["file_name"].(string); ok && name != "" {
			return "[视频] " + name
		}
		return "[视频]"
	case "sticker":
		return "[表情贴纸]"
	case "interactive":
		if header, ok := raw["header"].(map[string]any); ok {
			if titleObj, ok := header["title"].(map[string]any); ok {
				if t, ok := titleObj["content"].(string); ok && t != "" {
					return "[卡片] " + t
				}
			}
		}
		if title, ok := raw["title"].(string); ok && title != "" {
			return "[卡片] " + title
		}
		return "[交互卡片]"
	case "share_chat":
		return "[分享群名片]"
	case "share_user":
		return "[分享个人名片]"
	case "system":
		if tmpl, ok := raw["template"].(string); ok && tmpl != "" {
			return "[系统消息] " + tmpl
		}
		return "[系统消息]"
	}

	if txt, ok := raw["text"].(string); ok && txt != "" {
		return replaceMentions(txt, m.Mentions)
	}
	return fmt.Sprintf("[%s]", m.MsgType)
}

func replaceMentions(text string, mentions []MessageMention) string {
	out := text
	for _, mention := range mentions {
		if mention.Key != "" && mention.Name != "" {
			out = strings.ReplaceAll(out, mention.Key, "@"+mention.Name)
		}
	}
	return out
}

func extractPostText(raw map[string]any, mentions []MessageMention) string {
	var parts []string
	if title, ok := raw["title"].(string); ok && title != "" {
		parts = append(parts, title)
	}
	if contentArr, ok := raw["content"].([]any); ok {
		for _, lineAny := range contentArr {
			line, ok := lineAny.([]any)
			if !ok {
				continue
			}
			var lineStr strings.Builder
			for _, elemAny := range line {
				elem, ok := elemAny.(map[string]any)
				if !ok {
					continue
				}
				tag, _ := elem["tag"].(string)
				switch tag {
				case "text":
					if t, ok := elem["text"].(string); ok {
						lineStr.WriteString(t)
					}
				case "a":
					if t, ok := elem["text"].(string); ok {
						lineStr.WriteString(t)
					}
				case "at":
					if name, ok := elem["user_name"].(string); ok && name != "" {
						lineStr.WriteString("@" + name)
					} else {
						lineStr.WriteString("@成员")
					}
				case "img":
					lineStr.WriteString("[图片]")
				}
			}
			if s := strings.TrimSpace(lineStr.String()); s != "" {
				parts = append(parts, s)
			}
		}
	}
	if len(parts) == 0 {
		return "[富文本消息]"
	}
	return replaceMentions(strings.Join(parts, "\n"), mentions)
}
