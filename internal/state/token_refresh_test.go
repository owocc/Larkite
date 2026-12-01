package state

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func settleUntil(harness interface{ Settle() }, timeout time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(timeout)
	for !cond() && time.Now().Before(deadline) {
		harness.Settle()
		time.Sleep(5 * time.Millisecond)
	}
	harness.Settle()
	return cond()
}

func seedTestAccount(app *AppState, accountID, appID, appSecret string, sess models.UserSession) {
	cred := app.SaveCredential(models.AppCredential{
		Name:      "测试凭证",
		AppID:     appID,
		AppSecret: appSecret,
	})
	acc := models.AccountSession{
		ID:           accountID,
		CredentialID: cred.ID,
		Brand:        models.BrandFeishu,
		Name:         "测试用户",
		TokenType:    sess.TokenType,
		Session:      sess,
		Config:       cred.ToAppConfig(),
	}
	app.Accounts.Set([]models.AccountSession{acc})
	app.ActiveAccountID.Set(accountID)
	app.Store.SaveAccounts([]models.AccountSession{acc}, accountID)
	app.Session.Set(&sess)
}

func TestRefreshActiveToken_UserAccessAndLocking(t *testing.T) {
	var mu sync.Mutex
	var seenRefreshTokens []string
	var activeRequests atomic.Int32
	var maxConcurrent atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/open-apis/authen/v2/oauth/token" {
			http.NotFound(w, r)
			return
		}
		cur := activeRequests.Add(1)
		defer activeRequests.Add(-1)
		for {
			prev := maxConcurrent.Load()
			if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
				break
			}
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["grant_type"] != "refresh_token" {
			t.Fatalf("unexpected grant_type: %q", body["grant_type"])
		}

		// Slight delay so concurrent callers would overlap if tokenRefreshMu were missing.
		time.Sleep(25 * time.Millisecond)

		mu.Lock()
		idx := len(seenRefreshTokens) + 1
		seenRefreshTokens = append(seenRefreshTokens, body["refresh_token"])
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":                     0,
			"access_token":             "acc_new_" + string(rune('0'+idx)),
			"refresh_token":            "ref_new_" + string(rune('0'+idx)),
			"expires_in":               7200,
			"refresh_token_expires_in": 2592000,
		})
	}))
	defer srv.Close()

	var app *AppState
	harness := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	seedTestAccount(app, "ou_refresh_1", "cli_test_app", "sec_test_app", models.UserSession{
		TokenType:    models.TokenTypeUserAccess,
		AccessToken:  "acc_old",
		RefreshToken: "ref_old",
		User:         &models.UserInfo{OpenID: "ou_refresh_1", Name: "测试用户"},
	})
	app.Client.SetBaseURL(srv.URL)

	// Trigger 3 concurrent refreshes; tokenRefreshMu must serialize them so each
	// uses the latest rotated refresh_token from the previous call.
	var remaining atomic.Int32
	remaining.Store(3)
	errs := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() {
			defer remaining.Add(-1)
			errs <- app.RefreshActiveToken(context.Background())
		}()
	}

	if !settleUntil(harness, 5*time.Second, func() bool { return remaining.Load() == 0 }) {
		t.Fatalf("timed out waiting for concurrent refreshes")
	}
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("RefreshActiveToken failed: %v", err)
		}
	}

	if maxConcurrent.Load() != 1 {
		t.Fatalf("expected serialized refreshes (maxConcurrent=1), got %d", maxConcurrent.Load())
	}

	wantRefs := []string{"ref_old", "ref_new_1", "ref_new_2"}
	if len(seenRefreshTokens) != len(wantRefs) {
		t.Fatalf("expected %d refreshes, got %v", len(wantRefs), seenRefreshTokens)
	}
	for i, want := range wantRefs {
		if seenRefreshTokens[i] != want {
			t.Fatalf("refresh #%d used refresh_token %q, want %q", i+1, seenRefreshTokens[i], want)
		}
	}

	sess := app.Session.Get()
	if sess == nil || sess.AccessToken != "acc_new_3" || sess.RefreshToken != "ref_new_3" {
		t.Fatalf("unexpected updated session: %+v", sess)
	}

	storedAccs, activeID := app.Store.LoadAccounts()
	if activeID != "ou_refresh_1" || len(storedAccs) != 1 {
		t.Fatalf("unexpected stored accounts: active=%q len=%d", activeID, len(storedAccs))
	}
	if storedAccs[0].Session.AccessToken != "acc_new_3" || storedAccs[0].Session.RefreshToken != "ref_new_3" {
		t.Fatalf("expected persisted session to be updated, got %+v", storedAccs[0].Session)
	}
}

func TestRefreshActiveToken_OAuthErrorResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"refresh token expired"}`))
	}))
	defer srv.Close()

	var app *AppState
	harness := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	seedTestAccount(app, "ou_err_1", "cli_err_app", "sec_err_app", models.UserSession{
		TokenType:    models.TokenTypeUserAccess,
		AccessToken:  "acc_keep",
		RefreshToken: "ref_expired",
		User:         &models.UserInfo{OpenID: "ou_err_1", Name: "测试用户"},
	})
	app.Client.SetBaseURL(srv.URL)

	var done atomic.Bool
	var gotErr error
	go func() {
		gotErr = app.RefreshActiveToken(context.Background())
		done.Store(true)
	}()

	if !settleUntil(harness, 5*time.Second, done.Load) {
		t.Fatalf("timed out waiting for RefreshActiveToken")
	}
	if gotErr == nil {
		t.Fatalf("expected error on invalid_grant response")
	}
	sess := app.Session.Get()
	if sess == nil || sess.AccessToken != "acc_keep" {
		t.Fatalf("expected existing token to remain untouched on error, got %+v", sess)
	}
}

func TestRunTokenRefreshLoop_StartupAndPeriodic(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":          0,
			"access_token":  "acc_loop",
			"refresh_token": "ref_loop",
			"expires_in":    7200,
			"seq":           n,
		})
	}))
	defer srv.Close()

	var app *AppState
	harness := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		app = NewAppState(cx)
		return core.View{}
	})

	seedTestAccount(app, "ou_loop_1", "cli_loop_app", "sec_loop_app", models.UserSession{
		TokenType:    models.TokenTypeUserAccess,
		AccessToken:  "acc_init",
		RefreshToken: "ref_init",
		User:         &models.UserInfo{OpenID: "ou_loop_1", Name: "测试用户"},
	})
	app.Client.SetBaseURL(srv.URL)

	ctx, cancel := context.WithCancel(context.Background())
	var loopExited atomic.Bool
	go func() {
		app.runTokenRefreshLoop(ctx, 25*time.Millisecond, true)
		loopExited.Store(true)
	}()

	if !settleUntil(harness, 5*time.Second, func() bool { return calls.Load() >= 3 }) {
		t.Fatalf("expected startup + periodic refreshes (>=3 calls), got %d", calls.Load())
	}
	cancel()

	if !settleUntil(harness, 2*time.Second, loopExited.Load) {
		t.Fatalf("runTokenRefreshLoop did not exit on cancel")
	}
}
