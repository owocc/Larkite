package services

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

// OAuthCallbackServer is a lightweight on-demand local HTTP server
// that listens on 127.0.0.1:<port>/callback during Feishu OAuth login.
type OAuthCallbackServer struct {
	mu     sync.Mutex
	server *http.Server
}

func NewOAuthCallbackServer() *OAuthCallbackServer {
	return &OAuthCallbackServer{}
}

// ListenForCode starts the temporary loopback server and waits for a single OAuth code.
func (s *OAuthCallbackServer) ListenForCode(ctx context.Context, port int) (string, error) {
	s.Stop()

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", fmt.Errorf("本地端口 %d 被占用，无法启动回调服务: %w", port, err)
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errMsg := q.Get("error"); errMsg != "" {
			desc := q.Get("error_description")
			if desc == "" {
				desc = errMsg
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(htmlFailure(desc)))
			select {
			case errCh <- fmt.Errorf("飞书授权被拒绝: %s", desc):
			default:
			}
			return
		}

		code := q.Get("code")
		if code == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(htmlFailure("未收到有效的 authorization code")))
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(htmlSuccess()))
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{Handler: mux}
	s.mu.Lock()
	s.server = srv
	s.mu.Unlock()

	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			select {
			case errCh <- serveErr:
			default:
			}
		}
	}()

	defer s.Stop()

	select {
	case code := <-codeCh:
		return code, nil
	case err := <-errCh:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Stop shuts down the callback server if running.
func (s *OAuthCallbackServer) Stop() {
	s.mu.Lock()
	srv := s.server
	s.server = nil
	s.mu.Unlock()

	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

func htmlSuccess() string {
	return `<!doctype html><html><head><meta charset="utf-8"><title>Larkite 授权成功</title>
<style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;background:#f5f7fb;color:#1f2329}
.card{background:#fff;padding:32px 40px;border-radius:16px;box-shadow:0 8px 30px rgba(0,0,0,.08);text-align:center;max-width:420px}
h1{font-size:20px;margin:0 0 8px;color:#3370ff}p{font-size:14px;color:#646a73;margin:0}</style></head>
<body><div class="card"><h1>✓ 飞书授权成功</h1><p>请返回 Larkite 客户端，正在为您加载会话...</p></div></body></html>`
}

func htmlFailure(msg string) string {
	return fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><title>Larkite 授权失败</title>
<style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;background:#f5f7fb;color:#1f2329}
.card{background:#fff;padding:32px 40px;border-radius:16px;box-shadow:0 8px 30px rgba(0,0,0,.08);text-align:center;max-width:420px}
h1{font-size:20px;margin:0 0 8px;color:#f54a45}p{font-size:14px;color:#646a73;margin:0}</style></head>
<body><div class="card"><h1>授权失败</h1><p>%s</p></div></body></html>`, msg)
}
