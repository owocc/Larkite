package state

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/larkite/larkite/internal/models"
)

const defaultTokenRefreshInterval = 30 * time.Minute

// StartTokenRefresh starts the background 30-minute token refresh loop.
// When refreshImmediately is true, it triggers an immediate refresh on startup.
func (s *AppState) StartTokenRefresh(refreshImmediately bool) {
	if s == nil || s.disposed.Load() || s.RootScope == nil {
		return
	}
	s.tokenRefreshLoopMu.Lock()
	if s.tokenRefreshCancel != nil {
		s.tokenRefreshLoopMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.tokenRefreshCancel = cancel
	s.tokenRefreshLoopMu.Unlock()

	go s.runTokenRefreshLoop(ctx, defaultTokenRefreshInterval, refreshImmediately)
}

// StopTokenRefresh stops the background token refresh loop.
func (s *AppState) StopTokenRefresh() {
	if s == nil {
		return
	}
	s.tokenRefreshLoopMu.Lock()
	cancel := s.tokenRefreshCancel
	s.tokenRefreshCancel = nil
	s.tokenRefreshLoopMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// RestartTokenRefresh stops and restarts the background token refresh loop.
func (s *AppState) RestartTokenRefresh(refreshImmediately bool) {
	s.StopTokenRefresh()
	s.StartTokenRefresh(refreshImmediately)
}

func (s *AppState) runTokenRefreshLoop(ctx context.Context, interval time.Duration, refreshImmediately bool) {
	if refreshImmediately {
		if err := s.RefreshActiveToken(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[Larkite][Auth] startup token refresh failed: %v", err)
		}
	}

	if interval <= 0 {
		interval = defaultTokenRefreshInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.RefreshActiveToken(ctx); err != nil && ctx.Err() == nil {
				log.Printf("[Larkite][Auth] periodic token refresh failed: %v", err)
			}
		}
	}
}

type tokenRefreshSnapshot struct {
	accountID string
	session   *models.UserSession
	appID     string
	appSecret string
	brand     models.LarkBrand
}

// RefreshActiveToken refreshes the active account's access token under tokenRefreshMu.
func (s *AppState) RefreshActiveToken(ctx context.Context) error {
	if s == nil || s.disposed.Load() || s.RootScope == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}

	s.tokenRefreshMu.Lock()
	defer s.tokenRefreshMu.Unlock()

	if s.disposed.Load() || ctx.Err() != nil {
		return ctx.Err()
	}

	snapCh := make(chan tokenRefreshSnapshot, 1)
	s.RootScope.Post(func() {
		var snap tokenRefreshSnapshot
		snap.accountID = s.ActiveAccountID.Get()
		if sess := s.Session.Get(); sess != nil {
			cp := *sess
			snap.session = &cp
		}

		cfg := s.Config.Get()
		snap.appID = cfg.AppID
		snap.appSecret = cfg.AppSecret
		snap.brand = cfg.EffectiveBrand()

		for _, acc := range s.Accounts.Get() {
			if acc.ID != snap.accountID {
				continue
			}
			snap.brand = acc.EffectiveBrand()
			if acc.Config.AppID != "" {
				snap.appID = acc.Config.AppID
			}
			if acc.Config.AppSecret != "" {
				snap.appSecret = acc.Config.AppSecret
			}
			if acc.CredentialID != "" {
				if cred, ok := s.FindCredential(acc.CredentialID); ok {
					snap.brand = cred.EffectiveBrand()
					if cred.AppID != "" {
						snap.appID = cred.AppID
					}
					if cred.AppSecret != "" {
						snap.appSecret = cred.AppSecret
					}
				}
			}
			break
		}
		snapCh <- snap
	})

	var snap tokenRefreshSnapshot
	select {
	case <-ctx.Done():
		return ctx.Err()
	case snap = <-snapCh:
	}

	if snap.accountID == "" || snap.session == nil || snap.session.AccessToken == "" {
		return nil
	}
	if snap.session.TokenType == models.TokenTypeDirect {
		return nil
	}
	if snap.appID == "" || snap.appSecret == "" {
		return errors.New("缺少 App ID 或 App Secret，无法刷新 Token")
	}

	reqCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	if s.Client.Brand() != snap.brand {
		s.Client.SetBrand(snap.brand)
	}

	updated := *snap.session
	switch snap.session.TokenType {
	case models.TokenTypeTenantAccess:
		token, expire, err := s.Client.FetchTenantAccessToken(reqCtx, snap.appID, snap.appSecret)
		if err != nil {
			return err
		}
		if expire <= 0 {
			expire = 7140
		}
		expiresAt := time.Now().Add(time.Duration(expire) * time.Second)
		updated.AccessToken = token
		updated.ExpiresAt = &expiresAt
	default:
		if snap.session.RefreshToken == "" {
			return errors.New("缺少 refresh_token，无法自动续签，请重新授权并确认已授予 offline_access 权限")
		}
		resp, err := s.Client.RefreshUserAccessToken(reqCtx, snap.appID, snap.appSecret, snap.session.RefreshToken)
		if err != nil {
			return err
		}
		expiresAt := time.Now().Add(time.Duration(resp.FinalExpiresIn()) * time.Second)
		updated.AccessToken = resp.FinalAccessToken()
		updated.ExpiresAt = &expiresAt
		if nextRefresh := resp.FinalRefreshToken(); nextRefresh != "" {
			updated.RefreshToken = nextRefresh
		}
	}

	appliedCh := make(chan struct{}, 1)
	s.RootScope.Post(func() {
		defer func() { appliedCh <- struct{}{} }()
		if s.disposed.Load() || s.ActiveAccountID.Get() != snap.accountID {
			return
		}
		sessCopy := updated
		s.Session.Set(&sessCopy)

		accounts := append([]models.AccountSession(nil), s.Accounts.Get()...)
		var updatedAcc *models.AccountSession
		for i := range accounts {
			if accounts[i].ID == snap.accountID {
				accounts[i].Session = sessCopy
				accounts[i].LastActiveAt = time.Now()
				cp := accounts[i]
				updatedAcc = &cp
				break
			}
		}
		if updatedAcc != nil {
			s.Accounts.Set(accounts)
			s.Store.SaveAccounts(accounts, snap.accountID)
			if ac := s.activeAccountCache(); ac != nil {
				_ = ac.SaveAccountProfile(*updatedAcc)
			}
		}
		s.PollError.Set("")
		log.Printf("[Larkite][Auth] token refreshed for account=%s type=%s", snap.accountID, updated.TokenType)
	})

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-appliedCh:
	}
	return nil
}
