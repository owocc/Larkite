package settings

import "github.com/nsgo-dev/nsgo/core"

type pageID string

const (
	pageRoot             pageID = "root"
	pageAccountHub       pageID = "account_hub"
	pageAccount          pageID = "account"
	pageGeneral          pageID = "general"
	pageAppearance       pageID = "appearance"
	pageAppearanceLayout pageID = "appearance_layout"
	pageChatWallpaper    pageID = "chat_wallpaper"
	pageWallpaperGallery pageID = "wallpaper_gallery"
	pagePowerSaving      pageID = "power_saving"
	pageNetwork          pageID = "network"
	pagePolling          pageID = "polling"
	pagePrivacy          pageID = "privacy"
	pageDataStorage      pageID = "data_storage"
	pageNotifications    pageID = "notifications"
	pageCredentials      pageID = "credentials"
	pageCredentialEdit   pageID = "credential_edit"
	pageCredentialDelete pageID = "credential_delete"
	pageDeveloper        pageID = "developer"
	pageDeveloperOpenAPI pageID = "developer_openapi"
)

// Route represents a single entry in the Settings navigation stack.
type Route struct {
	Page  pageID
	Title string
	Param string
}

// Router manages a stack of Settings routes so nested pages share one header and back button.
type Router struct {
	stack      *core.Signal[[]Route]
	onSelect   func()
	isCompact  func() bool
	onRootBack func()
}

// NewRouter initializes a Settings stack router rooted at the default Settings category.
func NewRouter(cx *core.Scope) *Router {
	return &Router{
		stack: core.NewSignalFunc(cx, []Route{{Page: pageAccountHub, Title: "账号"}}, nil),
	}
}

// SetOnSelect registers a callback invoked whenever a root Settings category is selected.
func (r *Router) SetOnSelect(fn func()) {
	r.onSelect = fn
}

// SetCompactBack configures compact single-panel back behavior when at the root of a category.
func (r *Router) SetCompactBack(isCompact func() bool, onRootBack func()) {
	r.isCompact = isCompact
	r.onRootBack = onRootBack
}

// IsCompact reports whether the host is currently in compact single-panel mode.
func (r *Router) IsCompact() bool {
	return r.isCompact != nil && r.isCompact()
}

// CanShowBack reports whether the unified Settings header should show a back button.
func (r *Router) CanShowBack() bool {
	return r.CanGoBack() || r.IsCompact()
}

// GoBack pops a nested Settings subpage, or returns to the compact Settings list when at root.
func (r *Router) GoBack() {
	if r.CanGoBack() {
		r.Pop()
		return
	}
	if r.onRootBack != nil {
		r.onRootBack()
	}
}

// Current returns the top route on the stack.
func (r *Router) Current() Route {
	s := r.stack.Get()
	if len(s) == 0 {
		return Route{Page: pageAccountHub, Title: "账号"}
	}
	return s[len(s)-1]
}

// IsCategory reports whether the root of the navigation stack matches the given category page.
func (r *Router) IsCategory(page pageID) bool {
	s := r.stack.Get()
	return len(s) > 0 && s[0].Page == page
}

// Select switches the root Settings category, clearing any nested subpages.
func (r *Router) Select(page pageID, title, param string) {
	r.stack.Set([]Route{{Page: page, Title: title, Param: param}})
	if r.onSelect != nil {
		r.onSelect()
	}
}

// CanGoBack reports whether the stack has a previous route to pop back to.
func (r *Router) CanGoBack() bool {
	return len(r.stack.Get()) > 1
}

// Push navigates forward to a new route on the stack.
func (r *Router) Push(page pageID, title, param string) {
	cur := r.stack.Get()
	next := make([]Route, len(cur)+1)
	copy(next, cur)
	next[len(cur)] = Route{Page: page, Title: title, Param: param}
	r.stack.Set(next)
}

// Pop returns to the previous route if the stack depth is greater than 1.
func (r *Router) Pop() {
	cur := r.stack.Get()
	if len(cur) <= 1 {
		return
	}
	next := make([]Route, len(cur)-1)
	copy(next, cur[:len(cur)-1])
	r.stack.Set(next)
}

// Reset clears the navigation stack back to the default Settings category.
func (r *Router) Reset() {
	r.stack.Set([]Route{{Page: pageAccountHub, Title: "账号"}})
}
