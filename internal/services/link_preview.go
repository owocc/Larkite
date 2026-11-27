package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// LinkPreview holds OpenGraph / SEO metadata and optional thumbnail bytes for a URL.
type LinkPreview struct {
	URL         string
	SiteName    string
	Title       string
	Description string
	ImageURL    string
	ImageData   []byte
}

var urlRegexp = regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)

// ExtractURLs returns all HTTP(S) URLs found in text with trailing punctuation trimmed.
func ExtractURLs(text string) []string {
	matches := urlRegexp.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		cleaned := trimTrailingURLPunct(m)
		if u, err := url.Parse(cleaned); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
			out = append(out, cleaned)
		}
	}
	return out
}

// ExtractFirstURL returns the first valid HTTP(S) URL in text, or "".
func ExtractFirstURL(text string) string {
	urls := ExtractURLs(text)
	if len(urls) == 0 {
		return ""
	}
	return urls[0]
}

func trimTrailingURLPunct(raw string) string {
	for len(raw) > 0 {
		last := raw[len(raw)-1]
		switch last {
		case '.', ',', ';', ':', '!', '?', '\'', '"':
			raw = raw[:len(raw)-1]
		case ')':
			if strings.Count(raw, "(") < strings.Count(raw, ")") {
				raw = raw[:len(raw)-1]
			} else {
				return raw
			}
		default:
			return raw
		}
	}
	return raw
}

// ParseHTMLMeta extracts OpenGraph and standard SEO metadata from an HTML document.
func ParseHTMLMeta(pageURL string, htmlBytes []byte) *LinkPreview {
	if len(htmlBytes) == 0 {
		return nil
	}
	baseParsed, _ := url.Parse(pageURL)
	p := &LinkPreview{URL: pageURL}

	var (
		ogTitle, twTitle, htmlTitle string
		ogDesc, twDesc, metaDesc    string
		ogImage, twImage            string
		inTitle                     bool
		titleBuf                    strings.Builder
	)

	z := html.NewTokenizer(bytes.NewReader(htmlBytes))
	for {
		tt := z.Next()
		if tt == html.ErrorToken {
			break
		}
		switch tt {
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			tag := strings.ToLower(tok.Data)
			if tag == "body" {
				goto done
			}
			if tag == "title" && tt == html.StartTagToken {
				inTitle = true
				continue
			}
			if tag != "meta" {
				continue
			}
			var prop, name, content string
			for _, a := range tok.Attr {
				switch strings.ToLower(a.Key) {
				case "property":
					prop = strings.ToLower(strings.TrimSpace(a.Val))
				case "name":
					name = strings.ToLower(strings.TrimSpace(a.Val))
				case "content":
					content = strings.TrimSpace(a.Val)
				}
			}
			if content == "" {
				continue
			}
			key := prop
			if key == "" {
				key = name
			}
			switch key {
			case "og:site_name":
				if p.SiteName == "" {
					p.SiteName = content
				}
			case "og:title":
				if ogTitle == "" {
					ogTitle = content
				}
			case "twitter:title":
				if twTitle == "" {
					twTitle = content
				}
			case "og:description":
				if ogDesc == "" {
					ogDesc = content
				}
			case "twitter:description":
				if twDesc == "" {
					twDesc = content
				}
			case "description":
				if metaDesc == "" {
					metaDesc = content
				}
			case "og:image", "og:image:secure_url":
				if ogImage == "" {
					ogImage = content
				}
			case "twitter:image", "twitter:image:src":
				if twImage == "" {
					twImage = content
				}
			}
		case html.TextToken:
			if inTitle {
				titleBuf.WriteString(z.Token().Data)
			}
		case html.EndTagToken:
			tag := strings.ToLower(z.Token().Data)
			if tag == "title" {
				inTitle = false
				if htmlTitle == "" {
					htmlTitle = strings.TrimSpace(titleBuf.String())
				}
			} else if tag == "head" {
				goto done
			}
		}
	}

done:
	p.Title = firstNonEmpty(ogTitle, twTitle, htmlTitle)
	p.Description = firstNonEmpty(ogDesc, twDesc, metaDesc)
	rawImg := firstNonEmpty(ogImage, twImage)
	if rawImg != "" {
		if baseParsed != nil {
			if ref, err := url.Parse(rawImg); err == nil {
				resolved := baseParsed.ResolveReference(ref)
				if resolved.Scheme == "http" || resolved.Scheme == "https" {
					p.ImageURL = resolved.String()
				}
			}
		} else {
			p.ImageURL = rawImg
		}
	}
	if p.SiteName == "" && baseParsed != nil && baseParsed.Hostname() != "" {
		p.SiteName = strings.TrimPrefix(baseParsed.Hostname(), "www.")
	}
	if p.Title == "" && p.Description == "" && p.ImageURL == "" {
		return nil
	}
	return p
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// FetchLinkPreview fetches SEO/OpenGraph metadata and an optional preview image for rawURL.
func (c *FeishuClient) FetchLinkPreview(ctx context.Context, rawURL string) (*LinkPreview, error) {
	if rawURL == "" {
		return nil, errors.New("empty url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Larkite/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errors.New("unexpected status code")
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "text/html") && !strings.Contains(ct, "application/xhtml+xml") {
		return nil, errors.New("non-html content")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}
	finalURL := rawURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	preview := ParseHTMLMeta(finalURL, body)
	if preview == nil {
		return nil, errors.New("no metadata found")
	}

	if preview.ImageURL != "" {
		imgReq, err := http.NewRequestWithContext(ctx, http.MethodGet, preview.ImageURL, nil)
		if err == nil {
			imgReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Larkite/1.0)")
			if imgResp, err := c.do(imgReq); err == nil {
				defer imgResp.Body.Close()
				imgCT := strings.ToLower(imgResp.Header.Get("Content-Type"))
				if imgResp.StatusCode >= 200 && imgResp.StatusCode < 300 && (imgCT == "" || strings.HasPrefix(imgCT, "image/")) {
					if data, err := io.ReadAll(io.LimitReader(imgResp.Body, 2*1024*1024)); err == nil && len(data) > 0 {
						preview.ImageData = data
					}
				}
			}
		}
	}

	return preview, nil
}
