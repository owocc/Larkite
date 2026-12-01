package state

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/services"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// AppState holds the reactive application state and orchestrates Feishu API calls.
type AppState struct {
	RootScope *core.Scope
	Client    *services.FeishuClient
	OAuthSrv  *services.OAuthCallbackServer
	Store     *services.ConfigStore
	Cache     *services.CacheManager
	LinkCache *services.LinkPreviewStore
	Notifier  *services.Notifier
	Toaster   *ui.Toaster
	Theme     theme.Colors

	// Auth & Config
	Config                 *core.Signal[models.AppConfig]
	Credentials            *core.Signal[[]models.AppCredential]
	NetworkConfig          *core.Signal[models.NetworkConfig]
	Session                *core.Signal[*models.UserSession]
	Accounts               *core.Signal[[]models.AccountSession]
	ActiveAccountID        *core.Signal[string]
	ThemeMode              *core.Signal[services.ThemeMode]
	ThemePreset            *core.Signal[string]
	AccentColor            *core.Signal[string]
	ActiveWallpaperID      *core.Signal[string]
	CustomWallpapers       *core.Signal[[]models.WallpaperItem]
	WallpaperConfig        *core.Signal[models.WallpaperConfig]
	PowerSavingConfig      *core.Signal[models.PowerSavingConfig]
	GeneralConfig          *core.Signal[models.GeneralConfig]
	ChatStyleConfig        *core.Signal[models.ChatStyleConfig]
	DeveloperConfig        *core.Signal[models.DeveloperConfig]
	CacheConfig            *core.Signal[models.CacheConfig]
	CacheStats             *core.Signal[models.TotalCacheStats]
	PollingConfig          *core.Signal[models.PollingConfig]
	NotificationConfig     *core.Signal[models.NotificationConfig]
	NotificationPermission *core.Signal[core.NotificationPermission]
	IsAddingAccount        *core.Signal[bool]
	IsAuthenticating       *core.Signal[bool]
	IsLocalServerRunning   *core.Signal[bool]
	AuthError              *core.Signal[string]
	AuthStatusMessage      *core.Signal[string]

	// Navigation & Overlays
	ShowSettings       *core.Signal[bool]
	ShowDebug          *core.Signal[bool]
	ShowInspector      *core.Signal[bool]
	RightPanelMode     *core.Signal[string]
	ShowAddChatDialog  *core.Signal[bool]
	ActiveMediaPreview *core.Signal[*models.MediaPreview]
	SidebarOpen        *core.Signal[bool]
	SidebarWidth       *core.Signal[core.Points]
	SidebarCollapsed   *core.Signal[bool]

	// Chats
	Chats         *core.Signal[[]models.ChatItem]
	SelectedChat  *core.Signal[*models.ChatItem]
	IsLoadingChat *core.Signal[bool]
	ChatError     *core.Signal[string]
	SearchQuery   *core.Signal[string]
	FilterMode    *core.Signal[models.ChatFilterMode]
	ChatPageToken *core.Signal[string]
	HasMoreChats  *core.Signal[bool]
	UnreadCounts  *core.Signal[map[string]int]

	// Polling status
	LastPollAt *core.Signal[time.Time]
	IsPolling  *core.Signal[bool]
	PollError  *core.Signal[string]

	// Messages
	Messages          *core.Signal[[]models.MessageItem]
	IsLoadingMessages *core.Signal[bool]
	MessageError      *core.Signal[string]
	MessagePageToken  *core.Signal[string]
	HasMoreMessages   *core.Signal[bool]
	IsSendingMessage  *core.Signal[bool]
	ReplyingTo        *core.Signal[*models.MessageItem]
	LastMessages      *core.Signal[map[string]models.MessageItem]
	msgCacheMu        sync.RWMutex
	actionLogf        func(format string, args ...any)
	msgCache          map[string]map[string][]models.MessageItem
	messageLoadSeq    atomic.Uint64

	// Members & User Search
	ChatMembers      *core.Signal[[]models.ChatMemberItem]
	ChatMemberTotal  *core.Signal[int]
	IsLoadingMembers *core.Signal[bool]
	MemberNameIndex  *core.Signal[map[string]string]
	SearchedUsers    *core.Signal[[]models.SearchedUser]
	IsSearchingUsers *core.Signal[bool]

	// Message resource cache (images / stickers / videos / files)
	ResourceRev     *core.Signal[int]
	resourceMu      sync.RWMutex
	resourceCache   map[string][]byte
	resourcePaths   map[string]string
	resourceLoading map[string]bool
	resourceErr     map[string]string

	// Link preview cache (URL -> SEO metadata + thumbnail)
	LinkPreviewRev     *core.Signal[int]
	linkPreviewMu      sync.RWMutex
	linkPreviewCache   map[string]*services.LinkPreview
	linkPreviewLoading map[string]bool
	linkPreviewFailed  map[string]bool

	// Wallpaper asset cache
	wallpaperMu           sync.RWMutex
	wallpaperDataCache    map[string][]byte
	wallpaperBlurredCache map[string][]byte
	wallpaperSVGCache     map[string]cachedWallpaperSVG

	// Adaptive polling & notification dedup
	pollMu            sync.Mutex
	pollCancel        context.CancelFunc
	pollInFlight      bool
	pollBaselineReady bool
	pollConsecErrors  int
	lastChatListPoll  time.Time
	seenNotifiedMu    sync.Mutex
	seenNotifiedIDs   map[string]struct{}

	// Token refresh synchronization & background loop
	tokenRefreshMu     sync.Mutex
	tokenRefreshLoopMu sync.Mutex
	tokenRefreshCancel context.CancelFunc

	disposed    atomic.Bool
	oauthCancel context.CancelFunc
}

// NewAppState initializes reactive signals and restores persisted session/config.
func NewAppState(cx *core.Scope) *AppState {
	store := services.NewConfigStore(cx)
	creds := store.LoadCredentials()
	cfg := store.LoadConfig()
	for _, c := range creds {
		if c.IsDefault {
			cfg = c.ToAppConfig()
			break
		}
	}
	netCfg := store.LoadNetworkConfig()
	accounts, activeID := store.LoadAccounts()
	themeMode := store.LoadThemeMode()
	themePreset := store.LoadThemePreset()
	accentColor := store.LoadAccentColor()
	activeWallpaperID := store.LoadActiveWallpaperID()
	customWallpapers := store.LoadCustomWallpapers()
	wallpaperConfig := store.LoadWallpaperConfig()
	powerSavingConfig := store.LoadPowerSavingConfig()
	generalConfig := store.LoadGeneralConfig()
	chatStyleConfig := store.LoadChatStyleConfig()
	developerConfig := store.LoadDeveloperConfig()
	cacheConfig := store.LoadCacheConfig()
	pollingConfig := store.LoadPollingConfig()
	notificationConfig := store.LoadNotificationConfig()

	// Backfill immutable CredentialID bindings for legacy accounts that only stored Config.AppID.
	credsChanged := false
	accountsChanged := false
	for i := range accounts {
		if accounts[i].CredentialID == "" && accounts[i].Config.AppID != "" {
			var matchedID string
			for _, c := range creds {
				if c.AppID == accounts[i].Config.AppID {
					matchedID = c.ID
					break
				}
			}
			if matchedID == "" {
				now := time.Now()
				newCred := models.AppCredential{
					ID:          models.NewCredentialID(),
					Name:        accounts[i].Config.AppID,
					Brand:       accounts[i].EffectiveBrand(),
					AppID:       accounts[i].Config.AppID,
					AppSecret:   accounts[i].Config.AppSecret,
					RedirectURI: accounts[i].Config.RedirectURI,
					Scopes:      accounts[i].Config.Scopes,
					Port:        accounts[i].Config.Port,
					IsDefault:   len(creds) == 0,
					CreatedAt:   now,
					UpdatedAt:   now,
				}
				if newCred.Port == 0 {
					newCred.Port = 8989
				}
				if newCred.RedirectURI == "" {
					newCred.RedirectURI = "http://127.0.0.1:8989/callback"
				}
				if newCred.Scopes == "" {
					newCred.Scopes = models.DefaultScopesString()
				}
				creds = append(creds, newCred)
				matchedID = newCred.ID
				credsChanged = true
			}
			accounts[i].CredentialID = matchedID
			accountsChanged = true
		}
	}
	if credsChanged {
		store.SaveCredentials(creds)
	}
	if accountsChanged {
		store.SaveAccounts(accounts, activeID)
	}

	client := services.NewFeishuClient()
	client.SetNetworkLogEnabled(developerConfig.Enabled && developerConfig.NetworkLogEnabled)
	_ = client.UpdateNetworkConfig(netCfg)

	initialBrand := cfg.EffectiveBrand()
	var initialSession *models.UserSession
	for _, acc := range accounts {
		if acc.ID == activeID {
			sess := acc.Session
			initialSession = &sess
			if acc.Config.AppID != "" {
				cfg = acc.Config
			}
			initialBrand = acc.EffectiveBrand()
			if acc.CredentialID != "" {
				for _, c := range creds {
					if c.ID == acc.CredentialID {
						initialBrand = c.EffectiveBrand()
						break
					}
				}
			}
			break
		}
	}
	client.SetBrand(initialBrand)

	linkCache, _ := services.OpenDefaultLinkPreviewStore()
	cacheMgr, _ := services.NewCacheManager(services.ResolveCacheRootDir(cx.CacheDir()), cacheConfig)
	if cacheMgr != nil && linkCache != nil {
		cacheMgr.SetLinkPreviewDBPath(linkCache.FilePath())
	}
	notifier := services.NewNotifier(cx)

	s := &AppState{
		RootScope:              cx,
		Client:                 client,
		OAuthSrv:               services.NewOAuthCallbackServer(),
		Store:                  store,
		Cache:                  cacheMgr,
		LinkCache:              linkCache,
		Notifier:               notifier,
		Toaster:                ui.NewToaster(cx),
		Theme:                  theme.Of(cx),
		Config:                 core.NewSignal(cx, cfg),
		Credentials:            core.NewSignalFunc(cx, creds, nil),
		NetworkConfig:          core.NewSignal(cx, netCfg),
		Session:                core.NewSignal(cx, initialSession),
		Accounts:               core.NewSignalFunc(cx, accounts, nil),
		ActiveAccountID:        core.NewSignal(cx, activeID),
		ThemeMode:              core.NewSignal(cx, themeMode),
		ThemePreset:            core.NewSignal(cx, themePreset),
		AccentColor:            core.NewSignal(cx, accentColor),
		ActiveWallpaperID:      core.NewSignal(cx, activeWallpaperID),
		CustomWallpapers:       core.NewSignalFunc(cx, customWallpapers, nil),
		WallpaperConfig:        core.NewSignal(cx, wallpaperConfig),
		PowerSavingConfig:      core.NewSignal(cx, powerSavingConfig),
		GeneralConfig:          core.NewSignal(cx, generalConfig),
		ChatStyleConfig:        core.NewSignal(cx, chatStyleConfig),
		DeveloperConfig:        core.NewSignal(cx, developerConfig),
		CacheConfig:            core.NewSignal(cx, cacheConfig),
		CacheStats:             core.NewSignalFunc(cx, models.TotalCacheStats{RootDir: cacheMgr.RootDir()}, nil),
		PollingConfig:          core.NewSignal(cx, pollingConfig),
		NotificationConfig:     core.NewSignal(cx, notificationConfig),
		NotificationPermission: core.NewSignal(cx, core.NotificationsNotAsked),
		IsAddingAccount:        core.NewSignal(cx, false),
		IsAuthenticating:       core.NewSignal(cx, false),
		IsLocalServerRunning:   core.NewSignal(cx, false),
		AuthError:              core.NewSignal(cx, ""),
		AuthStatusMessage:      core.NewSignal(cx, ""),
		ShowSettings:           core.NewSignal(cx, false),
		ShowDebug:              core.NewSignal(cx, false),
		ShowInspector:          core.NewSignal(cx, false),
		RightPanelMode:         core.NewSignal(cx, "inspector"),
		ShowAddChatDialog:      core.NewSignal(cx, false),
		ActiveMediaPreview:     core.NewSignal[*models.MediaPreview](cx, nil),
		SidebarOpen:            core.NewSignal(cx, true),
		SidebarWidth:           core.NewSignal(cx, core.Points(models.ClampSidebarWidth(generalConfig.SidebarWidth))),
		SidebarCollapsed:       core.NewSignal(cx, generalConfig.SidebarCollapsed),
		Chats:                  core.NewSignalFunc(cx, []models.ChatItem(nil), nil),
		SelectedChat:           core.NewSignal[*models.ChatItem](cx, nil),
		IsLoadingChat:          core.NewSignal(cx, false),
		ChatError:              core.NewSignal(cx, ""),
		SearchQuery:            core.NewSignal(cx, ""),
		FilterMode:             core.NewSignal(cx, models.ChatFilterAll),
		ChatPageToken:          core.NewSignal(cx, ""),
		HasMoreChats:           core.NewSignal(cx, false),
		UnreadCounts:           core.NewSignalFunc(cx, map[string]int{}, nil),
		LastPollAt:             core.NewSignal(cx, time.Time{}),
		IsPolling:              core.NewSignal(cx, false),
		PollError:              core.NewSignal(cx, ""),
		Messages:               core.NewSignalFunc(cx, []models.MessageItem(nil), nil),
		IsLoadingMessages:      core.NewSignal(cx, false),
		MessageError:           core.NewSignal(cx, ""),
		MessagePageToken:       core.NewSignal(cx, ""),
		HasMoreMessages:        core.NewSignal(cx, false),
		IsSendingMessage:       core.NewSignal(cx, false),
		ReplyingTo:             core.NewSignal[*models.MessageItem](cx, nil),
		LastMessages:           core.NewSignalFunc(cx, map[string]models.MessageItem{}, nil),
		msgCache:               make(map[string]map[string][]models.MessageItem),
		ChatMembers:            core.NewSignalFunc(cx, []models.ChatMemberItem(nil), nil),
		ChatMemberTotal:        core.NewSignal(cx, 0),
		IsLoadingMembers:       core.NewSignal(cx, false),
		MemberNameIndex:        core.NewSignalFunc(cx, map[string]string{}, nil),
		SearchedUsers:          core.NewSignalFunc(cx, []models.SearchedUser(nil), nil),
		IsSearchingUsers:       core.NewSignal(cx, false),
		ResourceRev:            core.NewSignal(cx, 0),
		resourceCache:          make(map[string][]byte),
		resourcePaths:          make(map[string]string),
		resourceLoading:        make(map[string]bool),
		resourceErr:            make(map[string]string),
		LinkPreviewRev:         core.NewSignal(cx, 0),
		linkPreviewCache:       make(map[string]*services.LinkPreview),
		linkPreviewLoading:     make(map[string]bool),
		linkPreviewFailed:      make(map[string]bool),
		wallpaperDataCache:     make(map[string][]byte),
		wallpaperBlurredCache:  make(map[string][]byte),
		wallpaperSVGCache:      make(map[string]cachedWallpaperSVG),
		seenNotifiedIDs:        make(map[string]struct{}),
	}

	cx.OnNotificationPress(func(id string) {
		cx.OrderFront()
		if chatID := services.ParseNotificationChatID(id); chatID != "" {
			s.SelectChatByID(chatID)
		}
	})

	cx.Cleanup(func() {
		s.disposed.Store(true)
		s.StopPolling()
		s.StopTokenRefresh()
		if s.Notifier != nil {
			s.Notifier.Close()
		}
		if s.Cache != nil {
			_ = s.Cache.Close()
		}
		if s.LinkCache != nil {
			_ = s.LinkCache.Close()
		}
	})

	s.ApplyTheme(themeMode)
	s.rebuildEffectiveTheme()
	s.RefreshNotificationPermission()

	if initialSession != nil && initialSession.AccessToken != "" {
		s.restoreChatsOrLoad()
		s.StartPolling()
		s.StartTokenRefresh(true)
	}

	return s
}

func (s *AppState) IsLoggedIn() bool {
	sess := s.Session.Get()
	return sess != nil && sess.AccessToken != ""
}

func (s *AppState) IsDark() bool {
	switch s.ThemeMode.Get() {
	case services.ThemeDark:
		return true
	case services.ThemeLight:
		return false
	default:
		return s.RootScope.Env().Dark()
	}
}

// UpdatePowerSavingConfig updates and persists the power saving / animation settings.
func (s *AppState) UpdatePowerSavingConfig(cfg models.PowerSavingConfig) {
	s.PowerSavingConfig.Set(cfg)
	s.Store.SavePowerSavingConfig(cfg)
}

// InterfaceAnimationsEnabled reports whether UI transition animations are enabled.
func (s *AppState) InterfaceAnimationsEnabled() bool {
	return s.PowerSavingConfig.Get().InterfaceAnimations
}

// ChatAnimationsEnabled reports whether in-chat animations are enabled.
func (s *AppState) ChatAnimationsEnabled() bool {
	return s.PowerSavingConfig.Get().ChatAnimations
}

// UpdateGeneralConfig updates and persists general application preferences.
func (s *AppState) UpdateGeneralConfig(cfg models.GeneralConfig) {
	s.GeneralConfig.Set(cfg)
	s.Store.SaveGeneralConfig(cfg)
}

func isAppleOS() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "ios"
}

func (s *AppState) isApplePlatform() bool {
	if s != nil && s.RootScope != nil {
		if os := s.RootScope.Env().OS(); os != "" {
			return os == core.OSMacOS || os == core.OSIOS
		}
	}
	return isAppleOS()
}

// SurfaceMaterial returns the effective floating surface material for the current platform.
func (s *AppState) SurfaceMaterial() models.SurfaceMaterial {
	return s.GeneralConfig.Get().EffectiveMaterial(s.isApplePlatform())
}

// SetSurfaceMaterial updates and persists the floating surface material preference.
func (s *AppState) SetSurfaceMaterial(material models.SurfaceMaterial) {
	cfg := s.GeneralConfig.Get()
	cfg.Material = material
	cfg.LiquidGlass = material == models.MaterialGlass
	s.UpdateGeneralConfig(cfg)
}

// SetLiquidGlass toggles and persists the macOS Liquid Glass preference.
func (s *AppState) SetLiquidGlass(enabled bool) {
	if enabled {
		s.SetSurfaceMaterial(models.MaterialGlass)
		return
	}
	s.SetSurfaceMaterial(models.MaterialSolid)
}

// LiquidGlassEnabled reports whether macOS/iOS Liquid Glass material is active.
func (s *AppState) LiquidGlassEnabled() bool {
	return s.isApplePlatform() && s.SurfaceMaterial() == models.MaterialGlass
}

// SetPredictiveBack updates the Android predictive back preference and persists it.
func (s *AppState) SetPredictiveBack(enabled bool) {
	cfg := s.GeneralConfig.Get()
	v := enabled
	cfg.PredictiveBack = &v
	s.UpdateGeneralConfig(cfg)
}

// PredictiveBackEnabled reports whether Android predictive back is enabled (defaults to true).
func (s *AppState) PredictiveBackEnabled() bool {
	return s.GeneralConfig.Get().EffectivePredictiveBack()
}

// PrivacyModeEnabled reports whether privacy mode (hiding all names) is enabled.
func (s *AppState) PrivacyModeEnabled() bool {
	return s.GeneralConfig.Get().PrivacyMode
}

// SetPrivacyMode updates and persists the privacy mode preference.
func (s *AppState) SetPrivacyMode(enabled bool) {
	cfg := s.GeneralConfig.Get()
	cfg.PrivacyMode = enabled
	s.UpdateGeneralConfig(cfg)
}

// PrivacyHideMessagesOption reports whether hiding message texts is toggled on in settings.
func (s *AppState) PrivacyHideMessagesOption() bool {
	return s.GeneralConfig.Get().PrivacyHideMessages
}

// PrivacyHideMessagesEnabled reports whether message texts should currently be masked.
func (s *AppState) PrivacyHideMessagesEnabled() bool {
	cfg := s.GeneralConfig.Get()
	return cfg.PrivacyMode && cfg.PrivacyHideMessages
}

// SetPrivacyHideMessages updates and persists whether message texts are also hidden in privacy mode.
func (s *AppState) SetPrivacyHideMessages(enabled bool) {
	cfg := s.GeneralConfig.Get()
	cfg.PrivacyHideMessages = enabled
	s.UpdateGeneralConfig(cfg)
}

// MaskPrivacyName returns a symbol placeholder for name when privacy mode is enabled.
func (s *AppState) MaskPrivacyName(name string) string {
	if !s.PrivacyModeEnabled() {
		return name
	}
	return models.MaskPrivacyName(name)
}

// MaskPrivacyMessage returns a symbol placeholder for message text when privacy message hiding is active.
func (s *AppState) MaskPrivacyMessage(text string) string {
	if !s.PrivacyHideMessagesEnabled() {
		return text
	}
	return models.MaskPrivacyMessage(text)
}

// PrivacyHideAvatarsOption reports whether hiding all avatars is toggled on in settings.
func (s *AppState) PrivacyHideAvatarsOption() bool {
	return s.GeneralConfig.Get().PrivacyHideAvatars
}

// PrivacyHideAvatarsEnabled reports whether hiding all avatars is currently active.
func (s *AppState) PrivacyHideAvatarsEnabled() bool {
	cfg := s.GeneralConfig.Get()
	return cfg.PrivacyMode && cfg.PrivacyHideAvatars
}

// SetPrivacyHideAvatars updates and persists whether all avatars are hidden.
func (s *AppState) SetPrivacyHideAvatars(enabled bool) {
	cfg := s.GeneralConfig.Get()
	cfg.PrivacyHideAvatars = enabled
	s.UpdateGeneralConfig(cfg)
}

// PrivacyHideMessageImagesOption reports whether hiding message images is toggled on in settings.
func (s *AppState) PrivacyHideMessageImagesOption() bool {
	return s.GeneralConfig.Get().PrivacyHideMessageImages
}

// PrivacyHideMessageImagesEnabled reports whether hiding images inside messages is currently active.
func (s *AppState) PrivacyHideMessageImagesEnabled() bool {
	cfg := s.GeneralConfig.Get()
	return cfg.PrivacyMode && cfg.PrivacyHideMessageImages
}

// SetPrivacyHideMessageImages updates and persists whether images inside messages are hidden.
func (s *AppState) SetPrivacyHideMessageImages(enabled bool) {
	cfg := s.GeneralConfig.Get()
	cfg.PrivacyHideMessageImages = enabled
	s.UpdateGeneralConfig(cfg)
}

// MaskPrivacyAvatarName returns a symbol placeholder for avatar initials when either
// privacy mode or avatar hiding is enabled.
func (s *AppState) MaskPrivacyAvatarName(name string) string {
	if s.PrivacyModeEnabled() || s.PrivacyHideAvatarsEnabled() {
		return models.MaskPrivacyName(name)
	}
	return name
}

// PrivacyAvatarSource returns an empty image source when avatar hiding is enabled,
// otherwise converting url into a core.ImageSource.
func (s *AppState) PrivacyAvatarSource(url string) core.ImageSource {
	if url == "" || s.PrivacyHideAvatarsEnabled() {
		return core.ImageSource{}
	}
	return core.Src(url)
}

// CurrentSidebarWidth returns the active sidebar width in points, accounting for icon-only collapsed mode.
func (s *AppState) CurrentSidebarWidth() core.Points {
	if s.SidebarCollapsed.Get() {
		return models.CollapsedSidebarWidth
	}
	return core.Points(models.ClampSidebarWidth(float32(s.SidebarWidth.Get())))
}

// SetSidebarLayout updates the sidebar width and collapsed state, optionally persisting to GeneralConfig.
func (s *AppState) SetSidebarLayout(width core.Points, collapsed, persist bool) {
	clamped := core.Points(models.ClampSidebarWidth(float32(width)))
	s.SidebarWidth.Set(clamped)
	s.SidebarCollapsed.Set(collapsed)
	if persist {
		cfg := s.GeneralConfig.Get()
		cfg.SidebarWidth = float32(clamped)
		cfg.SidebarCollapsed = collapsed
		s.UpdateGeneralConfig(cfg)
	}
}

// SetChatMessageAlignment updates and persists the chat message alignment mode.
func (s *AppState) SetChatMessageAlignment(align models.MessageAlignment) {
	cfg := s.ChatStyleConfig.Get()
	cfg.MessageAlignment = align
	cfg = cfg.Normalize()
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// ChatMessageAlignment reports the configured chat message alignment mode.
func (s *AppState) ChatMessageAlignment() models.MessageAlignment {
	return s.ChatStyleConfig.Get().Normalize().MessageAlignment
}

// SetBubbleMode updates and persists whether messages use Bubble Mode
// (outgoing messages aligned right) or left-aligned mode.
func (s *AppState) SetBubbleMode(enabled bool) {
	if enabled {
		s.SetChatMessageAlignment(models.MessageAlignmentLeftRight)
		return
	}
	s.SetChatMessageAlignment(models.MessageAlignmentLeftOnly)
}

// BubbleMode reports whether Bubble Mode (left/right message alignment) is enabled.
func (s *AppState) BubbleMode() bool {
	return s.ChatStyleConfig.Get().BubbleMode()
}

// SetInsetLayout updates and persists whether the sidebar uses card (inset) layout.
func (s *AppState) SetInsetLayout(inset bool) {
	cfg := s.ChatStyleConfig.Get()
	cfg.InsetLayout = inset
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// CenterInsetLayout reports whether the center area (messages or settings) uses card (inset) layout.
func (s *AppState) CenterInsetLayout() bool {
	return s.ChatStyleConfig.Get().CenterInset
}

// SetCenterInsetLayout updates and persists whether the center area uses card (inset) layout.
func (s *AppState) SetCenterInsetLayout(inset bool) {
	cfg := s.ChatStyleConfig.Get()
	cfg.CenterInset = inset
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// RightPanelInsetLayout reports whether the right panel (e.g. emoji panel) uses card (inset) layout.
func (s *AppState) RightPanelInsetLayout() bool {
	return s.ChatStyleConfig.Get().RightPanelInset
}

// SetRightPanelInsetLayout updates and persists whether the right panel uses card (inset) layout.
func (s *AppState) SetRightPanelInsetLayout(inset bool) {
	cfg := s.ChatStyleConfig.Get()
	cfg.RightPanelInset = inset
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// PanelCornerRadius reports the unified corner radius in points for card-mode panels.
func (s *AppState) PanelCornerRadius() core.Points {
	return core.Points(s.ChatStyleConfig.Get().EffectivePanelCornerRadius())
}

// SetPanelCornerRadius updates and persists the unified corner radius for card-mode panels.
func (s *AppState) SetPanelCornerRadius(radius core.Points) {
	cfg := s.ChatStyleConfig.Get().Normalize()
	v := models.ClampPanelCornerRadius(float32(radius))
	cfg.PanelCornerRadius = &v
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// SidebarTabLabels reports whether sidebar bottom tabs show text labels.
func (s *AppState) SidebarTabLabels() bool {
	return s.ChatStyleConfig.Get().EffectiveSidebarTabLabels(runtime.GOOS == "android")
}

// SetSidebarTabLabels updates and persists whether sidebar bottom tabs show text labels.
func (s *AppState) SetSidebarTabLabels(enabled bool) {
	cfg := s.ChatStyleConfig.Get().Normalize()
	v := enabled
	cfg.SidebarTabLabels = &v
	s.ChatStyleConfig.Set(cfg)
	s.Store.SaveChatStyleConfig(cfg)
}

// InsetLayout reports whether the main workspace uses SidebarShellInset.
func (s *AppState) InsetLayout() bool {
	return s.ChatStyleConfig.Get().InsetLayout
}

// UpdateDeveloperConfig updates and persists developer mode settings.
func (s *AppState) UpdateDeveloperConfig(cfg models.DeveloperConfig) {
	s.DeveloperConfig.Set(cfg)
	s.Store.SaveDeveloperConfig(cfg)
	if s.Client != nil {
		s.Client.SetNetworkLogEnabled(cfg.Enabled && cfg.NetworkLogEnabled)
	}
}

// DeveloperModeEnabled reports whether developer mode is enabled in settings.
func (s *AppState) DeveloperModeEnabled() bool {
	return s.DeveloperConfig.Get().Enabled
}

// CopyRawMessageEnabled reports whether copying raw message JSON from the context menu is enabled.
func (s *AppState) CopyRawMessageEnabled() bool {
	return s.DeveloperConfig.Get().CopyRawMessageEnabled
}

// NetworkLogEnabled reports whether network logging is enabled (requires developer mode).
func (s *AppState) NetworkLogEnabled() bool {
	cfg := s.DeveloperConfig.Get()
	return cfg.Enabled && cfg.NetworkLogEnabled
}

// ActionLogEnabled reports whether operation/action logging is enabled (requires developer mode).
func (s *AppState) ActionLogEnabled() bool {
	cfg := s.DeveloperConfig.Get()
	return cfg.Enabled && cfg.ActionLogEnabled
}

// SetActionLogger overrides the sink used by LogAction (primarily for testing).
func (s *AppState) SetActionLogger(fn func(format string, args ...any)) {
	s.actionLogf = fn
}

// LogAction emits an operation log line when developer mode and action logging are enabled.
func (s *AppState) LogAction(format string, args ...any) {
	if !s.ActionLogEnabled() {
		return
	}
	logf := s.actionLogf
	if logf == nil {
		logf = log.Printf
	}
	logf(format, args...)
}

func (s *AppState) ApplyTheme(mode services.ThemeMode) {
	s.ThemeMode.Set(mode)
	s.Store.SaveThemeMode(mode)
	switch mode {
	case services.ThemeLight:
		s.RootScope.SetAppearance(core.AppearanceLight)
	case services.ThemeDark:
		s.RootScope.SetAppearance(core.AppearanceDark)
	default:
		s.RootScope.SetAppearance(core.AppearanceSystem)
	}
}

// ApplyThemePreset applies a built-in theme preset (such as Larkite default or
// an official Telegram Desktop theme) and persists the selection.
func (s *AppState) ApplyThemePreset(id string) {
	preset := theme.PresetByID(id)
	s.ThemePreset.Set(preset.ID)
	s.Store.SaveThemePreset(preset.ID)
	s.rebuildEffectiveTheme()
	if preset.ID != theme.PresetDefault {
		if preset.IsDark {
			s.ApplyTheme(services.ThemeDark)
		} else {
			s.ApplyTheme(services.ThemeLight)
		}
	}
}

// ApplyAccentColor overrides the primary/accent color on top of the active theme preset.
// Passing an empty string resets to the active theme preset's default accent color.
func (s *AppState) ApplyAccentColor(hex string) {
	normalized := ""
	if hex != "" {
		if c, ok := theme.ParseHexColor(hex); ok {
			normalized = theme.FormatHex(c)
		}
	}
	s.AccentColor.Set(normalized)
	s.Store.SaveAccentColor(normalized)
	s.rebuildEffectiveTheme()
}

func (s *AppState) rebuildEffectiveTheme() {
	preset := theme.PresetByID(s.ThemePreset.Get())
	th := preset.Theme
	if hex := s.AccentColor.Get(); hex != "" {
		if c, ok := theme.ParseHexColor(hex); ok {
			th = theme.ApplyAccentOverride(th, c)
		}
	}
	s.RootScope.SetTheme(th)
}

func (s *AppState) Notify(title, body string, toastType ui.ToastType) {
	s.Toaster.Show(ui.ToastContent{
		Title:       title,
		Description: body,
		Type:        toastType,
		Duration:    4 * time.Second,
	})
}

func (s *AppState) SaveConfig(cfg models.AppConfig) {
	s.Config.Set(cfg)
	s.Store.SaveConfig(cfg)
}

// DefaultCredential returns the default application credential, if any exist.
func (s *AppState) DefaultCredential() (models.AppCredential, bool) {
	creds := s.Credentials.Get()
	for _, c := range creds {
		if c.IsDefault {
			return c, true
		}
	}
	if len(creds) > 0 {
		return creds[0], true
	}
	return models.AppCredential{}, false
}

// FindCredential looks up a saved application credential by ID.
func (s *AppState) FindCredential(id string) (models.AppCredential, bool) {
	if id == "" {
		return models.AppCredential{}, false
	}
	for _, c := range s.Credentials.Get() {
		if c.ID == id {
			return c, true
		}
	}
	return models.AppCredential{}, false
}

// CredentialDisplayName returns a human-readable label for a bound credential ID.
func (s *AppState) CredentialDisplayName(id string) string {
	if id == "" {
		return ""
	}
	if c, ok := s.FindCredential(id); ok {
		return c.DisplayName()
	}
	return id
}

// AccountsBoundToCredential returns all saved accounts bound to the given credential ID.
func (s *AppState) AccountsBoundToCredential(credID string) []models.AccountSession {
	if credID == "" {
		return nil
	}
	var out []models.AccountSession
	for _, acc := range s.Accounts.Get() {
		if acc.CredentialID == credID {
			out = append(out, acc)
		}
	}
	return out
}

// SaveCredential creates or updates an application credential and persists it.
func (s *AppState) SaveCredential(cred models.AppCredential) models.AppCredential {
	now := time.Now()
	cred.Brand = models.ParseBrand(string(cred.Brand))
	if cred.Port == 0 {
		cred.Port = 8989
	}
	if cred.RedirectURI == "" {
		cred.RedirectURI = "http://127.0.0.1:8989/callback"
	}
	if cred.Scopes == "" {
		cred.Scopes = models.DefaultScopesString()
	}
	cred.UpdatedAt = now

	creds := append([]models.AppCredential(nil), s.Credentials.Get()...)
	if cred.ID == "" {
		cred.ID = models.NewCredentialID()
		cred.CreatedAt = now
		if len(creds) == 0 {
			cred.IsDefault = true
		}
		if cred.IsDefault {
			for i := range creds {
				creds[i].IsDefault = false
			}
		}
		creds = append(creds, cred)
	} else {
		found := false
		for i := range creds {
			if creds[i].ID == cred.ID {
				cred.CreatedAt = creds[i].CreatedAt
				creds[i] = cred
				found = true
				break
			}
		}
		if !found {
			cred.CreatedAt = now
			creds = append(creds, cred)
		}
		if cred.IsDefault {
			for i := range creds {
				creds[i].IsDefault = creds[i].ID == cred.ID
			}
		}
	}

	// Guarantee one default credential when list is non-empty.
	hasDefault := false
	for _, c := range creds {
		if c.IsDefault {
			hasDefault = true
			break
		}
	}
	if !hasDefault && len(creds) > 0 {
		creds[0].IsDefault = true
		if creds[0].ID == cred.ID {
			cred.IsDefault = true
		}
	}

	s.Credentials.Set(creds)
	s.Store.SaveCredentials(creds)
	if cred.IsDefault {
		s.Config.Set(cred.ToAppConfig())
		if !s.IsLoggedIn() {
			s.Client.SetBrand(cred.EffectiveBrand())
		}
	}
	if activeID := s.ActiveAccountID.Get(); activeID != "" {
		accounts := append([]models.AccountSession(nil), s.Accounts.Get()...)
		updated := false
		for i := range accounts {
			if accounts[i].CredentialID == cred.ID {
				accounts[i].Brand = cred.EffectiveBrand()
				accounts[i].Config.Brand = cred.EffectiveBrand()
				updated = true
				if accounts[i].ID == activeID {
					s.Client.SetBrand(cred.EffectiveBrand())
				}
			}
		}
		if updated {
			s.Accounts.Set(accounts)
			s.Store.SaveAccounts(accounts, activeID)
		}
	}
	return cred
}

// SetDefaultCredential marks the given credential ID as the default credential.
func (s *AppState) SetDefaultCredential(credID string) {
	creds := append([]models.AppCredential(nil), s.Credentials.Get()...)
	var defaultCfg *models.AppConfig
	for i := range creds {
		creds[i].IsDefault = creds[i].ID == credID
		if creds[i].IsDefault {
			cfg := creds[i].ToAppConfig()
			defaultCfg = &cfg
		}
	}
	s.Credentials.Set(creds)
	s.Store.SaveCredentials(creds)
	if defaultCfg != nil {
		s.Config.Set(*defaultCfg)
		if !s.IsLoggedIn() {
			s.Client.SetBrand(defaultCfg.EffectiveBrand())
		}
	}
}

// DeleteCredential deletes a credential only if no accounts are bound to it.
func (s *AppState) DeleteCredential(credID string) error {
	bound := s.AccountsBoundToCredential(credID)
	if len(bound) > 0 {
		return fmt.Errorf("该应用凭证已绑定 %d 个账号，无法直接删除", len(bound))
	}
	s.removeCredentialOnly(credID)
	return nil
}

// ForceDeleteCredential logs out all accounts bound to credID and deletes the credential.
func (s *AppState) ForceDeleteCredential(credID string) {
	activeID := s.ActiveAccountID.Get()
	activeRemoved := false

	var remainingAccounts []models.AccountSession
	for _, acc := range s.Accounts.Get() {
		if acc.CredentialID == credID {
			if acc.ID == activeID {
				activeRemoved = true
			}
			continue
		}
		remainingAccounts = append(remainingAccounts, acc)
	}

	s.Accounts.Set(remainingAccounts)
	if activeRemoved {
		s.SelectedChat.Set(nil)
		s.Chats.Set(nil)
		s.Messages.Set(nil)
		if len(remainingAccounts) > 0 {
			s.SwitchAccount(remainingAccounts[0].ID)
		} else {
			s.ActiveAccountID.Set("")
			s.Session.Set(nil)
			s.Store.SaveAccounts(nil, "")
			s.Client.SetBrand(s.Config.Get().EffectiveBrand())
		}
	} else {
		s.Store.SaveAccounts(remainingAccounts, activeID)
	}

	s.removeCredentialOnly(credID)
}

func (s *AppState) removeCredentialOnly(credID string) {
	var remaining []models.AppCredential
	wasDefault := false
	for _, c := range s.Credentials.Get() {
		if c.ID == credID {
			wasDefault = c.IsDefault
			continue
		}
		remaining = append(remaining, c)
	}
	if wasDefault && len(remaining) > 0 {
		remaining[0].IsDefault = true
	}
	s.Credentials.Set(remaining)
	s.Store.SaveCredentials(remaining)
	s.Store.DeleteCredentialSecret(credID)
	if len(remaining) > 0 {
		for _, c := range remaining {
			if c.IsDefault {
				s.Config.Set(c.ToAppConfig())
				break
			}
		}
	} else {
		s.Config.Set(models.DefaultAppConfig())
	}
}

// EnsureCredentialForConfig resolves an existing credential by ID or (AppID, Brand), or creates a new one.
func (s *AppState) EnsureCredentialForConfig(cfg models.AppConfig, preferredCredID string) models.AppCredential {
	brand := cfg.EffectiveBrand()
	if preferredCredID != "" {
		if c, ok := s.FindCredential(preferredCredID); ok && (cfg.AppID == "" || c.AppID == cfg.AppID) {
			return c
		}
	}
	if cfg.AppID != "" {
		for _, c := range s.Credentials.Get() {
			if c.AppID == cfg.AppID && c.EffectiveBrand() == brand {
				return c
			}
		}
		return s.SaveCredential(models.AppCredential{
			Name:        cfg.AppID,
			Brand:       brand,
			AppID:       cfg.AppID,
			AppSecret:   cfg.AppSecret,
			RedirectURI: cfg.RedirectURI,
			Scopes:      cfg.Scopes,
			Port:        cfg.Port,
			IsDefault:   len(s.Credentials.Get()) == 0,
		})
	}
	return models.AppCredential{}
}

// SaveNetworkConfig validates, applies, and persists the unified HTTP network & proxy settings.
func (s *AppState) SaveNetworkConfig(cfg models.NetworkConfig) error {
	if err := s.Client.UpdateNetworkConfig(cfg); err != nil {
		return err
	}
	s.NetworkConfig.Set(cfg)
	s.Store.SaveNetworkConfig(cfg)
	return nil
}

// FilteredChats returns chats matching the current SearchQuery and FilterMode.
func (s *AppState) FilteredChats() []models.ChatItem {
	all := s.Chats.Get()
	mode := s.FilterMode.Get()
	query := strings.TrimSpace(strings.ToLower(s.SearchQuery.Get()))

	out := make([]models.ChatItem, 0, len(all))
	for _, c := range all {
		switch mode {
		case models.ChatFilterP2P:
			if !c.IsP2P() {
				continue
			}
		case models.ChatFilterGroup:
			if c.IsP2P() {
				continue
			}
		case models.ChatFilterInternal:
			if c.IsP2P() || c.External {
				continue
			}
		case models.ChatFilterExternal:
			if !c.External {
				continue
			}
		}

		if query != "" {
			haystack := strings.ToLower(c.Name + " " + c.Description + " " + c.ChatID)
			if !strings.Contains(haystack, query) {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

// StartOAuthLogin starts the local callback server and opens the Feishu OAuth page.
func (s *AppState) StartOAuthLogin(cfg models.AppConfig) {
	s.StartOAuthLoginWithCredential(cfg, "")
}

// StartOAuthLoginWithCredential starts OAuth login bound to the given credential ID (or resolves/creates one).
func (s *AppState) StartOAuthLoginWithCredential(cfg models.AppConfig, credID string) {
	if cfg.AppID == "" || cfg.AppSecret == "" {
		s.AuthError.Set("请先输入 App ID 和 App Secret")
		return
	}
	if cfg.Port == 0 {
		cfg.Port = 8989
	}
	if cfg.RedirectURI == "" {
		cfg.RedirectURI = "http://127.0.0.1:8989/callback"
	}
	if cfg.Scopes == "" {
		cfg.Scopes = models.DefaultScopesString()
	}
	cred := s.EnsureCredentialForConfig(cfg, credID)
	brand := cfg.EffectiveBrand()
	if cred.ID != "" {
		brand = cred.EffectiveBrand()
		cfg.Brand = brand
	}
	s.Client.SetBrand(brand)
	s.SaveConfig(cfg)

	authURL := s.Client.BuildAuthorizeURL(cfg.AppID, cfg.RedirectURI, cfg.Scopes, "larkite")
	s.IsAuthenticating.Set(true)
	s.IsLocalServerRunning.Set(true)
	s.AuthError.Set("")
	s.AuthStatusMessage.Set("正在打开浏览器进行飞书授权，本地回调监听已启动...")

	s.RootScope.OpenURL(authURL, nil)

	if s.oauthCancel != nil {
		s.oauthCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	s.oauthCancel = cancel

	go func() {
		code, err := s.OAuthSrv.ListenForCode(ctx, cfg.Port)
		s.RootScope.Post(func() {
			s.IsLocalServerRunning.Set(false)
			if err != nil {
				if ctx.Err() == nil {
					s.AuthError.Set(err.Error())
					s.IsAuthenticating.Set(false)
					s.AuthStatusMessage.Set("")
				}
				return
			}
			s.HandleAuthCodeWithCredential(code, cfg, cred.ID)
		})
	}()
}

// StartDeviceFlowLogin initiates OAuth 2.0 Device Flow (no Redirect URI required).
func (s *AppState) StartDeviceFlowLogin(cfg models.AppConfig) {
	s.StartDeviceFlowLoginWithCredential(cfg, "")
}

// StartDeviceFlowLoginWithCredential initiates OAuth 2.0 Device Flow bound to the given credential ID.
func (s *AppState) StartDeviceFlowLoginWithCredential(cfg models.AppConfig, credID string) {
	if cfg.AppID == "" || cfg.AppSecret == "" {
		s.AuthError.Set("请先输入 App ID 和 App Secret")
		return
	}
	if cfg.Scopes == "" {
		cfg.Scopes = models.DefaultScopesString()
	}
	cred := s.EnsureCredentialForConfig(cfg, credID)
	brand := cfg.EffectiveBrand()
	if cred.ID != "" {
		brand = cred.EffectiveBrand()
		cfg.Brand = brand
	}
	s.Client.SetBrand(brand)
	s.SaveConfig(cfg)

	s.IsAuthenticating.Set(true)
	s.AuthError.Set("")
	s.AuthStatusMessage.Set("正在请求设备授权码...")

	if s.oauthCancel != nil {
		s.oauthCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	s.oauthCancel = cancel

	go func() {
		devResp, err := s.Client.RequestDeviceAuthorization(ctx, cfg.AppID, cfg.AppSecret, cfg.Scopes)
		if err != nil {
			s.RootScope.Post(func() {
				s.AuthError.Set("设备授权失败: " + err.Error())
				s.IsAuthenticating.Set(false)
				s.AuthStatusMessage.Set("")
			})
			return
		}

		verifyURL := devResp.VerificationURIComplete
		if verifyURL == "" {
			verifyURL = devResp.VerificationURI
		}

		s.RootScope.Post(func() {
			s.AuthStatusMessage.Set("请在浏览器中完成飞书设备授权，授权码: " + devResp.UserCode)
			s.RootScope.OpenURL(verifyURL, nil)
		})

		interval := time.Duration(devResp.Interval) * time.Second
		if interval < 3*time.Second {
			interval = 5 * time.Second
		}

		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}

			tokenResp, pending, slowDown, pollErr := s.Client.PollDeviceToken(ctx, cfg.AppID, cfg.AppSecret, devResp.DeviceCode)
			if pollErr != nil {
				s.RootScope.Post(func() {
					s.AuthError.Set("设备授权失败: " + pollErr.Error())
					s.IsAuthenticating.Set(false)
					s.AuthStatusMessage.Set("")
				})
				return
			}
			if slowDown {
				interval += 5 * time.Second
				continue
			}
			if pending {
				continue
			}

			accessToken := tokenResp.FinalAccessToken()
			expiresAt := time.Now().Add(time.Duration(tokenResp.FinalExpiresIn()) * time.Second)
			sess := models.UserSession{
				TokenType:    models.TokenTypeUserAccess,
				AccessToken:  accessToken,
				RefreshToken: tokenResp.FinalRefreshToken(),
				ExpiresAt:    &expiresAt,
			}
			if user, err := s.Client.FetchUserInfo(ctx, accessToken); err == nil {
				sess.User = user
			}
			s.RootScope.Post(func() {
				s.completeLogin(sess, cfg, cred.ID)
			})
			return
		}
	}()
}

// CancelOAuthLogin stops the local callback server or device flow polling and resets auth state.
func (s *AppState) CancelOAuthLogin() {
	if s.oauthCancel != nil {
		s.oauthCancel()
		s.oauthCancel = nil
	}
	s.OAuthSrv.Stop()
	s.IsLocalServerRunning.Set(false)
	s.IsAuthenticating.Set(false)
	s.AuthStatusMessage.Set("")
}

// HandleAuthCode extracts a code from raw input/URL and exchanges it for a token.
func (s *AppState) HandleAuthCode(rawInput string, cfg models.AppConfig) {
	s.HandleAuthCodeWithCredential(rawInput, cfg, "")
}

// HandleAuthCodeWithCredential exchanges an auth code and binds the resulting session to credID.
func (s *AppState) HandleAuthCodeWithCredential(rawInput string, cfg models.AppConfig, credID string) {
	s.OAuthSrv.Stop()
	s.IsLocalServerRunning.Set(false)

	code := ExtractAuthCode(rawInput)
	if code == "" {
		s.AuthError.Set("未能提取到有效的 authorization code")
		s.IsAuthenticating.Set(false)
		return
	}
	if cfg.AppID == "" || cfg.AppSecret == "" {
		s.AuthError.Set("请先配置 App ID 和 App Secret")
		s.IsAuthenticating.Set(false)
		return
	}
	cred := s.EnsureCredentialForConfig(cfg, credID)
	brand := cfg.EffectiveBrand()
	if cred.ID != "" {
		brand = cred.EffectiveBrand()
		cfg.Brand = brand
	}
	s.Client.SetBrand(brand)

	s.IsAuthenticating.Set(true)
	s.AuthError.Set("")
	s.AuthStatusMessage.Set("获取授权码成功，正在换取 Access Token...")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()

		resp, err := s.Client.FetchUserAccessToken(ctx, cfg.AppID, cfg.AppSecret, code, cfg.RedirectURI)
		if err != nil {
			s.RootScope.Post(func() {
				s.AuthError.Set(err.Error())
				s.IsAuthenticating.Set(false)
				s.AuthStatusMessage.Set("")
			})
			return
		}

		accessToken := resp.FinalAccessToken()
		expiresAt := time.Now().Add(time.Duration(resp.FinalExpiresIn()) * time.Second)
		sess := models.UserSession{
			TokenType:    models.TokenTypeUserAccess,
			AccessToken:  accessToken,
			RefreshToken: resp.FinalRefreshToken(),
			ExpiresAt:    &expiresAt,
		}

		if user, err := s.Client.FetchUserInfo(ctx, accessToken); err == nil {
			sess.User = user
		}

		s.RootScope.Post(func() {
			s.completeLogin(sess, cfg, cred.ID)
		})
	}()
}

// LoginWithAppCredentials authenticates as an internal app (tenant_access_token).
func (s *AppState) LoginWithAppCredentials(appID, appSecret string) {
	s.LoginWithAppCredentialsAndID(appID, appSecret, "")
}

// LoginWithAppCredentialsAndID authenticates as an internal app bound to credID.
func (s *AppState) LoginWithAppCredentialsAndID(appID, appSecret, credID string) {
	brand := s.Config.Get().EffectiveBrand()
	if credID != "" {
		if c, ok := s.FindCredential(credID); ok {
			brand = c.EffectiveBrand()
		}
	}
	s.LoginWithAppCredentialsWithBrand(appID, appSecret, credID, brand)
}

// LoginWithAppCredentialsWithBrand authenticates as an internal app using the specified platform brand and credID.
func (s *AppState) LoginWithAppCredentialsWithBrand(appID, appSecret, credID string, brand models.LarkBrand) {
	appID = strings.TrimSpace(appID)
	appSecret = strings.TrimSpace(appSecret)
	if appID == "" || appSecret == "" {
		s.AuthError.Set("App ID 与 App Secret 不能为空")
		return
	}

	cfg := s.Config.Get()
	cfg.Brand = models.ParseBrand(string(brand))
	cfg.AppID = appID
	cfg.AppSecret = appSecret
	cred := s.EnsureCredentialForConfig(cfg, credID)
	if cred.ID != "" {
		cfg.Brand = cred.EffectiveBrand()
	}
	s.Client.SetBrand(cfg.EffectiveBrand())
	s.SaveConfig(cfg)

	s.IsAuthenticating.Set(true)
	s.AuthError.Set("")
	s.AuthStatusMessage.Set("正在获取 Tenant Access Token...")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		token, expire, err := s.Client.FetchTenantAccessToken(ctx, appID, appSecret)
		if err != nil {
			s.RootScope.Post(func() {
				s.AuthError.Set(err.Error())
				s.IsAuthenticating.Set(false)
				s.AuthStatusMessage.Set("")
			})
			return
		}

		expiresAt := time.Now().Add(time.Duration(expire) * time.Second)
		sess := models.UserSession{
			TokenType:   models.TokenTypeTenantAccess,
			AccessToken: token,
			ExpiresAt:   &expiresAt,
		}
		s.RootScope.Post(func() {
			s.completeLogin(sess, cfg, cred.ID)
		})
	}()
}

// LoginWithDirectToken verifies and logs in using a pasted user or tenant token.
func (s *AppState) LoginWithDirectToken(token string, tokenType models.TokenType) {
	s.LoginWithDirectTokenWithBrand(token, tokenType, s.Config.Get().EffectiveBrand())
}

// LoginWithDirectTokenWithBrand verifies and logs in using a pasted token against the specified platform brand.
func (s *AppState) LoginWithDirectTokenWithBrand(token string, tokenType models.TokenType, brand models.LarkBrand) {
	token = strings.TrimSpace(token)
	if token == "" {
		s.AuthError.Set("Token 不能为空")
		return
	}

	normalizedBrand := models.ParseBrand(string(brand))
	s.Client.SetBrand(normalizedBrand)

	s.IsAuthenticating.Set(true)
	s.AuthError.Set("")
	s.AuthStatusMessage.Set("正在验证 Token 并拉取会话...")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		sess := models.UserSession{
			TokenType:   tokenType,
			AccessToken: token,
		}
		if tokenType == models.TokenTypeUserAccess || tokenType == models.TokenTypeDirect {
			if user, err := s.Client.FetchUserInfo(ctx, token); err == nil {
				sess.User = user
			}
		}

		if _, err := s.Client.FetchChatList(ctx, token, "ByActiveTimeDesc", "", 5, tokenType != models.TokenTypeTenantAccess); err != nil {
			s.RootScope.Post(func() {
				s.AuthError.Set("Token 验证失败: " + err.Error())
				s.IsAuthenticating.Set(false)
				s.AuthStatusMessage.Set("")
			})
			return
		}

		s.RootScope.Post(func() {
			s.completeLogin(sess, models.AppConfig{Brand: normalizedBrand}, "")
		})
	}()
}

func (s *AppState) completeLogin(sess models.UserSession, cfg models.AppConfig, credID string) {
	if credID == "" && cfg.AppID != "" {
		credID = s.EnsureCredentialForConfig(cfg, "").ID
	}
	brand := cfg.EffectiveBrand()
	if credID != "" {
		if boundCred, ok := s.FindCredential(credID); ok {
			brand = boundCred.EffectiveBrand()
		}
	}
	cfg.Brand = brand

	accountID := "app_" + cfg.AppID
	name := "飞书应用"
	var enName, avatar, email, mobile, tenantKey string

	if sess.User != nil {
		if sess.User.OpenID != "" {
			accountID = sess.User.OpenID
		} else if sess.User.UserID != "" {
			accountID = sess.User.UserID
		}
		name = sess.User.DisplayName()
		enName = sess.User.EnName
		avatar = sess.User.BestAvatarURL()
		email = sess.User.Email
		mobile = sess.User.Mobile
		tenantKey = sess.User.TenantKey
	} else if accountID == "app_" {
		accountID = "direct_" + time.Now().Format("20060102150405")
		name = "Direct Token 会话"
	}

	acc := models.AccountSession{
		ID:           accountID,
		CredentialID: credID,
		Brand:        brand,
		Name:         name,
		EnName:       enName,
		AvatarURL:    avatar,
		Email:        email,
		Mobile:       mobile,
		TenantKey:    tenantKey,
		TokenType:    sess.TokenType,
		Session:      sess,
		Config:       cfg,
		CreatedAt:    time.Now(),
		LastActiveAt: time.Now(),
	}

	accounts := append([]models.AccountSession(nil), s.Accounts.Get()...)
	replaced := false
	for i := range accounts {
		if accounts[i].ID == accountID {
			acc.CreatedAt = accounts[i].CreatedAt
			// Account-to-credential binding is immutable once established.
			if accounts[i].CredentialID != "" {
				acc.CredentialID = accounts[i].CredentialID
				if boundCred, ok := s.FindCredential(accounts[i].CredentialID); ok {
					acc.Config = boundCred.ToAppConfig()
					acc.Brand = boundCred.EffectiveBrand()
				} else if accounts[i].Config.AppID != "" {
					acc.Config = accounts[i].Config
					acc.Brand = accounts[i].EffectiveBrand()
					acc.Config.Brand = acc.Brand
				} else {
					acc.Brand = accounts[i].EffectiveBrand()
					acc.Config.Brand = acc.Brand
				}
			}
			accounts[i] = acc
			replaced = true
			break
		}
	}
	if !replaced {
		accounts = append([]models.AccountSession{acc}, accounts...)
	}

	s.Client.SetBrand(acc.EffectiveBrand())
	if acc.Config.AppID != "" {
		s.Config.Set(acc.Config)
	}
	s.Accounts.Set(accounts)
	s.ActiveAccountID.Set(accountID)
	s.Store.SaveAccounts(accounts, accountID)

	s.Session.Set(&sess)
	s.IsAuthenticating.Set(false)
	s.IsAddingAccount.Set(false)
	s.AuthStatusMessage.Set("")
	s.AuthError.Set("")
	s.clearInMemoryResources()
	s.UnreadCounts.Set(map[string]int{})
	s.syncAppBadge()
	if ac := s.activeAccountCache(); ac != nil {
		_ = ac.SaveAccountProfile(acc)
	}

	s.LoadChats(true)
	s.RestartPolling()
	s.RestartTokenRefresh(false)
}

func (s *AppState) SwitchAccount(accountID string) {
	for _, acc := range s.Accounts.Get() {
		if acc.ID == accountID {
			brand := acc.EffectiveBrand()
			if acc.CredentialID != "" {
				if boundCred, ok := s.FindCredential(acc.CredentialID); ok {
					brand = boundCred.EffectiveBrand()
				}
			}
			s.Client.SetBrand(brand)

			sess := acc.Session
			s.Session.Set(&sess)
			s.ActiveAccountID.Set(accountID)
			s.Store.SaveAccounts(s.Accounts.Get(), accountID)
			if acc.Config.AppID != "" {
				cfg := acc.Config
				cfg.Brand = brand
				s.Config.Set(cfg)
			}
			s.SelectedChat.Set(nil)
			s.Messages.Set(nil)
			s.ChatMembers.Set(nil)
			s.ChatMemberTotal.Set(0)
			s.UnreadCounts.Set(map[string]int{})
			s.syncAppBadge()
			s.clearInMemoryResources()
			s.IsAddingAccount.Set(false)
			if ac := s.activeAccountCache(); ac != nil {
				_ = ac.SaveAccountProfile(acc)
			}
			s.restoreChatsOrLoad()
			s.RestartPolling()
			s.RestartTokenRefresh(true)
			return
		}
	}
}

func (s *AppState) LogoutCurrentAccount() {
	s.StopPolling()
	s.StopTokenRefresh()
	activeID := s.ActiveAccountID.Get()
	var remaining []models.AccountSession
	for _, acc := range s.Accounts.Get() {
		if acc.ID != activeID {
			remaining = append(remaining, acc)
		}
	}
	s.Accounts.Set(remaining)
	s.SelectedChat.Set(nil)
	s.Chats.Set(nil)
	s.Messages.Set(nil)
	s.UnreadCounts.Set(map[string]int{})
	s.syncAppBadge()
	s.clearAccountMessagesCache(activeID)
	s.clearInMemoryResources()

	if len(remaining) > 0 {
		s.SwitchAccount(remaining[0].ID)
	} else {
		s.ActiveAccountID.Set("")
		s.Session.Set(nil)
		s.Store.SaveAccounts(nil, "")
		s.Client.SetBrand(s.Config.Get().EffectiveBrand())
	}
}

const (
	chatCacheTTL       = 10 * time.Minute
	chatHydrateTTL     = 24 * time.Hour
	userProfileTTL     = 24 * time.Hour
	chatMembersSyncTTL = 10 * time.Minute
)

func (s *AppState) saveChatCache(updatedAt time.Time) {
	accountID := s.ActiveAccountID.Get()
	if accountID == "" {
		return
	}
	if updatedAt.IsZero() {
		updatedAt = s.Store.LoadChatCache(accountID).UpdatedAt
	}
	s.Store.SaveChatCache(accountID, services.ChatCache{
		Chats:        s.Chats.Get(),
		MemberNames:  s.MemberNameIndex.Get(),
		LastMessages: s.LastMessages.Get(),
		UpdatedAt:    updatedAt,
	})
}

func (s *AppState) restoreChatsOrLoad() {
	accountID := s.ActiveAccountID.Get()
	if s.structuredCacheEnabled() {
		if ac := s.activeAccountCache(); ac != nil {
			if snap, err := ac.LoadChats(); err == nil && len(snap.Chats) > 0 {
				s.Chats.Set(snap.Chats)
				if names := ac.LoadAllUserNames(); len(names) > 0 {
					s.MemberNameIndex.Set(names)
				}
				if len(snap.LastMessages) > 0 {
					s.LastMessages.Set(snap.LastMessages)
				}
				if s.SelectedChat.Get() == nil && s.shouldAutoSelectFirstChat() {
					first := snap.Chats[0]
					s.SelectChat(&first)
				}
				if rawTs, _, ok := ac.GetSyncMeta("chats_synced_at"); ok {
					if sec, pErr := strconv.ParseInt(rawTs, 10, 64); pErr == nil && sec > 0 {
						age := time.Since(time.Unix(sec, 0))
						if age < chatCacheTTL {
							s.LogAction("[Larkite][SQLiteCache] restored %d chats from sqlite (age=%s), skipping full refresh", len(snap.Chats), age.Round(time.Second))
							return
						}
					}
				}
				s.LoadChats(true)
				return
			}
		}
	}

	cache := s.Store.LoadChatCache(accountID)
	if len(cache.Chats) > 0 {
		s.Chats.Set(cache.Chats)
		if len(cache.MemberNames) > 0 {
			s.MemberNameIndex.Set(cache.MemberNames)
		}
		if len(cache.LastMessages) > 0 {
			s.LastMessages.Set(cache.LastMessages)
		}
		if s.structuredCacheEnabled() {
			if ac := s.activeAccountCache(); ac != nil {
				_ = ac.UpsertChats(cache.Chats, nil)
				for cid, lm := range cache.LastMessages {
					_ = ac.UpdateChatLastMessage(cid, lm)
				}
			}
		}
		if s.SelectedChat.Get() == nil && s.shouldAutoSelectFirstChat() {
			first := cache.Chats[0]
			s.SelectChat(&first)
		}
		age := time.Since(cache.UpdatedAt)
		if !cache.UpdatedAt.IsZero() && age < chatCacheTTL {
			s.LogAction("[Larkite][Cache] restored %d chats from cache (age=%s), skipping network refresh", len(cache.Chats), age.Round(time.Second))
			return
		}
		s.LogAction("[Larkite][Cache] restored %d chats from cache (expired, age=%s), refreshing in background", len(cache.Chats), age.Round(time.Second))
	}
	s.LoadChats(true)
}

// LoadChats fetches the chat list from Feishu OpenAPI (including P2P chats for user tokens),
// reusing hydrated SQLite chat/user records to drastically minimize N+1 API requests.
func (s *AppState) LoadChats(reset bool) {
	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" {
		return
	}
	token := sess.AccessToken
	includeP2P := sess.TokenType != models.TokenTypeTenantAccess
	accountID := s.ActiveAccountID.Get()
	currentUserID := ""
	if sess.User != nil {
		currentUserID = sess.User.OpenID
	}
	pageToken := ""
	if !reset {
		pageToken = s.ChatPageToken.Get()
	}
	useSQLite := s.structuredCacheEnabled()

	s.IsLoadingChat.Set(true)
	if reset {
		s.ChatError.Set("")
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()

		var ac *services.AccountCache
		var cachedSnap services.CachedChatSnapshot
		if useSQLite && s.Cache != nil && accountID != "" {
			if c, err := s.Cache.Account(accountID); err == nil {
				ac = c
				cachedSnap, _ = ac.LoadChats()
			}
		}

		data, err := s.Client.FetchChatList(ctx, token, "ByActiveTimeDesc", pageToken, 50, includeP2P)
		if err != nil {
			s.RootScope.Post(func() {
				s.ChatError.Set(err.Error())
				s.IsLoadingChat.Set(false)
			})
			return
		}

		items := data.Items
		hydrated := make([]models.ChatItem, len(items))
		copy(hydrated, items)
		hydratedIDs := make(map[string]bool)
		var peerIDs []string
		for i := range hydrated {
			origID := hydrated[i].ChatID
			// Reuse hydrated metadata from SQLite if fresh (< 24h) and complete.
			if cached, ok := cachedSnap.ByID[origID]; ok {
				if hAt, hOK := cachedSnap.HydratedAt[origID]; hOK && time.Since(hAt) < chatHydrateTTL && cached.ChatMode != "" {
					merged := cached
					if hydrated[i].Name != "" {
						merged.Name = hydrated[i].Name
					}
					if hydrated[i].Avatar != "" {
						merged.Avatar = hydrated[i].Avatar
					}
					if hydrated[i].Description != "" {
						merged.Description = hydrated[i].Description
					}
					merged.External = hydrated[i].External
					hydrated[i] = merged
					if hydrated[i].IsP2P() {
						tid := hydrated[i].P2PTargetID
						if tid == "" && hydrated[i].OwnerID != "" && hydrated[i].OwnerID != currentUserID {
							tid = hydrated[i].OwnerID
						}
						if tid != "" && hydrated[i].Name == "" {
							peerIDs = append(peerIDs, tid)
						}
					}
					continue
				}
			}

			if info, err := s.Client.FetchChatInfo(ctx, token, origID); err == nil && info != nil {
				hydrated[i] = *info
				if hydrated[i].ChatID == "" {
					hydrated[i].ChatID = origID
				}
				hydratedIDs[origID] = true
			}
			if hydrated[i].IsP2P() {
				tid := hydrated[i].P2PTargetID
				if tid == "" && hydrated[i].OwnerID != "" && hydrated[i].OwnerID != currentUserID {
					tid = hydrated[i].OwnerID
				}
				if tid == "" || hydrated[i].Name == "" {
					if mData, mErr := s.Client.FetchChatMembers(ctx, token, hydrated[i].ChatID, "", 10); mErr == nil && mData != nil {
						for _, m := range mData.Items {
							if m.MemberID != "" && m.MemberID != currentUserID {
								if tid == "" {
									tid = m.MemberID
									hydrated[i].P2PTargetID = m.MemberID
								}
								if hydrated[i].Name == "" && m.Name != "" {
									hydrated[i].Name = m.Name
								}
								break
							}
						}
					}
				}
				if tid != "" {
					peerIDs = append(peerIDs, tid)
				}
			}
		}

		resolvedUsers := make(map[string]models.BasicUserItem)
		if includeP2P && len(peerIDs) > 0 {
			var missingPeerIDs []string
			if ac != nil {
				cachedUsers, updatedMap := ac.LoadUsers(peerIDs)
				for _, pid := range peerIDs {
					if u, ok := cachedUsers[pid]; ok && time.Since(updatedMap[pid]) < userProfileTTL {
						resolvedUsers[pid] = u
					} else {
						missingPeerIDs = append(missingPeerIDs, pid)
					}
				}
			} else {
				missingPeerIDs = peerIDs
			}
			if len(missingPeerIDs) > 0 {
				if fetchedUsers, _ := s.Client.FetchUsersBasicBatch(ctx, token, missingPeerIDs); len(fetchedUsers) > 0 {
					for k, u := range fetchedUsers {
						resolvedUsers[k] = u
					}
					if ac != nil {
						_ = ac.UpsertUsers(fetchedUsers)
					}
				}
			}
			for i := range hydrated {
				if !hydrated[i].IsP2P() {
					continue
				}
				tid := hydrated[i].P2PTargetID
				if tid == "" && hydrated[i].OwnerID != "" && hydrated[i].OwnerID != currentUserID {
					tid = hydrated[i].OwnerID
				}
				if u, ok := resolvedUsers[tid]; ok {
					if dn := u.DisplayName(); dn != "" {
						hydrated[i].Name = dn
					}
					if hydrated[i].Avatar == "" {
						if av := u.BestAvatarURL(); av != "" {
							hydrated[i].Avatar = av
						}
					}
				}
			}
		}

		if ac != nil {
			_ = ac.UpsertChats(hydrated, hydratedIDs)
			_ = ac.SetSyncMeta("chats_synced_at", strconv.FormatInt(time.Now().Unix(), 10))
		}

		s.RootScope.Post(func() {
			if len(resolvedUsers) > 0 {
				idx := make(map[string]string, len(s.MemberNameIndex.Get())+len(resolvedUsers))
				for k, v := range s.MemberNameIndex.Get() {
					idx[k] = v
				}
				for k, u := range resolvedUsers {
					if dn := u.DisplayName(); dn != "" {
						idx[k] = dn
					}
				}
				s.MemberNameIndex.Set(idx)
			}

			var combined []models.ChatItem
			if reset {
				savedP2P := s.Store.LoadP2PChats(accountID)
				seen := map[string]bool{}
				for _, it := range hydrated {
					seen[it.ChatID] = true
					combined = append(combined, it)
				}
				for _, p := range savedP2P {
					if p.ChatID != "" && !seen[p.ChatID] {
						combined = append(combined, p)
					}
				}
			} else {
				combined = append(append([]models.ChatItem(nil), s.Chats.Get()...), hydrated...)
			}

			s.Chats.Set(combined)
			s.Store.SaveP2PChats(accountID, combined)
			s.saveChatCache(time.Now())
			s.ChatPageToken.Set(data.PageToken)
			s.HasMoreChats.Set(data.HasMore)
			s.IsLoadingChat.Set(false)

			if s.SelectedChat.Get() == nil && len(combined) > 0 && s.shouldAutoSelectFirstChat() {
				first := combined[0]
				s.SelectChat(&first)
			}
		})
	}()
}

// SearchUsers queries Feishu contacts (or recent chatted users when query is empty).
func (s *AppState) SearchUsers(query string) {
	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" {
		return
	}
	token := sess.AccessToken
	hasChatted := strings.TrimSpace(query) == ""
	s.IsSearchingUsers.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		users, err := s.Client.SearchUsers(ctx, token, query, hasChatted)
		s.RootScope.Post(func() {
			s.IsSearchingUsers.Set(false)
			if err != nil {
				s.Notify("搜索用户失败", err.Error(), ui.ToastError)
				return
			}
			s.SearchedUsers.Set(users)
		})
	}()
}

// OpenP2PUserChat opens a P2P chat from a SearchedUser result.
func (s *AppState) OpenP2PUserChat(u models.SearchedUser) {
	openChat := func(chatID string) {
		if chatID == "" {
			chatID = u.OpenID
		}
		chat := models.ChatItem{
			ChatID:      chatID,
			Name:        u.Name,
			Description: "私聊 · " + u.Email,
			OwnerID:     u.OpenID,
			P2PTargetID: u.OpenID,
			ChatMode:    "p2p",
			ChatType:    "private",
		}
		chats := append([]models.ChatItem(nil), s.Chats.Get()...)
		found := false
		for i := range chats {
			if chats[i].ChatID == chat.ChatID {
				if chats[i].Name == "" {
					chats[i].Name = u.Name
				}
				found = true
				break
			}
		}
		if !found {
			chats = append([]models.ChatItem{chat}, chats...)
			s.Chats.Set(chats)
			s.Store.SaveP2PChats(s.ActiveAccountID.Get(), chats)
		}
		s.SelectChat(&chat)
	}

	if u.P2PChatID != "" {
		openChat(u.P2PChatID)
		return
	}
	for _, existing := range s.Chats.Get() {
		if existing.IsP2P() && strings.HasPrefix(existing.ChatID, "oc_") && (existing.P2PTargetID == u.OpenID || existing.OwnerID == u.OpenID) {
			openChat(existing.ChatID)
			return
		}
	}

	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" || u.OpenID == "" {
		openChat(u.OpenID)
		return
	}
	token := sess.AccessToken
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		resolvedID, err := s.Client.ResolveP2PChatID(ctx, token, u.OpenID)
		if err != nil {
			s.LogAction("[Larkite][IM] ResolveP2PChatID(%s) failed: %v", u.OpenID, err)
			resolvedID = u.OpenID
		}
		s.RootScope.Post(func() {
			openChat(resolvedID)
		})
	}()
}

// shouldAutoSelectFirstChat reports whether the first chat should be auto-selected
// on initial load (desktop master-detail only; mobile stays on the All chat list).
func (s *AppState) shouldAutoSelectFirstChat() bool {
	if s.RootScope == nil {
		return false
	}
	env := s.RootScope.Env()
	if env.Idiom() == core.IdiomPhone {
		return false
	}
	os := env.OS()
	return os != core.OSAndroid && os != core.OSIOS
}

// SelectChat switches the active chat and loads its messages and members.
func (s *AppState) SelectChat(chat *models.ChatItem) {
	if chat == nil {
		s.SelectedChat.Set(nil)
		return
	}
	prev := s.SelectedChat.Get()
	c := *chat
	s.SelectedChat.Set(&c)
	s.ClearUnreadForChat(c.ChatID)
	if prev == nil || prev.ChatID != c.ChatID {
		s.LogAction("[Larkite][Action] select chat=%s mode=%s", c.ChatID, c.ChatMode)
		if s.ShowInspector.Get() && s.RightPanelMode.Get() == "inspector" {
			s.ShowInspector.Set(false)
		}
		s.ReplyingTo.Set(nil)
		s.MessagePageToken.Set("")
		s.HasMoreMessages.Set(false)
		s.MessageError.Set("")
		s.LoadMessages(c.ChatID, true)
		s.LoadChatMembers(c.ChatID)
	}
}

// LoadMessages fetches messages for the given chatID using per-account in-memory cache
// and SQLite structured cache first, then incremental start_time sync (reset=true) or
// local-first older pagination (reset=false).
func (s *AppState) LoadMessages(chatID string, reset bool) {
	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" || chatID == "" {
		return
	}
	token := sess.AccessToken
	accountID := s.ActiveAccountID.Get()
	useSQLite := s.structuredCacheEnabled()
	pageToken := ""
	var loadSeq uint64
	if reset {
		loadSeq = s.messageLoadSeq.Add(1)
	} else {
		loadSeq = s.messageLoadSeq.Load()
		pageToken = s.MessagePageToken.Get()
	}

	var cachedMsgs []models.MessageItem
	var latestCachedMs int64
	if reset {
		s.MessageError.Set("")
		s.MessagePageToken.Set("")
		s.HasMoreMessages.Set(false)

		cachedMsgs = s.getAccountMessagesCache(accountID, chatID)
		if len(cachedMsgs) == 0 && useSQLite {
			if ac := s.activeAccountCache(); ac != nil {
				if msgs, err := ac.LoadMessages(chatID, 40); err == nil && len(msgs) > 0 {
					cachedMsgs = msgs
					s.setAccountMessagesCache(accountID, chatID, cachedMsgs)
				}
			}
		}
		if len(cachedMsgs) == 0 {
			if legacy := s.Store.LoadChatMessagesCache(accountID, chatID); len(legacy) > 0 {
				cachedMsgs = legacy
				s.setAccountMessagesCache(accountID, chatID, cachedMsgs)
			}
		}
		if len(cachedMsgs) > 0 {
			if useSQLite {
				if ac := s.activeAccountCache(); ac != nil {
					latestCachedMs, _, _ = ac.LatestMessageTimeMs(chatID)
				}
			}
			if latestCachedMs == 0 {
				latestCachedMs = parseCreateTimeMs(cachedMsgs[len(cachedMsgs)-1].CreateTime)
			}
			s.Messages.Set(cachedMsgs)
		} else {
			s.Messages.Set(nil)
		}
	} else if useSQLite {
		// Try fulfilling "load older messages" directly from SQLite before hitting the network.
		existing := s.Messages.Get()
		if len(existing) > 0 {
			oldestMs := parseCreateTimeMs(existing[0].CreateTime)
			if oldestMs > 0 {
				if ac := s.activeAccountCache(); ac != nil {
					if older, err := ac.LoadMessagesBefore(chatID, oldestMs, 40); err == nil && len(older) > 0 {
						merged, changed := mergeMessagesByID(existing, older)
						if changed {
							s.setAccountMessagesCache(accountID, chatID, merged)
							s.Messages.Set(merged)
							return
						}
					}
				}
			}
		}
	}

	var oldestMsForPage int64
	if !reset {
		existing := s.Messages.Get()
		if len(existing) > 0 {
			oldestMsForPage = parseCreateTimeMs(existing[0].CreateTime)
		}
	}

	s.IsLoadingMessages.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()

		targetChatID := chatID
		if strings.HasPrefix(targetChatID, "ou_") {
			if resolved, rErr := s.Client.ResolveP2PChatID(ctx, token, targetChatID); rErr == nil && resolved != "" {
				targetChatID = resolved
			}
		}

		// Incremental fetch when reset=true and we already have cached messages.
		var data *models.MessageListData
		var err error
		incremental := false
		if reset && latestCachedMs > 0 {
			startSec := max(1, (latestCachedMs/1000)-2)
			data, err = s.Client.FetchChatMessagesInRange(ctx, token, targetChatID, "ByCreateTimeDesc", "", 20, startSec, 0)
			incremental = true
		} else if !reset && pageToken == "" && oldestMsForPage > 0 {
			endSec := max(1, oldestMsForPage/1000)
			data, err = s.Client.FetchChatMessagesInRange(ctx, token, targetChatID, "ByCreateTimeDesc", "", 40, 0, endSec)
		} else {
			data, err = s.Client.FetchChatMessages(ctx, token, targetChatID, "ByCreateTimeDesc", pageToken, 40)
		}
		if err != nil {
			s.LogAction("[Larkite][IM] LoadMessages(%s) failed: %v", targetChatID, err)
			s.RootScope.Post(func() {
				if !s.isActiveMessageRequest(accountID, chatID, targetChatID, reset, loadSeq) {
					return
				}
				s.MessageError.Set(err.Error())
				s.IsLoadingMessages.Set(false)
			})
			return
		}

		batch := append([]models.MessageItem(nil), data.Items...)
		sort.Slice(batch, func(i, j int) bool {
			return batch[i].CreatedAt().Before(batch[j].CreatedAt())
		})

		if useSQLite && s.Cache != nil && accountID != "" && len(batch) > 0 {
			if ac, cErr := s.Cache.Account(accountID); cErr == nil && ac != nil {
				_ = ac.UpsertMessages(targetChatID, batch)
			}
		}

		var updatedCache []models.MessageItem
		if reset && !incremental {
			s.setAccountMessagesCache(accountID, targetChatID, batch)
			if chatID != targetChatID {
				s.setAccountMessagesCache(accountID, chatID, batch)
			}
			updatedCache = batch
		} else {
			updatedCache = s.mergeAccountMessagesCache(accountID, targetChatID, batch)
			if chatID != targetChatID {
				s.mergeAccountMessagesCache(accountID, chatID, batch)
			}
		}

		s.RootScope.Post(func() {
			if s.ActiveAccountID.Get() != accountID {
				return
			}
			if len(updatedCache) > 0 {
				s.Store.SaveChatMessagesCache(accountID, targetChatID, updatedCache)
			}
			if len(batch) > 0 {
				s.mergeSenderNames(batch)
				lm := cloneLastMessages(s.LastMessages.Get())
				latest := batch[len(batch)-1]
				if prev, ok := lm[targetChatID]; !ok || parseCreateTimeMs(latest.CreateTime) >= parseCreateTimeMs(prev.CreateTime) {
					lm[targetChatID] = latest
					s.LastMessages.Set(lm)
					s.saveChatCache(time.Time{})
				}
			}

			if !s.isActiveMessageRequest(accountID, chatID, targetChatID, reset, loadSeq) {
				return
			}

			if reset {
				if incremental {
					merged, _ := mergeMessagesByID(s.Messages.Get(), batch)
					s.Messages.Set(merged)
				} else {
					s.Messages.Set(batch)
				}
			} else {
				merged, _ := mergeMessagesByID(s.Messages.Get(), batch)
				s.Messages.Set(merged)
			}
			if !incremental {
				s.MessagePageToken.Set(data.PageToken)
				s.HasMoreMessages.Set(data.HasMore)
			} else {
				s.HasMoreMessages.Set(true)
			}
			s.IsLoadingMessages.Set(false)
		})
	}()
}

// LoadChatMembers fetches members of a chat and caches their display names in SQLite.
func (s *AppState) LoadChatMembers(chatID string) {
	sess := s.Session.Get()
	if sess == nil || sess.AccessToken == "" || chatID == "" {
		return
	}
	accountID := s.ActiveAccountID.Get()
	useSQLite := s.structuredCacheEnabled()

	if useSQLite {
		if ac := s.activeAccountCache(); ac != nil {
			if cachedMembers, total, syncedAt, ok := ac.LoadChatMembers(chatID); ok {
				s.ChatMembers.Set(cachedMembers)
				s.ChatMemberTotal.Set(total)
				if !syncedAt.IsZero() && time.Since(syncedAt) < chatMembersSyncTTL {
					return
				}
			}
		}
	}

	token := sess.AccessToken
	s.IsLoadingMembers.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		data, err := s.Client.FetchChatMembers(ctx, token, chatID, "", 100)
		if err == nil && useSQLite && s.Cache != nil && accountID != "" {
			if ac, cErr := s.Cache.Account(accountID); cErr == nil && ac != nil {
				_ = ac.SaveChatMembers(chatID, data.MemberTotal, data.Items)
			}
		}
		s.RootScope.Post(func() {
			s.IsLoadingMembers.Set(false)
			if err != nil {
				return
			}
			s.ChatMembers.Set(data.Items)
			s.ChatMemberTotal.Set(data.MemberTotal)

			idx := make(map[string]string, len(s.MemberNameIndex.Get())+len(data.Items))
			for k, v := range s.MemberNameIndex.Get() {
				idx[k] = v
			}
			currentUserID := ""
			if curr := s.Session.Get(); curr != nil && curr.User != nil {
				currentUserID = curr.User.OpenID
			}
			var peerID, peerName string
			for _, m := range data.Items {
				if m.MemberID != "" && m.Name != "" {
					idx[m.MemberID] = m.Name
					if m.MemberID != currentUserID && peerName == "" {
						peerID = m.MemberID
						peerName = m.Name
					}
				}
			}
			s.MemberNameIndex.Set(idx)

			if peerName != "" {
				chats := append([]models.ChatItem(nil), s.Chats.Get()...)
				changed := false
				for i := range chats {
					if chats[i].ChatID == chatID && chats[i].IsP2P() && chats[i].Name == "" {
						chats[i].Name = peerName
						if chats[i].P2PTargetID == "" {
							chats[i].P2PTargetID = peerID
						}
						changed = true
						break
					}
				}
				if changed {
					s.Chats.Set(chats)
					s.Store.SaveP2PChats(accountID, chats)
					if sel := s.SelectedChat.Get(); sel != nil && sel.ChatID == chatID && sel.Name == "" {
						updated := *sel
						updated.Name = peerName
						if updated.P2PTargetID == "" {
							updated.P2PTargetID = peerID
						}
						s.SelectedChat.Set(&updated)
					}
				}
			}
		})
	}()
}

// PendingAttachment represents an image or file queued in the chat composer.
type PendingAttachment struct {
	ID      string
	Name    string
	MIME    string
	Size    int64
	Data    []byte
	IsImage bool
}

// SendTextMessage sends or replies to a text message in the selected chat.
func (s *AppState) SendTextMessage(text string, onDone func(error)) {
	s.SendComposerMessage(text, nil, false, nil, onDone)
}

// SendComposerMessage sends a plain text, native Feishu rich text (post),
// single image/file, or mixed text+media message (post) to the selected chat.
func (s *AppState) SendComposerMessage(
	plainText string,
	postRows [][]map[string]any,
	isRich bool,
	attachments []PendingAttachment,
	onDone func(error),
) {
	cleanText := strings.TrimSpace(plainText)
	chat := s.SelectedChat.Get()
	sess := s.Session.Get()
	if (cleanText == "" && len(postRows) == 0 && len(attachments) == 0) || chat == nil || sess == nil {
		return
	}

	replyTarget := s.ReplyingTo.Get()
	token := sess.AccessToken
	receiveType := "chat_id"
	if chat.IsP2P() && !strings.HasPrefix(chat.ChatID, "oc_") {
		receiveType = "open_id"
	}
	chatID := chat.ChatID
	atts := append([]PendingAttachment(nil), attachments...)
	s.IsSendingMessage.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		var msgType, contentJSON string
		var err error

		switch {
		case len(atts) == 1 && cleanText == "" && len(postRows) == 0:
			att := atts[0]
			if att.IsImage {
				var imgKey string
				imgKey, err = s.Client.UploadImage(ctx, token, att.Name, att.Data)
				if err == nil {
					b, _ := json.Marshal(map[string]string{"image_key": imgKey})
					msgType, contentJSON = "image", string(b)
				}
			} else {
				var fileKey string
				fileKey, err = s.Client.UploadFile(ctx, token, att.Name, "", att.Data)
				if err == nil {
					b, _ := json.Marshal(map[string]string{"file_key": fileKey})
					msgType, contentJSON = "file", string(b)
				}
			}

		case !isRich && len(atts) == 0:
			b, _ := json.Marshal(map[string]string{"text": cleanText})
			msgType, contentJSON = "text", string(b)

		default:
			var imageKeys []string
			var fileKeys []string
			for _, att := range atts {
				if att.IsImage {
					var imgKey string
					imgKey, err = s.Client.UploadImage(ctx, token, att.Name, att.Data)
					if err != nil {
						break
					}
					imageKeys = append(imageKeys, imgKey)
				} else {
					var fileKey string
					fileKey, err = s.Client.UploadFile(ctx, token, att.Name, "", att.Data)
					if err != nil {
						break
					}
					fileKeys = append(fileKeys, fileKey)
				}
			}
			if err == nil {
				rows := postRows
				if len(rows) == 0 && cleanText != "" {
					rows = [][]map[string]any{{{"tag": "text", "text": cleanText}}}
				}
				msgType = "post"
				contentJSON, err = models.BuildPostContentFromRows(rows, imageKeys, fileKeys)
			}
		}

		var sent *models.MessageItem
		if err == nil {
			if replyTarget != nil {
				sent, err = s.Client.ReplyMessage(ctx, token, replyTarget.MessageID, msgType, contentJSON)
			} else {
				sent, err = s.Client.SendMessage(ctx, token, receiveType, chatID, msgType, contentJSON)
			}
		}

		accountID := s.ActiveAccountID.Get()
		s.RootScope.Post(func() {
			s.IsSendingMessage.Set(false)
			if err != nil {
				s.Notify("发送失败", err.Error(), ui.ToastError)
				if onDone != nil {
					onDone(err)
				}
				return
			}
			if sent != nil && s.ActiveAccountID.Get() == accountID {
				updated := s.mergeAccountMessagesCache(accountID, chatID, []models.MessageItem{*sent})
				if len(updated) > 0 {
					s.Store.SaveChatMessagesCache(accountID, chatID, updated)
				}
				if s.structuredCacheEnabled() {
					if ac := s.activeAccountCache(); ac != nil {
						_ = ac.UpsertMessages(chatID, []models.MessageItem{*sent})
					}
				}
				lm := cloneLastMessages(s.LastMessages.Get())
				lm[chatID] = *sent
				s.LastMessages.Set(lm)

				if sel := s.SelectedChat.Get(); sel != nil && sel.ChatID == chatID {
					msgs, _ := mergeMessagesByID(s.Messages.Get(), []models.MessageItem{*sent})
					s.Messages.Set(msgs)
					s.ReplyingTo.Set(nil)
				}
			}
			if onDone != nil {
				onDone(nil)
			}
		})
	}()
}

// GetCachedResource returns cached bytes, error string, and loading state for a message resource.
func (s *AppState) GetCachedResource(messageID, fileKey string) (data []byte, errMsg string, loading bool) {
	if messageID == "" || fileKey == "" {
		return nil, "", false
	}
	k := messageID + ":" + fileKey
	s.resourceMu.RLock()
	defer s.resourceMu.RUnlock()
	return s.resourceCache[k], s.resourceErr[k], s.resourceLoading[k]
}

// SetCachedResource stores bytes in the in-memory resource cache for a message resource.
func (s *AppState) SetCachedResource(messageID, fileKey string, data []byte) {
	if messageID == "" || fileKey == "" {
		return
	}
	k := messageID + ":" + fileKey
	s.resourceMu.Lock()
	s.resourceCache[k] = data
	delete(s.resourceErr, k)
	delete(s.resourceLoading, k)
	s.resourceMu.Unlock()
	s.ResourceRev.Set(s.ResourceRev.Get() + 1)
}

// LoadMessageResource asynchronously fetches an image or file resource via memory -> disk cache -> network.
func (s *AppState) LoadMessageResource(messageID, fileKey, resourceType string) {
	cat := models.MediaCategoryFile
	if resourceType == "image" {
		cat = models.MediaCategoryImage
	}
	s.LoadMessageResourceCategorized(messageID, fileKey, resourceType, cat, "")
}

// GetLinkPreview returns a cached link preview and whether it is currently loading.
func (s *AppState) GetLinkPreview(rawURL string) (*services.LinkPreview, bool) {
	if rawURL == "" {
		return nil, false
	}
	s.linkPreviewMu.RLock()
	defer s.linkPreviewMu.RUnlock()
	return s.linkPreviewCache[rawURL], s.linkPreviewLoading[rawURL]
}

// SetLinkPreview caches a link preview for rawURL and notifies listeners.
func (s *AppState) SetLinkPreview(rawURL string, p *services.LinkPreview) {
	if rawURL == "" {
		return
	}
	s.linkPreviewMu.Lock()
	delete(s.linkPreviewLoading, rawURL)
	delete(s.linkPreviewFailed, rawURL)
	s.linkPreviewCache[rawURL] = p
	s.linkPreviewMu.Unlock()
	s.LinkPreviewRev.Update(func(n int) int { return n + 1 })
}

// LoadLinkPreview asynchronously fetches SEO metadata and preview image for rawURL.
func (s *AppState) LoadLinkPreview(rawURL string) {
	if rawURL == "" {
		return
	}
	s.linkPreviewMu.Lock()
	if _, ok := s.linkPreviewCache[rawURL]; ok || s.linkPreviewLoading[rawURL] || s.linkPreviewFailed[rawURL] {
		s.linkPreviewMu.Unlock()
		return
	}
	s.linkPreviewLoading[rawURL] = true
	s.linkPreviewMu.Unlock()

	go func() {
		if s.LinkCache != nil {
			if cached, ok := s.LinkCache.Get(rawURL); ok && cached != nil {
				s.linkPreviewMu.Lock()
				delete(s.linkPreviewLoading, rawURL)
				s.linkPreviewCache[rawURL] = cached
				s.linkPreviewMu.Unlock()
				s.RootScope.Post(func() {
					s.LinkPreviewRev.Update(func(n int) int { return n + 1 })
				})
				return
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		p, err := s.Client.FetchLinkPreview(ctx, rawURL)
		if err == nil && p != nil && s.LinkCache != nil {
			_ = s.LinkCache.Put(p)
		}
		s.linkPreviewMu.Lock()
		delete(s.linkPreviewLoading, rawURL)
		if err != nil || p == nil {
			s.linkPreviewFailed[rawURL] = true
		} else {
			s.linkPreviewCache[rawURL] = p
		}
		s.linkPreviewMu.Unlock()
		s.RootScope.Post(func() {
			s.LinkPreviewRev.Update(func(n int) int { return n + 1 })
		})
	}()
}

// FetchMessageResource downloads (or returns cached) bytes for a message resource and invokes onDone on the UI thread.
func (s *AppState) FetchMessageResource(messageID, fileKey, resourceType string, onDone func([]byte, error)) {
	if data, _, _ := s.GetCachedResource(messageID, fileKey); len(data) > 0 {
		if onDone != nil {
			onDone(data, nil)
		}
		return
	}
	cat := models.MediaCategoryFile
	if resourceType == "image" {
		cat = models.MediaCategoryImage
	}
	accountID := s.ActiveAccountID.Get()
	cacheCfg := s.CacheConfig.Get()
	sess := s.Session.Get()
	token := ""
	if sess != nil {
		token = sess.AccessToken
	}
	k := messageID + ":" + fileKey
	diskKey := diskMediaKey(messageID, fileKey, cat)

	go func() {
		if s.Cache != nil && accountID != "" {
			if ac, err := s.Cache.Account(accountID); err == nil && ac != nil {
				if cachedData, absPath, ok := ac.GetMedia(diskKey, cat); ok && len(cachedData) > 0 {
					s.resourceMu.Lock()
					s.resourceCache[k] = cachedData
					if absPath != "" {
						s.resourcePaths[k] = absPath
					}
					delete(s.resourceErr, k)
					s.resourceMu.Unlock()
					s.RootScope.Post(func() {
						s.ResourceRev.Update(func(n int) int { return n + 1 })
						if onDone != nil {
							onDone(cachedData, nil)
						}
					})
					return
				}
			}
		}

		if token == "" {
			s.RootScope.Post(func() {
				if onDone != nil {
					onDone(nil, services.ErrUnauthorized)
				}
			})
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		data, contentType, err := s.Client.DownloadMessageResource(ctx, token, messageID, fileKey, resourceType)
		if err == nil && len(data) > 0 {
			var savedPath string
			if s.Cache != nil && accountID != "" {
				if ac, cErr := s.Cache.Account(accountID); cErr == nil && ac != nil {
					if p, pErr := ac.PutMedia(diskKey, cat, "", contentType, data, cacheCfg); pErr == nil {
						savedPath = p
					}
				}
			}
			s.resourceMu.Lock()
			s.resourceCache[k] = data
			if savedPath != "" {
				s.resourcePaths[k] = savedPath
			}
			delete(s.resourceErr, k)
			s.resourceMu.Unlock()
		}
		s.RootScope.Post(func() {
			if err == nil {
				s.ResourceRev.Update(func(n int) int { return n + 1 })
			}
			if onDone != nil {
				onDone(data, err)
			}
		})
	}()
}

// RecallMessage recalls a message and updates its local state and SQLite cache.
func (s *AppState) RecallMessage(messageID string) {
	sess := s.Session.Get()
	if sess == nil || messageID == "" {
		return
	}
	token := sess.AccessToken
	accountID := s.ActiveAccountID.Get()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := s.Client.RecallMessage(ctx, token, messageID)
		s.RootScope.Post(func() {
			if err != nil {
				s.Notify("撤回失败", err.Error(), ui.ToastError)
				return
			}
			if s.ActiveAccountID.Get() != accountID {
				return
			}
			s.markAccountMessageDeleted(accountID, messageID)
			cur := s.Messages.Get()
			changed := false
			msgs := append([]models.MessageItem(nil), cur...)
			for i := range msgs {
				if msgs[i].MessageID == messageID {
					msgs[i].Deleted = true
					changed = true
					break
				}
			}
			if changed {
				s.Messages.Set(msgs)
			}
			if s.structuredCacheEnabled() {
				if ac := s.activeAccountCache(); ac != nil {
					_ = ac.MarkMessageDeleted(messageID)
				}
			}
			s.Notify("已撤回", "消息已成功撤回", ui.ToastSuccess)
		})
	}()
}

// DeleteLocalMessage removes a message from the local message list and SQLite cache.
func (s *AppState) DeleteLocalMessage(messageID string) {
	if messageID == "" {
		return
	}
	s.removeAccountMessage(s.ActiveAccountID.Get(), messageID)
	msgs := s.Messages.Get()
	filtered := make([]models.MessageItem, 0, len(msgs))
	for _, m := range msgs {
		if m.MessageID != messageID {
			filtered = append(filtered, m)
		}
	}
	s.Messages.Set(filtered)
	if s.structuredCacheEnabled() {
		if ac := s.activeAccountCache(); ac != nil {
			_ = ac.DeleteMessage(messageID)
		}
	}
	if reply := s.ReplyingTo.Get(); reply != nil && reply.MessageID == messageID {
		s.ReplyingTo.Set(nil)
	}
	s.Notify("已删除", "消息已从当前会话移除", ui.ToastSuccess)
}

// OpenChatByID opens an existing chat by chat_id and selects it.
func (s *AppState) OpenChatByID(chatID string, onDone func(error)) {
	chatID = strings.TrimSpace(chatID)
	sess := s.Session.Get()
	if chatID == "" || sess == nil {
		return
	}
	token := sess.AccessToken

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		info, err := s.Client.FetchChatInfo(ctx, token, chatID)
		s.RootScope.Post(func() {
			if err != nil {
				if onDone != nil {
					onDone(err)
				}
				return
			}
			chats := append([]models.ChatItem(nil), s.Chats.Get()...)
			found := false
			for i := range chats {
				if chats[i].ChatID == info.ChatID {
					chats[i] = *info
					found = true
					break
				}
			}
			if !found {
				chats = append([]models.ChatItem{*info}, chats...)
			}
			s.Chats.Set(chats)
			s.SelectChat(info)
			if onDone != nil {
				onDone(nil)
			}
		})
	}()
}

// ResolveSenderName returns a display name for a sender ID.
func (s *AppState) ResolveSenderName(senderID string) string {
	if senderID == "" {
		return "未知用户"
	}
	if sess := s.Session.Get(); sess != nil && sess.User != nil && sess.User.OpenID == senderID {
		return sess.User.DisplayName()
	}
	if name, ok := s.MemberNameIndex.Get()[senderID]; ok && name != "" {
		return name
	}
	if len(senderID) > 8 {
		return "用户 (" + senderID[:8] + ")"
	}
	return senderID
}

// ExtractAuthCode parses an authorization code from a raw code string or callback URL.
func ExtractAuthCode(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if u, err := url.Parse(trimmed); err == nil {
		if code := u.Query().Get("code"); code != "" {
			return code
		}
	}
	if idx := strings.Index(trimmed, "code="); idx != -1 {
		rest := trimmed[idx+len("code="):]
		if amp := strings.Index(rest, "&"); amp != -1 {
			return rest[:amp]
		}
		return rest
	}
	return trimmed
}
