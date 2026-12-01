package appearance

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/state"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestAppearancePageControlsAndPreview(t *testing.T) {
	var appState *state.AppState

	layoutOpened := false
	wallpaperOpened := false
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(380), Height: core.Pt(840)},
			Children: []core.Node{
				ui.ScrollView{
					Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
					Children: []core.Node{
						Page(cx, appState, func() { layoutOpened = true }, func() { wallpaperOpened = true }),
					},
				},
			},
		}
	})

	if !app.Exists("appearance-theme-preview") {
		t.Fatalf("expected appearance-theme-preview to exist")
	}
	if app.Exists("switch-chat-show-avatar") {
		t.Fatalf("expected switch-chat-show-avatar to be removed")
	}

	// Bubble Mode switch controls message alignment and live preview
	if !appState.BubbleMode() {
		t.Fatalf("expected BubbleMode to default to true")
	}
	if got := appState.ChatMessageAlignment(); got != models.MessageAlignmentLeftRight {
		t.Fatalf("expected default ChatMessageAlignment to be left_right, got %q", got)
	}
	if !app.Exists("switch-chat-bubble-mode") {
		t.Fatalf("expected switch-chat-bubble-mode to exist")
	}

	outBubble := app.Find("preview-bubble-out-1")
	inBubble := app.Find("preview-bubble-in-1")
	if outBubble == nil || inBubble == nil {
		t.Fatalf("expected preview bubbles to exist")
	}
	if outBubble.Bounds().Origin.X <= inBubble.Bounds().Origin.X {
		t.Fatalf("expected outgoing preview bubble (%v) to be right of incoming (%v) in Bubble Mode",
			outBubble.Bounds().Origin.X, inBubble.Bounds().Origin.X)
	}

	app.Press("switch-chat-bubble-mode")
	app.Settle()
	if appState.BubbleMode() {
		t.Fatalf("expected BubbleMode to become false after pressing switch")
	}
	if got := appState.ChatMessageAlignment(); got != models.MessageAlignmentLeftOnly {
		t.Fatalf("expected ChatMessageAlignment to become left_only, got %q", got)
	}
	if got := appState.Store.LoadChatStyleConfig().MessageAlignment; got != models.MessageAlignmentLeftOnly {
		t.Fatalf("expected persisted MessageAlignment to be left_only, got %q", got)
	}
	outLeft := app.Find("preview-bubble-out-1")
	inLeft := app.Find("preview-bubble-in-1")
	if outLeft.Bounds().Origin.X > inLeft.Bounds().Origin.X {
		t.Fatalf("expected outgoing preview bubble (%v) to align left when Bubble Mode is off (incoming=%v)",
			outLeft.Bounds().Origin.X, inLeft.Bounds().Origin.X)
	}

	app.Press("switch-chat-bubble-mode")
	app.Settle()
	if !appState.BubbleMode() || appState.ChatMessageAlignment() != models.MessageAlignmentLeftRight {
		t.Fatalf("expected BubbleMode to return to true / left_right")
	}

	// Layout navigation row opens the Layout subpage
	if !app.Exists("nav-appearance-layout") {
		t.Fatalf("expected nav-appearance-layout to exist")
	}
	app.Press("nav-appearance-layout")
	app.Settle()
	if !layoutOpened {
		t.Fatalf("expected pressing nav-appearance-layout to invoke onOpenLayout")
	}

	// Wallpaper navigation row opens the Chat Wallpaper subpage; inline controls are moved out
	if app.Exists("slider-wallpaper-opacity") || app.Exists("switch-wallpaper-blur") {
		t.Fatalf("expected wallpaper controls to live on the dedicated wallpaper subpage, not on appearance.Page")
	}
	if !app.Exists("nav-appearance-wallpaper") {
		t.Fatalf("expected nav-appearance-wallpaper to exist")
	}
	app.Press("nav-appearance-wallpaper")
	app.Settle()
	if !wallpaperOpened {
		t.Fatalf("expected pressing nav-appearance-wallpaper to invoke onOpenWallpaper")
	}

	// Theme preset + primary accent color independence
	app.Press("btn-theme-preset-" + theme.PresetTGDay)
	app.Settle()
	if got := appState.ThemePreset.Get(); got != theme.PresetTGDay {
		t.Fatalf("expected ThemePreset=%q, got %q", theme.PresetTGDay, got)
	}

	app.Press("btn-accent-green")
	app.Settle()
	if got := appState.AccentColor.Get(); got != "#4b9e48" {
		t.Fatalf("expected AccentColor=#4b9e48, got %q", got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got != "#4b9e48" {
		t.Fatalf("expected active Theme.Accent()=#4b9e48, got %q", got)
	}
	if got := appState.Store.LoadAccentColor(); got != "#4b9e48" {
		t.Fatalf("expected persisted AccentColor=#4b9e48, got %q", got)
	}

	// Switching theme preset keeps custom primary color active
	app.Press("btn-theme-preset-" + theme.PresetTGNight)
	app.Settle()
	if got := appState.ThemePreset.Get(); got != theme.PresetTGNight {
		t.Fatalf("expected ThemePreset=%q, got %q", theme.PresetTGNight, got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got != "#4b9e48" {
		t.Fatalf("expected custom accent #4b9e48 to persist across theme preset switch, got %q", got)
	}

	// Resetting to theme default accent restores theme preset accent
	app.Press("btn-accent-default")
	app.Settle()
	if got := appState.AccentColor.Get(); got != "" {
		t.Fatalf("expected AccentColor to reset to empty, got %q", got)
	}
	if got := theme.FormatHex(appState.Theme.Accent()); got == "#4b9e48" {
		t.Fatalf("expected Theme.Accent() to revert to theme default, still %q", got)
	}
}

func TestLayoutPagePreviewAndSwitches(t *testing.T) {
	var appState *state.AppState

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(680)},
			Children: []core.Node{
				LayoutPage(cx, appState),
			},
		}
	})
	app.Settle()

	if !app.Exists("layout-preview-banner") {
		t.Fatalf("expected layout-preview-banner to exist")
	}
	if got := LayoutSummary(appState); got != "标准平铺" {
		t.Fatalf("expected default LayoutSummary to be 标准平铺, got %q", got)
	}
	if app.Find("layout-preview-sidebar").Style.CornerRadius != 0 ||
		app.Find("layout-preview-center").Style.CornerRadius != 0 ||
		app.Find("layout-preview-right").Style.CornerRadius != 0 {
		t.Fatalf("expected all 3 preview columns to default to CornerRadius 0")
	}

	// Enable sidebar card
	app.Press("switch-layout-sidebar-card")
	app.Settle()
	if !appState.InsetLayout() || appState.CenterInsetLayout() || appState.RightPanelInsetLayout() {
		t.Fatalf("expected only InsetLayout=true")
	}
	if got := appState.Store.LoadChatStyleConfig().InsetLayout; !got {
		t.Fatalf("expected persisted InsetLayout to be true")
	}
	if got := LayoutSummary(appState); got != "侧边栏卡片" {
		t.Fatalf("expected LayoutSummary=侧边栏卡片, got %q", got)
	}
	if app.Find("layout-preview-sidebar").Style.CornerRadius == 0 {
		t.Fatalf("expected preview sidebar to have rounded corners")
	}
	if app.Find("layout-preview-center").Style.CornerRadius != 0 || app.Find("layout-preview-right").Style.CornerRadius != 0 {
		t.Fatalf("expected center and right preview columns to remain flat")
	}

	// Enable center area card
	app.Press("switch-layout-center-card")
	app.Settle()
	if !appState.CenterInsetLayout() {
		t.Fatalf("expected CenterInsetLayout to become true")
	}
	if got := appState.Store.LoadChatStyleConfig().CenterInset; !got {
		t.Fatalf("expected persisted CenterInset to be true")
	}
	if got := LayoutSummary(appState); got != "侧边栏 · 中心区域" {
		t.Fatalf("expected LayoutSummary=侧边栏 · 中心区域, got %q", got)
	}
	if app.Find("layout-preview-center").Style.CornerRadius == 0 {
		t.Fatalf("expected preview center to have rounded corners")
	}

	// Enable right more panel card (all 3 columns): center + right combine into one panel, sidebar border hides
	app.Press("switch-layout-right-card")
	app.Settle()
	if !appState.RightPanelInsetLayout() {
		t.Fatalf("expected RightPanelInsetLayout to become true")
	}
	if got := appState.Store.LoadChatStyleConfig().RightPanelInset; !got {
		t.Fatalf("expected persisted RightPanelInset to be true")
	}
	if got := LayoutSummary(appState); got != "全三栏卡片" {
		t.Fatalf("expected LayoutSummary=全三栏卡片, got %q", got)
	}
	if app.Find("layout-preview-combined").Style.CornerRadius == 0 {
		t.Fatalf("expected layout-preview-combined to have rounded corners when center & right cards are both enabled")
	}
	if app.Find("layout-preview-center").Style.CornerRadius != 0 || app.Find("layout-preview-right").Style.CornerRadius != 0 {
		t.Fatalf("expected center and right preview inner views to have CornerRadius 0 when combined")
	}
	if app.Find("layout-preview-right").Style.Borders != (core.Edges{Left: 1}) {
		t.Fatalf("expected preview right panel to keep left divider border when combined with center card, got %+v", app.Find("layout-preview-right").Style.Borders)
	}
	if app.Find("layout-preview-sidebar").Style.Borders != (core.Edges{}) {
		t.Fatalf("expected preview sidebar borders to hide when center card is enabled, got %+v", app.Find("layout-preview-sidebar").Style.Borders)
	}

	// Disable sidebar card while keeping center & right cards
	app.Press("switch-layout-sidebar-card")
	app.Settle()
	if appState.InsetLayout() || !appState.CenterInsetLayout() || !appState.RightPanelInsetLayout() {
		t.Fatalf("expected sidebar=false, center=true, right=true")
	}
	if got := LayoutSummary(appState); got != "中心区域 · 更多面板" {
		t.Fatalf("expected LayoutSummary=中心区域 · 更多面板, got %q", got)
	}
	if app.Find("layout-preview-sidebar").Style.CornerRadius != 0 {
		t.Fatalf("expected preview sidebar CornerRadius 0 after disabling sidebar card")
	}

	// Unified panel corner radius slider & live preview scaling
	if !app.Exists("slider-layout-panel-radius") {
		t.Fatalf("expected slider-layout-panel-radius to exist")
	}
	if got := appState.PanelCornerRadius(); got != 14 {
		t.Fatalf("expected default PanelCornerRadius=14, got %v", got)
	}
	appState.SetPanelCornerRadius(22)
	app.Settle()
	if got := appState.PanelCornerRadius(); got != 22 {
		t.Fatalf("expected PanelCornerRadius=22, got %v", got)
	}
	if got := appState.Store.LoadChatStyleConfig().EffectivePanelCornerRadius(); got != 22 {
		t.Fatalf("expected persisted EffectivePanelCornerRadius=22, got %v", got)
	}
	if got := app.Find("layout-preview-combined").Style.CornerRadius; got != 14 {
		t.Fatalf("expected scaled combined preview CornerRadius=14 for radius 22, got %v", got)
	}
}

func TestAppearanceMaterialSelectOptionsByPlatform(t *testing.T) {
	for _, tc := range []struct {
		name      string
		env       core.Environment
		wantGlass bool
	}{
		{name: "macOS includes Liquid Glass", env: core.Environment{OS: core.OSMacOS}, wantGlass: true},
		{name: "iOS includes Liquid Glass", env: core.Environment{OS: core.OSIOS}, wantGlass: true},
		{name: "Android only has Solid and Blur", env: core.Environment{OS: core.OSAndroid}, wantGlass: false},
		{name: "Windows only has Solid and Blur", env: core.Environment{OS: core.OSWindows}, wantGlass: false},
		{name: "Linux only has Solid and Blur", env: core.Environment{OS: core.OSLinux}, wantGlass: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var appState *state.AppState
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				appState = state.NewAppState(cx)
				return Page(cx, appState, func() {}, func() {})
			}, nsgotest.Environment(tc.env))
			app.Resize(600, 800)
			app.Settle()

			sel := app.Find("select-appearance-material")
			if sel == nil {
				t.Fatalf("[%s] expected select-appearance-material to exist", tc.name)
			}
			app.Press("select-appearance-material")
			app.Settle()

			if app.Find("select-appearance-material-0") == nil {
				t.Fatalf("[%s] expected select-appearance-material-0 (多色) to be present", tc.name)
			}
			if app.Find("select-appearance-material-1") == nil {
				t.Fatalf("[%s] expected select-appearance-material-1 to be present", tc.name)
			}
			if len(app.QueryMounted("select-appearance-material-2")) != 0 {
				t.Fatalf("[%s] expected no third material option", tc.name)
			}

			app.Press("select-appearance-material-0")
			app.Settle()
			if got := appState.GeneralConfig.Get().Material; got != "solid" {
				t.Fatalf("[%s] expected Material=solid after selecting 多色, got %q", tc.name, got)
			}
			if got := appState.Store.LoadGeneralConfig().Material; got != "solid" {
				t.Fatalf("[%s] expected persisted Material=solid, got %q", tc.name, got)
			}

			wantSecond := models.MaterialBlur
			if tc.wantGlass {
				wantSecond = models.MaterialGlass
			}
			app.Press("select-appearance-material")
			app.Settle()
			app.Press("select-appearance-material-1")
			app.Settle()
			if got := appState.GeneralConfig.Get().Material; got != wantSecond {
				t.Fatalf("[%s] expected Material=%q after selecting option 1, got %q", tc.name, wantSecond, got)
			}
			if got := appState.Store.LoadGeneralConfig().Material; got != wantSecond {
				t.Fatalf("[%s] expected persisted Material=%q, got %q", tc.name, wantSecond, got)
			}
		})
	}
}

func TestAppearanceSidebarTabLabelsDefaultAndToggle(t *testing.T) {
	for _, tc := range []struct {
		name        string
		env         core.Environment
		wantDefault bool
	}{
		{name: "Android defaults to enabled", env: core.Environment{OS: core.OSAndroid}, wantDefault: true},
		{name: "macOS defaults to disabled", env: core.Environment{OS: core.OSMacOS}, wantDefault: false},
		{name: "Windows defaults to disabled", env: core.Environment{OS: core.OSWindows}, wantDefault: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var appState *state.AppState
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				appState = state.NewAppState(cx)
				return Page(cx, appState, func() {}, func() {})
			}, nsgotest.Environment(tc.env))
			app.Resize(600, 800)
			app.Settle()

			if len(app.QueryMounted("switch-sidebar-tab-labels")) == 0 {
				t.Fatalf("[%s] expected switch-sidebar-tab-labels to be mounted", tc.name)
			}
			isAndroid := tc.env.OS == core.OSAndroid
			if got := appState.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid); got != tc.wantDefault {
				t.Fatalf("[%s] expected default EffectiveSidebarTabLabels=%v, got %v", tc.name, tc.wantDefault, got)
			}

			if isAndroid {
				appState.SetSidebarTabLabels(!tc.wantDefault)
			} else {
				app.Press("switch-sidebar-tab-labels")
			}
			app.Settle()
			if got := appState.ChatStyleConfig.Get().EffectiveSidebarTabLabels(isAndroid); got != !tc.wantDefault {
				t.Fatalf("[%s] expected toggled EffectiveSidebarTabLabels=%v, got %v", tc.name, !tc.wantDefault, got)
			}
			if got := appState.Store.LoadChatStyleConfig().EffectiveSidebarTabLabels(isAndroid); got != !tc.wantDefault {
				t.Fatalf("[%s] expected persisted EffectiveSidebarTabLabels=%v, got %v", tc.name, !tc.wantDefault, got)
			}
		})
	}
}

func TestWallpaperPageControls(t *testing.T) {
	var appState *state.AppState
	galleryOpened := false

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(680)},
			Children: []core.Node{
				WallpaperPage(cx, appState, func() { galleryOpened = true }),
			},
		}
	})
	app.Settle()

	if !app.Exists("settings-appearance-wallpaper-page") {
		t.Fatalf("expected settings-appearance-wallpaper-page to exist")
	}
	if !app.Exists("btn-wallpaper-gallery") {
		t.Fatalf("expected btn-wallpaper-gallery to exist")
	}
	if !app.Exists("btn-wallpaper-file") {
		t.Fatalf("expected btn-wallpaper-file to exist")
	}
	if !app.Exists("slider-wallpaper-opacity") {
		t.Fatalf("expected slider-wallpaper-opacity to exist")
	}
	if !app.Exists("switch-wallpaper-blur") {
		t.Fatalf("expected switch-wallpaper-blur to exist")
	}

	app.Press("btn-wallpaper-gallery")
	app.Settle()
	if !galleryOpened {
		t.Fatalf("expected pressing btn-wallpaper-gallery to invoke onOpenGallery")
	}

	initialBlur := appState.WallpaperConfig.Get().Blur
	app.Press("switch-wallpaper-blur")
	app.Settle()
	if got := appState.WallpaperConfig.Get().Blur; got == initialBlur {
		t.Fatalf("expected switch-wallpaper-blur to toggle Blur from %v", initialBlur)
	}

	appState.SelectWallpaper("pattern-dots")
	app.Settle()
	if !app.Exists("btn-wallpaper-clear") {
		t.Fatalf("expected btn-wallpaper-clear to appear when a wallpaper is active")
	}
	app.Press("btn-wallpaper-clear")
	app.Settle()
	if got := appState.ActiveWallpaperID.Get(); got != "" {
		t.Fatalf("expected ActiveWallpaperID to clear after pressing btn-wallpaper-clear, got %q", got)
	}
}

func TestRenderWallpaperLayerBlurOnLinux(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(600)},
			Children: []core.Node{
				core.Dynamic(func(cx *core.Scope) core.Node {
					wp := appState.ActiveWallpaper()
					if wp == nil {
						return nil
					}
					return RenderWallpaperLayer(cx, appState, *wp, false)
				}),
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}))

	// Raster wallpaper (PNG): uses pre-blurred cached PNG bytes without real-time BlurRadius shaders.
	appState.SelectWallpaper("builtin:flowers_cutout.png")
	appState.SetWallpaperBlur(false)
	app.Settle()

	unblurredNode := RenderWallpaperLayer(nil, appState, *appState.ActiveWallpaper(), false)
	imgUnblurred, ok := unblurredNode.(core.Image)
	if !ok {
		t.Fatalf("expected core.Image for PNG wallpaper, got %T", unblurredNode)
	}
	if imgUnblurred.BlurRadius != 0 {
		t.Fatalf("expected BlurRadius=0 when Blur is off, got %v", imgUnblurred.BlurRadius)
	}

	appState.SetWallpaperBlur(true)
	app.Settle()
	blurredNode := RenderWallpaperLayer(nil, appState, *appState.ActiveWallpaper(), false)
	imgBlurred, ok := blurredNode.(core.Image)
	if !ok {
		t.Fatalf("expected core.Image for PNG wallpaper, got %T", blurredNode)
	}
	if imgBlurred.BlurRadius != 0 {
		t.Fatalf("expected BlurRadius=0 (pre-blurred, no real-time shader), got %v", imgBlurred.BlurRadius)
	}
	if len(imgBlurred.Source.Data) == 0 || len(imgBlurred.Source.Data) == len(imgUnblurred.Source.Data) {
		t.Fatalf("expected pre-blurred PNG bytes to differ from raw bytes (blurred=%d raw=%d)", len(imgBlurred.Source.Data), len(imgUnblurred.Source.Data))
	}

	// SVG wallpaper: softens opacity without real-time blur Filters.
	appState.SelectWallpaper("builtin:pattern-1.svg")
	app.Settle()
	svgNode := RenderWallpaperLayer(nil, appState, *appState.ActiveWallpaper(), false)
	svgBlurred, ok := svgNode.(core.SVGView)
	if !ok {
		t.Fatalf("expected core.SVGView for SVG wallpaper, got %T", svgNode)
	}
	if len(svgBlurred.Style.Filters) != 0 {
		t.Fatalf("expected SVGView to avoid real-time blur Filters, got %+v", svgBlurred.Style.Filters)
	}
}

func TestWallpaperBaseColorAndPatternColorControls(t *testing.T) {
	var appState *state.AppState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		appState = state.NewAppState(cx)
		return core.View{
			Style: core.Style{Width: core.Pt(420), Height: core.Pt(900)},
			Children: []core.Node{
				WallpaperPage(cx, appState, nil),
			},
		}
	})

	for _, id := range []string{
		"btn-wallpaper-base-none",
		"btn-wallpaper-base-solid",
		"btn-wallpaper-base-gradient",
		"btn-pattern-color-default",
		"colorwell-wallpaper-pattern",
	} {
		if !app.Exists(id) {
			t.Fatalf("expected %s to exist on WallpaperPage", id)
		}
	}

	if got := RenderChatBackground(nil, appState); got != nil {
		t.Fatalf("expected RenderChatBackground to be nil when no wallpaper or base color is set")
	}

	// Switch to solid base color and choose a preset.
	app.Press("btn-wallpaper-base-solid")
	app.Settle()
	if appState.WallpaperConfig.Get().BaseType != models.WallpaperBaseSolid {
		t.Fatalf("expected BaseType=solid, got %q", appState.WallpaperConfig.Get().BaseType)
	}
	if !app.Exists("colorwell-wallpaper-base-start") {
		t.Fatalf("expected colorwell-wallpaper-base-start in solid mode")
	}
	app.Press("btn-solid-preset-1e293b")
	app.Settle()
	if got := appState.WallpaperConfig.Get().BaseColor; got != "#1e293b" {
		t.Fatalf("expected BaseColor=#1e293b, got %q", got)
	}

	// Switch to gradient base color, pick a preset, and swap colors.
	app.Press("btn-wallpaper-base-gradient")
	app.Settle()
	if !app.Exists("colorwell-wallpaper-base-end") || !app.Exists("slider-wallpaper-base-angle") {
		t.Fatalf("expected gradient controls in gradient mode")
	}
	app.Press("btn-gradient-preset-sunset-glow")
	app.Settle()
	cfg := appState.WallpaperConfig.Get()
	if cfg.BaseColor != "#f472b6" || cfg.BaseColorEnd != "#fb923c" {
		t.Fatalf("unexpected gradient preset colors: %+v", cfg)
	}
	app.Press("btn-wallpaper-gradient-swap")
	app.Settle()
	cfg = appState.WallpaperConfig.Get()
	if cfg.BaseColor != "#fb923c" || cfg.BaseColorEnd != "#f472b6" {
		t.Fatalf("expected swapped gradient colors, got %+v", cfg)
	}

	// Verify RenderChatBackground renders gradient even without an active image/pattern.
	bgNode := RenderChatBackground(nil, appState)
	bgView, ok := bgNode.(core.View)
	if !ok {
		t.Fatalf("expected core.View from RenderChatBackground, got %T", bgNode)
	}
	bgStyle := bgView.StyleFunc()
	if len(bgStyle.Gradients) != 1 {
		t.Fatalf("expected 1 linear gradient in WallpaperBaseStyle, got %d", len(bgStyle.Gradients))
	}

	// Select an SVG pattern and customize its color.
	appState.SelectWallpaper("builtin:pattern-1.svg")
	app.Press("btn-pattern-preset-ffffff")
	app.Settle()
	if got := appState.WallpaperConfig.Get().PatternColor; got != "#ffffff" {
		t.Fatalf("expected PatternColor=#ffffff, got %q", got)
	}
	svgNode := RenderWallpaperLayer(nil, appState, *appState.ActiveWallpaper(), false)
	svgView, ok := svgNode.(core.SVGView)
	if !ok {
		t.Fatalf("expected core.SVGView, got %T", svgNode)
	}
	if gotColor := svgView.StyleFunc().Color; gotColor != core.RGB(0xFFFFFF) {
		t.Fatalf("expected SVGView Color=#ffffff, got %#x", gotColor)
	}

	// Reset pattern color back to theme default.
	app.Press("btn-pattern-color-default")
	app.Settle()
	if got := appState.WallpaperConfig.Get().PatternColor; got != "" {
		t.Fatalf("expected PatternColor cleared, got %q", got)
	}

	// Clear all via btn-wallpaper-clear.
	app.Press("btn-wallpaper-clear")
	app.Settle()
	if appState.ActiveWallpaperID.Get() != "" || appState.WallpaperConfig.Get().HasBaseColor() {
		t.Fatalf("expected wallpaper and base color cleared, got id=%q cfg=%+v", appState.ActiveWallpaperID.Get(), appState.WallpaperConfig.Get())
	}
}
