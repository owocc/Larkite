package components

import (
	"testing"

	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSizeConfigDefaultAndMerge(t *testing.T) {
	def := DefaultSizeConfig()
	if def.FloatingButtonSize != 40 {
		t.Fatalf("expected default FloatingButtonSize=40, got %v", def.FloatingButtonSize)
	}
	if def.SegmentedTabHeight != 36 {
		t.Fatalf("expected default SegmentedTabHeight=36, got %v", def.SegmentedTabHeight)
	}
	if def.SearchInputHeight != 32 {
		t.Fatalf("expected default SearchInputHeight=32, got %v", def.SearchInputHeight)
	}
	if def.SettingsRowHeight != 40 {
		t.Fatalf("expected default SettingsRowHeight=40, got %v", def.SettingsRowHeight)
	}

	merged := def.Merge(AndroidSizeConfig())
	if merged.FloatingButtonSize != 48 {
		t.Fatalf("expected merged Android FloatingButtonSize=48, got %v", merged.FloatingButtonSize)
	}
	if merged.SettingsRowHeight != 48 {
		t.Fatalf("expected merged Android SettingsRowHeight=48, got %v", merged.SettingsRowHeight)
	}
	if merged.HeaderPillHeight != 48 {
		t.Fatalf("expected merged Android HeaderPillHeight=48, got %v", merged.HeaderPillHeight)
	}
	if merged.SidebarTabHeight != 46 {
		t.Fatalf("expected merged Android SidebarTabHeight=46, got %v", merged.SidebarTabHeight)
	}
	// Unspecified fields in AndroidSizeConfig remain at default values.
	if merged.FloatingButtonIconSize != def.FloatingButtonIconSize {
		t.Fatalf("expected merged FloatingButtonIconSize=%v, got %v", def.FloatingButtonIconSize, merged.FloatingButtonIconSize)
	}
	if merged.SearchInputHeight != def.SearchInputHeight {
		t.Fatalf("expected merged SearchInputHeight=%v, got %v", def.SearchInputHeight, merged.SearchInputHeight)
	}
}

func TestFloatingIconButtonSizeByPlatform(t *testing.T) {
	renderBtn := func(env core.Environment) *nsgotest.View {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.SetTheme(theme.New())
			return core.View{
				Style: core.Style{Padding: core.All(16)},
				Children: []core.Node{
					FloatingIconButton{
						Theme:   theme.Of(cx),
						Glass:   func() bool { return false },
						Icon:    lucide.ChevronLeft,
						Label:   "Back",
						TestID:  "size-btn",
						PillID:  "size-pill",
						OnPress: func() {},
					},
				},
			}
		}, nsgotest.Environment(env))
		app.Resize(300, 200)
		app.Settle()
		return app.Find("size-btn")
	}

	desktopBtn := renderBtn(core.Environment{OS: core.OSMacOS})
	if desktopBtn == nil || desktopBtn.Frame.Size.Width != 40 || desktopBtn.Frame.Size.Height != 40 {
		t.Fatalf("expected desktop FloatingIconButton 40x40, got %+v", desktopBtn)
	}

	androidBtn := renderBtn(core.Environment{OS: core.OSAndroid})
	if androidBtn == nil || androidBtn.Frame.Size.Width != 48 || androidBtn.Frame.Size.Height != 48 {
		t.Fatalf("expected Android FloatingIconButton 48x48, got %+v", androidBtn)
	}
}
