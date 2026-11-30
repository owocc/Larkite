package services

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/larkite/larkite/internal/models"
)

func TestUpdateNetworkConfig(t *testing.T) {
	c := NewFeishuClient()

	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeSystem, TimeoutSeconds: 15}); err != nil {
		t.Fatalf("ProxyModeSystem failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeNone, TimeoutSeconds: 10}); err != nil {
		t.Fatalf("ProxyModeNone failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeCustom, CustomProxyURL: "http://127.0.0.1:7890"}); err != nil {
		t.Fatalf("ProxyModeCustom valid failed: %v", err)
	}
	if err := c.UpdateNetworkConfig(models.NetworkConfig{ProxyMode: models.ProxyModeCustom, CustomProxyURL: ""}); err == nil {
		t.Fatalf("expected error for empty custom proxy URL")
	}
}

func TestHTTPRequestLogging(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok"}`))
		case "/bad-json":
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`<html>bad gateway</html>`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewFeishuClient()
	var mu sync.Mutex
	var logs []string
	c.logf = func(format string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		logs = append(logs, fmt.Sprintf(format, args...))
	}

	var out map[string]any
	if err := c.doJSON(context.Background(), http.MethodGet, srv.URL+"/ok", "secret-token", nil, &out); err != nil {
		t.Fatalf("doJSON /ok failed: %v", err)
	}

	if err := c.doJSON(context.Background(), http.MethodPost, srv.URL+"/bad-json", "", map[string]string{"a": "b"}, &out); err == nil {
		t.Fatalf("expected decode error for /bad-json")
	}

	srv.Close()
	if err := c.doJSON(context.Background(), http.MethodGet, srv.URL+"/ok", "", nil, &out); err == nil {
		t.Fatalf("expected connection error after server close")
	}

	joined := strings.Join(logs, "\n")
	for _, want := range []string{
		"[Larkite][HTTP] #1 -> GET " + srv.URL + "/ok",
		"[Larkite][HTTP] #1 <- 200 OK",
		"[Larkite][HTTP] #2 -> POST " + srv.URL + "/bad-json",
		"[Larkite][HTTP] #2 <- 502 Bad Gateway",
		"[Larkite][HTTP] decode error for POST " + srv.URL + "/bad-json (status=502)",
		"[Larkite][HTTP] #3 -> GET " + srv.URL + "/ok",
		"[Larkite][HTTP] #3 <- ERROR",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected log %q in:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "secret-token") {
		t.Fatalf("logs should not leak auth token:\n%s", joined)
	}
}

func TestFetchChatInfoPreservesChatIDAndResolveP2PChatID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/open-apis/im/v1/chats/oc_group_1":
			// Feishu /im/v1/chats/:chat_id omits chat_id in data
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"name":"Test Group","chat_mode":"group"}}`))
		case "/open-apis/im/v1/chat_p2p/batch_query":
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"p2p_chats":[{"chat_id":"oc_p2p_99"}]}}`))
		case "/open-apis/im/v1/messages":
			_, _ = w.Write([]byte(`{"code":99991672,"msg":"Access denied"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewFeishuClient()
	c.baseURL = srv.URL
	var logs []string
	c.logf = func(format string, args ...any) {
		logs = append(logs, fmt.Sprintf(format, args...))
	}

	info, err := c.FetchChatInfo(context.Background(), "tok", "oc_group_1")
	if err != nil {
		t.Fatalf("FetchChatInfo failed: %v", err)
	}
	if info.ChatID != "oc_group_1" {
		t.Fatalf("expected ChatID=oc_group_1, got %q", info.ChatID)
	}

	p2pID, err := c.ResolveP2PChatID(context.Background(), "tok", "ou_user_1")
	if err != nil {
		t.Fatalf("ResolveP2PChatID failed: %v", err)
	}
	if p2pID != "oc_p2p_99" {
		t.Fatalf("expected oc_p2p_99, got %q", p2pID)
	}

	if _, err := c.FetchChatMessages(context.Background(), "tok", "oc_group_1", "", "", 20); err == nil {
		t.Fatalf("expected APIError for /im/v1/messages")
	}
	joined := strings.Join(logs, "\n")
	if !strings.Contains(joined, "code=99991672 msg=Access denied") {
		t.Fatalf("expected API error log in:\n%s", joined)
	}
}

func TestUploadAndSendMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/open-apis/im/v1/images":
			if err := r.ParseMultipartForm(1024 * 1024); err != nil {
				t.Fatalf("parse image multipart: %v", err)
			}
			if got := r.FormValue("image_type"); got != "message" {
				t.Fatalf("image_type = %q, want message", got)
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"image_key":"img_test_1"}}`))
		case "/open-apis/im/v1/files":
			if err := r.ParseMultipartForm(1024 * 1024); err != nil {
				t.Fatalf("parse file multipart: %v", err)
			}
			if got := r.FormValue("file_type"); got != "pdf" {
				t.Fatalf("file_type = %q, want pdf", got)
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"file_key":"file_test_1"}}`))
		case "/open-apis/im/v1/messages":
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"message_id":"om_sent_1","msg_type":"post"}}`))
		case "/open-apis/im/v1/messages/om_parent/reply":
			_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"message_id":"om_reply_1","msg_type":"image"}}`))
		case "/open-apis/im/v1/messages/om_res_1/resources/img_res_1":
			if got := r.URL.Query().Get("type"); got != "image" {
				t.Fatalf("resource type = %q, want image", got)
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("raw-image-bytes"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewFeishuClient()
	c.baseURL = srv.URL

	imgKey, err := c.UploadImage(context.Background(), "tok", "pic.png", []byte("png-bytes"))
	if err != nil || imgKey != "img_test_1" {
		t.Fatalf("UploadImage = (%q, %v), want img_test_1", imgKey, err)
	}

	fileKey, err := c.UploadFile(context.Background(), "tok", "doc.pdf", "", []byte("pdf-bytes"))
	if err != nil || fileKey != "file_test_1" {
		t.Fatalf("UploadFile = (%q, %v), want file_test_1", fileKey, err)
	}

	sent, err := c.SendMessage(context.Background(), "tok", "chat_id", "oc_1", "post", `{"zh_cn":{"content":[]}}`)
	if err != nil || sent.MessageID != "om_sent_1" {
		t.Fatalf("SendMessage = (%+v, %v)", sent, err)
	}

	replied, err := c.ReplyMessage(context.Background(), "tok", "om_parent", "image", `{"image_key":"img_test_1"}`)
	if err != nil || replied.MessageID != "om_reply_1" {
		t.Fatalf("ReplyMessage = (%+v, %v)", replied, err)
	}

	resBytes, ct, err := c.DownloadMessageResource(context.Background(), "tok", "om_res_1", "img_res_1", "image")
	if err != nil || string(resBytes) != "raw-image-bytes" || ct != "image/png" {
		t.Fatalf("DownloadMessageResource = (%q, %q, %v)", string(resBytes), ct, err)
	}
}

func TestFeishuClientBrandSwitching(t *testing.T) {
	c := NewFeishuClient()
	if c.Brand() != models.BrandFeishu || c.BaseURL() != "https://open.feishu.cn" || c.AuthURL() != "https://accounts.feishu.cn" {
		t.Fatalf("unexpected default endpoints: brand=%q base=%q auth=%q", c.Brand(), c.BaseURL(), c.AuthURL())
	}

	c.SetBrand(models.BrandLark)
	if c.Brand() != models.BrandLark || c.BaseURL() != "https://open.larksuite.com" || c.AuthURL() != "https://accounts.larksuite.com" {
		t.Fatalf("unexpected lark endpoints: brand=%q base=%q auth=%q", c.Brand(), c.BaseURL(), c.AuthURL())
	}
	authURL := c.BuildAuthorizeURL("cli_123", "http://127.0.0.1:8989/callback", "im:chat", "state1")
	if !strings.HasPrefix(authURL, "https://accounts.larksuite.com/open-apis/authen/v1/authorize?") {
		t.Fatalf("BuildAuthorizeURL for lark = %q", authURL)
	}

	c.SetBrand(models.BrandFeishu)
	if c.BaseURL() != "https://open.feishu.cn" || c.AuthURL() != "https://accounts.feishu.cn" {
		t.Fatalf("unexpected feishu endpoints after switch back: base=%q auth=%q", c.BaseURL(), c.AuthURL())
	}
}

func TestBuildAuthorizeURLIncludesOfflineAccess(t *testing.T) {
	c := NewFeishuClient()

	rawURL := c.BuildAuthorizeURL("cli_123", "http://127.0.0.1:8989/callback", "im:chat", "state1")
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	if got := parsed.Query().Get("scope"); got != "im:chat offline_access" {
		t.Fatalf("scope = %q, want %q", got, "im:chat offline_access")
	}

	rawWithOffline := c.BuildAuthorizeURL("cli_123", "http://127.0.0.1:8989/callback", "im:chat offline_access", "state1")
	parsedWithOffline, err := url.Parse(rawWithOffline)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	if got := parsedWithOffline.Query().Get("scope"); got != "im:chat offline_access" {
		t.Fatalf("scope = %q, want %q", got, "im:chat offline_access")
	}
}
