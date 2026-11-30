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

// RawJSON returns the pretty-printed JSON representation of the raw message item.
func (m MessageItem) RawJSON() string {
	b, err := json.MarshalIndent(m, "", "  ")
	if err == nil {
		return string(b)
	}
	if m.Body != nil {
		return m.Body.Content
	}
	return ""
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
		return formatSystemMessage(raw)
	}

	if txt, ok := raw["text"].(string); ok && txt != "" {
		return replaceMentions(txt, m.Mentions)
	}
	return fmt.Sprintf("[%s]", m.MsgType)
}

func formatSystemMessage(raw map[string]any) string {
	tmpl, _ := raw["template"].(string)
	if tmpl == "" {
		if div, ok := raw["divider_text"].(map[string]any); ok {
			if t, ok := div["text"].(string); ok && t != "" {
				return t
			}
		}
		return "系统消息"
	}
	out := strings.ReplaceAll(tmpl, "{from_user}", joinStringSlice(raw["from_user"]))
	out = strings.ReplaceAll(out, "{to_chatters}", joinStringSlice(raw["to_chatters"]))
	return strings.TrimSpace(out)
}

func joinStringSlice(v any) string {
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return ""
	}
	parts := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			parts = append(parts, strings.TrimSpace(s))
		}
	}
	return strings.Join(parts, "、")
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
	postObj := unwrapPostLocale(raw)
	var parts []string
	if title, ok := postObj["title"].(string); ok && title != "" {
		parts = append(parts, title)
	}
	if contentArr, ok := postObj["content"].([]any); ok {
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
				case "text", "md":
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
				case "media":
					lineStr.WriteString("[视频]")
				case "code_block":
					lang, _ := elem["language"].(string)
					code, _ := elem["text"].(string)
					lineStr.WriteString("\n```" + lang + "\n" + code + "\n```")
				case "hr":
					lineStr.WriteString("---")
				}
			}
			if s := strings.TrimSpace(lineStr.String()); s != "" {
				parts = append(parts, s)
			}
		}
	}
	if filesArr, ok := raw["files"].([]any); ok && len(filesArr) > 0 {
		for _, fAny := range filesArr {
			if fMap, ok := fAny.(map[string]any); ok {
				name, _ := fMap["file_name"].(string)
				if name == "" {
					name, _ = fMap["name"].(string)
				}
				if name != "" {
					parts = append(parts, "[文件] "+name)
				} else {
					parts = append(parts, "[文件]")
				}
			}
		}
	}
	if len(parts) == 0 {
		return "[富文本消息]"
	}
	return replaceMentions(strings.Join(parts, "\n"), mentions)
}

func unwrapPostLocale(raw map[string]any) map[string]any {
	if _, hasContent := raw["content"]; hasContent {
		return raw
	}
	if _, hasTitle := raw["title"]; hasTitle {
		return raw
	}
	for _, loc := range []string{"zh_cn", "en_us", "ja_jp"} {
		if sub, ok := raw[loc].(map[string]any); ok {
			return sub
		}
	}
	for _, v := range raw {
		if sub, ok := v.(map[string]any); ok {
			if _, hasContent := sub["content"]; hasContent {
				return sub
			}
		}
	}
	return raw
}

// PostAttachment represents a file/folder entry in a post message's attachment zone.
type PostAttachment struct {
	FileKey  string
	FileName string
	IsFolder bool
}

// PostElement represents a single element inside a Feishu post rich-text row.
type PostElement struct {
	Tag       string
	Text      string
	Href      string
	UserID    string
	UserName  string
	ImageKey  string
	FileKey   string
	Language  string
	EmojiType string
	Styles    []string
}

// ParsedPost holds the structured representation of a Feishu post message.
type ParsedPost struct {
	Title string
	Rows  [][]PostElement
	Files []PostAttachment
}

// ImageKey extracts the image_key for an image message.
func (m MessageItem) ImageKey() string {
	if m.Body == nil || m.Body.Content == "" {
		return ""
	}
	var raw map[string]any
	if json.Unmarshal([]byte(m.Body.Content), &raw) != nil {
		return ""
	}
	key, _ := raw["image_key"].(string)
	return key
}

// FileInfo extracts (fileKey, fileName) for a file/media/audio message.
func (m MessageItem) FileInfo() (string, string) {
	if m.Body == nil || m.Body.Content == "" {
		return "", ""
	}
	var raw map[string]any
	if json.Unmarshal([]byte(m.Body.Content), &raw) != nil {
		return "", ""
	}
	key, _ := raw["file_key"].(string)
	name, _ := raw["file_name"].(string)
	if name == "" {
		name, _ = raw["name"].(string)
	}
	return key, name
}

// InteractiveAction represents a clickable button action in a Feishu interactive card.
type InteractiveAction struct {
	Text string
	URL  string
}

// ParsedInteractive represents a parsed Feishu "interactive" card message.
type ParsedInteractive struct {
	Title          string
	HeaderTemplate string
	Rows           [][]PostElement
	Actions        []InteractiveAction
}

func parsePostElement(elem map[string]any, mentions []MessageMention) PostElement {
	tag, _ := elem["tag"].(string)
	pe := PostElement{Tag: tag}
	pe.Text, _ = elem["text"].(string)
	pe.Text = replaceMentions(pe.Text, mentions)
	pe.Href, _ = elem["href"].(string)
	pe.UserID, _ = elem["user_id"].(string)
	pe.UserName, _ = elem["user_name"].(string)
	if pe.UserName == "" && pe.UserID != "" {
		for _, mention := range mentions {
			if mention.ID == pe.UserID || mention.Key == pe.UserID {
				pe.UserName = mention.Name
				break
			}
		}
	}
	pe.ImageKey, _ = elem["image_key"].(string)
	pe.FileKey, _ = elem["file_key"].(string)
	pe.Language, _ = elem["language"].(string)
	pe.EmojiType, _ = elem["emoji_type"].(string)
	if stylesRaw, ok := elem["style"].([]any); ok {
		for _, s := range stylesRaw {
			if str, ok := s.(string); ok && str != "" {
				pe.Styles = append(pe.Styles, str)
			}
		}
	}
	return pe
}

// ParseInteractiveContent parses a Feishu "interactive" card message body into
// title, rich-text rows, and optional button actions. Supports both IM-returned
// 2D element arrays (e.g. {"title": ..., "elements": [[...]]}) and standard
// Feishu card JSON (header + elements / body.elements).
func (m MessageItem) ParseInteractiveContent() *ParsedInteractive {
	if m.Body == nil || m.Body.Content == "" {
		return nil
	}
	var raw map[string]any
	if json.Unmarshal([]byte(m.Body.Content), &raw) != nil {
		return nil
	}

	out := &ParsedInteractive{}
	if title, ok := raw["title"].(string); ok && title != "" {
		out.Title = replaceMentions(title, m.Mentions)
	}
	if header, ok := raw["header"].(map[string]any); ok {
		if tmpl, ok := header["template"].(string); ok {
			out.HeaderTemplate = tmpl
		}
		if titleObj, ok := header["title"].(map[string]any); ok {
			if t, ok := titleObj["content"].(string); ok && t != "" {
				out.Title = replaceMentions(t, m.Mentions)
			}
		}
	}

	elementsRaw, _ := raw["elements"].([]any)
	if len(elementsRaw) == 0 {
		if bodyObj, ok := raw["body"].(map[string]any); ok {
			elementsRaw, _ = bodyObj["elements"].([]any)
		}
	}

	for _, item := range elementsRaw {
		// Format 1: 2D array of inline PostElement objects (IM API interactive card format)
		if line, ok := item.([]any); ok {
			var row []PostElement
			for _, elemAny := range line {
				if elem, ok := elemAny.(map[string]any); ok {
					row = append(row, parsePostElement(elem, m.Mentions))
				}
			}
			if len(row) > 0 {
				out.Rows = append(out.Rows, row)
			}
			continue
		}

		// Format 2: 1D array of card block objects (div, markdown, hr, note, action, img)
		elem, ok := item.(map[string]any)
		if !ok {
			continue
		}
		tag, _ := elem["tag"].(string)
		switch tag {
		case "markdown":
			if content, ok := elem["content"].(string); ok && content != "" {
				out.Rows = append(out.Rows, []PostElement{{Tag: "md", Text: replaceMentions(content, m.Mentions)}})
			}
		case "div":
			if textObj, ok := elem["text"].(map[string]any); ok {
				if content, ok := textObj["content"].(string); ok && content != "" {
					textTag, _ := textObj["tag"].(string)
					if textTag == "lark_md" {
						out.Rows = append(out.Rows, []PostElement{{Tag: "md", Text: replaceMentions(content, m.Mentions)}})
					} else {
						out.Rows = append(out.Rows, []PostElement{{Tag: "text", Text: replaceMentions(content, m.Mentions)}})
					}
				}
			}
			if fields, ok := elem["fields"].([]any); ok {
				for _, fAny := range fields {
					fMap, ok := fAny.(map[string]any)
					if !ok {
						continue
					}
					if textObj, ok := fMap["text"].(map[string]any); ok {
						if content, ok := textObj["content"].(string); ok && content != "" {
							out.Rows = append(out.Rows, []PostElement{{Tag: "md", Text: replaceMentions(content, m.Mentions)}})
						}
					}
				}
			}
		case "hr":
			out.Rows = append(out.Rows, []PostElement{{Tag: "hr"}})
		case "img":
			if imgKey, ok := elem["img_key"].(string); ok && imgKey != "" {
				out.Rows = append(out.Rows, []PostElement{{Tag: "img", ImageKey: imgKey}})
			}
		case "note":
			if noteElems, ok := elem["elements"].([]any); ok {
				var row []PostElement
				for _, neAny := range noteElems {
					ne, ok := neAny.(map[string]any)
					if !ok {
						continue
					}
					if c, ok := ne["content"].(string); ok && c != "" {
						row = append(row, PostElement{Tag: "text", Text: replaceMentions(c, m.Mentions)})
					}
				}
				if len(row) > 0 {
					out.Rows = append(out.Rows, row)
				}
			}
		case "action":
			if actions, ok := elem["actions"].([]any); ok {
				for _, actAny := range actions {
					act, ok := actAny.(map[string]any)
					if !ok {
						continue
					}
					var btnText, btnURL string
					if txtObj, ok := act["text"].(map[string]any); ok {
						btnText, _ = txtObj["content"].(string)
					}
					btnURL, _ = act["url"].(string)
					if btnURL == "" {
						if multiURL, ok := act["multi_url"].(map[string]any); ok {
							btnURL, _ = multiURL["url"].(string)
						}
					}
					if btnText != "" {
						out.Actions = append(out.Actions, InteractiveAction{Text: btnText, URL: btnURL})
					}
				}
			}
		}
	}

	if out.Title == "" && len(out.Rows) == 0 && len(out.Actions) == 0 {
		return nil
	}
	return out
}

// ParsePostContent parses a Feishu "post" message body into structured rows and attachments.
func (m MessageItem) ParsePostContent() *ParsedPost {
	if m.Body == nil || m.Body.Content == "" {
		return nil
	}
	var raw map[string]any
	if json.Unmarshal([]byte(m.Body.Content), &raw) != nil {
		return nil
	}
	postObj := unwrapPostLocale(raw)
	out := &ParsedPost{}
	if title, ok := postObj["title"].(string); ok {
		out.Title = replaceMentions(title, m.Mentions)
	}
	if contentArr, ok := postObj["content"].([]any); ok {
		for _, lineAny := range contentArr {
			line, ok := lineAny.([]any)
			if !ok {
				continue
			}
			var row []PostElement
			for _, elemAny := range line {
				elem, ok := elemAny.(map[string]any)
				if !ok {
					continue
				}
				row = append(row, parsePostElement(elem, m.Mentions))
			}
			if len(row) > 0 {
				out.Rows = append(out.Rows, row)
			}
		}
	}
	if filesArr, ok := raw["files"].([]any); ok {
		for _, fAny := range filesArr {
			if fMap, ok := fAny.(map[string]any); ok {
				fk, _ := fMap["file_key"].(string)
				if fk == "" {
					fk, _ = fMap["key"].(string)
				}
				fn, _ := fMap["file_name"].(string)
				if fn == "" {
					fn, _ = fMap["name"].(string)
				}
				isFolder, _ := fMap["is_folder"].(bool)
				if fk != "" {
					out.Files = append(out.Files, PostAttachment{
						FileKey:  fk,
						FileName: fn,
						IsFolder: isFolder,
					})
				}
			}
		}
	}
	return out
}

// BuildPostContent builds a Feishu IM "post" (rich text / mixed message) JSON payload
// combining optional markdown text, inline image keys, and attachment file keys.
func BuildPostContent(markdown string, imageKeys []string, fileKeys []string) (string, error) {
	var rows [][]map[string]any
	if trimmed := strings.TrimSpace(markdown); trimmed != "" {
		rows = append(rows, []map[string]any{
			{"tag": "md", "text": trimmed},
		})
	}
	return BuildPostContentFromRows(rows, imageKeys, fileKeys)
}

// BuildPostContentFromRows builds a Feishu IM "post" JSON payload from native
// Feishu post content rows, optional inline image keys, and attachment file keys.
func BuildPostContentFromRows(rows [][]map[string]any, imageKeys []string, fileKeys []string) (string, error) {
	outRows := make([][]map[string]any, 0, len(rows)+len(imageKeys))
	outRows = append(outRows, rows...)
	for _, imgKey := range imageKeys {
		if imgKey == "" {
			continue
		}
		outRows = append(outRows, []map[string]any{
			{"tag": "img", "image_key": imgKey},
		})
	}

	payload := map[string]any{
		"zh_cn": map[string]any{
			"content": outRows,
		},
	}
	if len(fileKeys) > 0 {
		files := make([]map[string]any, 0, len(fileKeys))
		for _, fk := range fileKeys {
			if fk != "" {
				files = append(files, map[string]any{"key": fk})
			}
		}
		if len(files) > 0 {
			payload["files"] = files
		}
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
