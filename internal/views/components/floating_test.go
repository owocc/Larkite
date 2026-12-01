package components

import (
	"testing"

	"github.com/larkite/larkite/internal/models"
	"github.com/larkite/larkite/internal/theme"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestFloatingComponentsGlassAndSolidModes(t *testing.T) {
	var glassSig *core.Signal[bool]
	var tabSig *core.Signal[string]

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(theme.New())
		tColors := theme.Of(cx)
		glassSig = core.NewSignal(cx, true)
		tabSig = core.NewSignal(cx, "a")

		return core.View{
			Style: core.Style{Padding: core.All(16), Gap: 12},
			Children: []core.Node{
				FloatingPill{
					Theme:  tColors,
					Glass:  glassSig.Get,
					TestID: "test-floating-pill",
					Style:  core.Style{Width: core.Pt(120), Height: core.Pt(40)},
				},
				FloatingIconButton{
					Theme:   tColors,
					Glass:   glassSig.Get,
					Icon:    lucide.ChevronLeft,
					Label:   "Back",
					TestID:  "test-floating-icon-btn",
					PillID:  "test-floating-icon-pill",
					OnPress: func() {},
				},
				SegmentedTabs[string]{
					Theme:    tColors,
					Glass:    glassSig.Get,
					TestID:   "test-glass-tabs",
					Value:    tabSig.Get,
					OnChange: tabSig.Set,
					Options: []ui.Option[string]{
						{Value: "a", Label: "A", TestID: "tab-a"},
						{Value: "b", Label: "B", TestID: "tab-b"},
					},
				},
			},
		}
	}, nsgotest.Environment(core.Environment{
		OS:        core.OSMacOS,
		OSVersion: core.OSVersion{Major: 26},
		Idiom:     core.IdiomDesktop,
	}))
	app.Resize(400, 300)
	app.Settle()

	for _, id := range []string{"test-floating-pill", "test-floating-icon-pill", "test-glass-tabs"} {
		v := app.Find(id)
		if v == nil {
			t.Fatalf("expected %s to exist", id)
		}
		if v.Style.Glass != core.GlassRegular {
			t.Fatalf("expected %s GlassRegular when glass=true, got %v", id, v.Style.Glass)
		}
		if v.Style.Effects == nil || len(v.Style.Effects.BackdropFilters) == 0 {
			t.Fatalf("expected %s to have backdrop blur when glass=true", id)
		}
		if v.Style.Background != 0 {
			t.Fatalf("expected %s to have no background tint when glass=true, got %#08x", id, uint32(v.Style.Background))
		}
		if len(v.Style.Effects.Shadows) > 0 {
			t.Fatalf("expected %s to have no custom shadows when glass=true, got %+v", id, v.Style.Effects.Shadows)
		}
	}

	tabsView := app.Find("test-glass-tabs")
	if tabsView == nil || len(tabsView.Children) == 0 || len(tabsView.Children[0].Children) == 0 {
		t.Fatal("expected test-glass-tabs and its indicator child to exist")
	}
	// At rest when Liquid Glass is enabled, the indicator uses a subtle translucent highlight without blocking the glass.
	indRest := tabsView.Children[0].Children[0]
	if indRest.Style.Glass != core.GlassNone {
		t.Fatalf("expected resting tab indicator to use translucent highlight (GlassNone), got %v", indRest.Style.Glass)
	}
	if indRest.Style.Background == 0 || indRest.Style.Background&0xff == 0xff {
		t.Fatalf("expected resting tab indicator to have translucent highlight in glass mode, got %#08x", uint32(indRest.Style.Background))
	}

	app.Press("tab-b")
	app.Settle()
	if tabSig.Get() != "b" {
		t.Fatalf("expected tabSig=b after pressing tab-b, got %q", tabSig.Get())
	}

	// While dragging with Liquid Glass enabled, the indicator lifts above tabs (GlassClear + Scale >= 1.3),
	// and the tab contents shrink slightly (Scale < 1.0) so the glass lens refracts them.
	app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabsView.ID, Phase: core.GestureBegan, Point: core.Point{X: -12}})
	app.Settle()
	indDrag := app.Find("test-glass-tabs-indicator")
	if indDrag == nil {
		t.Fatal("expected test-glass-tabs-indicator to exist")
	}
	if indDrag.Style.Glass != core.GlassClear || !indDrag.Style.GlassInteractive {
		t.Fatalf("expected dragging tab indicator to enable GlassClear + GlassInteractive, got Glass=%v Interactive=%v",
			indDrag.Style.Glass, indDrag.Style.GlassInteractive)
	}
	if indDrag.Style.Background != 0 {
		t.Fatalf("expected dragging tab indicator to have no tint overlay (Background=0), got %#08x", uint32(indDrag.Style.Background))
	}
	if indDrag.Style.Effects == nil || len(indDrag.Style.Effects.BackdropFilters) == 0 {
		t.Fatal("expected dragging tab indicator to have backdrop blur when Liquid Glass is enabled")
	}
	if indDrag.Style.Transform.Scale < 1.3 {
		t.Fatalf("expected dragging tab indicator to scale outside the bar (>= 1.3), got %v", indDrag.Style.Transform.Scale)
	}
	dragTab := app.Find("tab-a")
	if dragTab == nil || dragTab.Style.Transform.Scale != 0 {
		t.Fatalf("expected tab content to stay at fixed size (Scale=0) while dragging lens, got %+v", dragTab.Style.Transform)
	}

	app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabsView.ID, Phase: core.GestureEnded, Point: core.Point{X: -180}})
	app.Settle()
	if tabSig.Get() != "a" {
		t.Fatalf("expected dragging left on test-glass-tabs to select tab-a, got %q", tabSig.Get())
	}
	indAfter := app.Find("test-glass-tabs").Children[0].Children[0]
	if indAfter.Style.Glass != core.GlassNone || indAfter.Style.Transform.Scale != 0 {
		t.Fatalf("expected tab indicator to return to solid fill without scale after drag ends, got Glass=%v Scale=%v",
			indAfter.Style.Glass, indAfter.Style.Transform.Scale)
	}

	glassSig.Set(false)
	app.Settle()

	for _, id := range []string{"test-floating-pill", "test-floating-icon-pill", "test-glass-tabs"} {
		v := app.Find(id)
		if v == nil {
			t.Fatalf("expected %s to exist when glass=false", id)
		}
		if v.Style.Glass != core.GlassNone {
			t.Fatalf("expected %s GlassNone when glass=false, got %v", id, v.Style.Glass)
		}
		if v.Style.Effects != nil && len(v.Style.Effects.BackdropFilters) > 0 {
			t.Fatalf("expected %s to have no backdrop blur when glass=false", id)
		}
		if v.Style.Background&0xff != 0xff {
			t.Fatalf("expected %s solid opaque background when glass=false, got %#08x", id, uint32(v.Style.Background))
		}
		if v.Style.BorderWidth != 0 || v.Style.Borders != (core.Edges{}) {
			t.Fatalf("expected %s to have no border when glass=false, got BorderWidth=%v Borders=%+v", id, v.Style.BorderWidth, v.Style.Borders)
		}
	}

	solidTabs := app.Find("test-glass-tabs")
	indSolid := solidTabs.Children[0].Children[0]
	if indSolid.Style.Glass != core.GlassNone || indSolid.Style.GlassInteractive {
		t.Fatalf("expected solid tab indicator GlassNone and !GlassInteractive, got Glass=%v Interactive=%v",
			indSolid.Style.Glass, indSolid.Style.GlassInteractive)
	}
	if indSolid.Style.Effects != nil && (len(indSolid.Style.Effects.BackdropFilters) > 0 || len(indSolid.Style.Effects.Shadows) > 0) {
		t.Fatalf("expected solid tab indicator to have no blur or shadows, got %+v", indSolid.Style.Effects)
	}
	if indSolid.Style.Background&0xff != 0xff {
		t.Fatalf("expected solid tab indicator to have opaque solid background, got %#08x", uint32(indSolid.Style.Background))
	}

	// Dragging right still works when Liquid Glass is disabled, without Liquid Glass or scaling.
	app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: solidTabs.ID, Phase: core.GestureBegan, Point: core.Point{X: 12}})
	app.Settle()
	indSolidDrag := app.Find("test-glass-tabs").Children[0].Children[0]
	if indSolidDrag.Style.Glass != core.GlassNone || indSolidDrag.Style.Transform.Scale != 0 {
		t.Fatalf("expected solid drag indicator GlassNone and Scale=0, got Glass=%v Scale=%v",
			indSolidDrag.Style.Glass, indSolidDrag.Style.Transform.Scale)
	}
	app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: solidTabs.ID, Phase: core.GestureEnded, Point: core.Point{X: 180}})
	app.Settle()
	if tabSig.Get() != "b" {
		t.Fatalf("expected dragging right on solid test-glass-tabs to select tab-b, got %q", tabSig.Get())
	}
}

func TestFloatingPlatformAndAccessibilityFallbacks(t *testing.T) {
	renderTabs := func(t *testing.T, env core.Environment) (*nsgotest.App, *nsgotest.View) {
		t.Helper()
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			cx.SetTheme(theme.New())
			tColors := theme.Of(cx)
			tabSig := core.NewSignal(cx, "a")
			return core.View{
				Style: core.Style{Padding: core.All(16), Gap: 12},
				Children: []core.Node{
					FloatingPill{
						Theme:  tColors,
						Glass:  func() bool { return true },
						TestID: "env-pill",
						Style:  core.Style{Width: core.Pt(120), Height: core.Pt(40)},
					},
					SegmentedTabs[string]{
						Theme:    tColors,
						Glass:    func() bool { return true },
						TestID:   "env-tabs",
						Value:    tabSig.Get,
						OnChange: tabSig.Set,
						Options: []ui.Option[string]{
							{Value: "a", Label: "A", TestID: "env-tab-a"},
							{Value: "b", Label: "B", TestID: "env-tab-b"},
						},
					},
				},
			}
		}, nsgotest.Environment(env))
		app.Resize(400, 300)
		app.Settle()
		return app, app.Find("env-tabs")
	}

	t.Run("macOS 26 uses native GlassRegular", func(t *testing.T) {
		app, tabs := renderTabs(t, core.Environment{
			OS:        core.OSMacOS,
			OSVersion: core.OSVersion{Major: 26, Minor: 0},
		})
		pill := app.Find("env-pill")
		if pill.Style.Glass != core.GlassRegular {
			t.Fatalf("expected GlassRegular on macOS 26, got %v", pill.Style.Glass)
		}
		app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabs.ID, Phase: core.GestureBegan, Point: core.Point{X: 12}})
		app.Settle()
		ind := app.Find("env-tabs-indicator")
		if ind.Style.Glass != core.GlassClear || ind.Style.Transform.Scale < 1.3 {
			t.Fatalf("expected lifted GlassClear on macOS 26 drag, got Glass=%v Scale=%v", ind.Style.Glass, ind.Style.Transform.Scale)
		}
	})

	t.Run("macOS 26 dark mode adds subtle 15% black tint to GlassRegular", func(t *testing.T) {
		app, _ := renderTabs(t, core.Environment{
			OS:        core.OSMacOS,
			OSVersion: core.OSVersion{Major: 26, Minor: 0},
			Dark:      true,
		})
		pill := app.Find("env-pill")
		if pill.Style.Glass != core.GlassRegular {
			t.Fatalf("expected GlassRegular in dark mode, got %v", pill.Style.Glass)
		}
		if pill.Style.Background != ui.Alpha(core.RGB(0x000000), 0.15) {
			t.Fatalf("expected 15%% black tint on dark-mode GlassRegular, got %#08x", uint32(pill.Style.Background))
		}
	})

	t.Run("macOS 15 degrades to blur without GlassClear", func(t *testing.T) {
		app, tabs := renderTabs(t, core.Environment{
			OS:        core.OSMacOS,
			OSVersion: core.OSVersion{Major: 15, Minor: 2},
		})
		pill := app.Find("env-pill")
		if pill.Style.Glass != core.GlassNone {
			t.Fatalf("expected GlassNone on macOS 15, got %v", pill.Style.Glass)
		}
		if pill.Style.Effects == nil || len(pill.Style.Effects.BackdropFilters) == 0 {
			t.Fatal("expected backdrop blur fallback on macOS 15")
		}
		if pill.Style.BorderWidth != 0 || pill.Style.Borders != (core.Edges{}) {
			t.Fatalf("expected macOS 15 blur pill to have no border, got BorderWidth=%v Borders=%+v", pill.Style.BorderWidth, pill.Style.Borders)
		}
		app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabs.ID, Phase: core.GestureBegan, Point: core.Point{X: 12}})
		app.Settle()
		ind := app.Find("env-tabs-indicator")
		if ind.Style.Glass != core.GlassNone || ind.Style.Transform.Scale < 1.2 || ind.Style.Effects == nil || len(ind.Style.Effects.BackdropFilters) == 0 {
			t.Fatalf("expected blurred lifted fallback on macOS 15 drag, got Glass=%v Scale=%v Effects=%+v",
				ind.Style.Glass, ind.Style.Transform.Scale, ind.Style.Effects)
		}
		if ind.Style.BorderWidth != 0 || ind.Style.Borders != (core.Edges{}) {
			t.Fatalf("expected macOS 15 lifted tab indicator to have no border, got BorderWidth=%v Borders=%+v", ind.Style.BorderWidth, ind.Style.Borders)
		}
	})

	for _, tc := range []struct {
		name string
		env  core.Environment
	}{
		{name: "Windows degrades to solid", env: core.Environment{OS: core.OSWindows}},
		{name: "Linux degrades to solid", env: core.Environment{OS: core.OSLinux}},
		{name: "IncreaseContrast degrades to solid", env: core.Environment{OS: core.OSMacOS, OSVersion: core.OSVersion{Major: 26}, IncreaseContrast: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, tabs := renderTabs(t, tc.env)
			pill := app.Find("env-pill")
			if pill.Style.Glass != core.GlassNone {
				t.Fatalf("expected GlassNone, got %v", pill.Style.Glass)
			}
			if pill.Style.Effects != nil && len(pill.Style.Effects.BackdropFilters) > 0 {
				t.Fatal("expected no backdrop blur in solid fallback")
			}
			if pill.Style.Background&0xff != 0xff {
				t.Fatalf("expected opaque solid background, got %#08x", uint32(pill.Style.Background))
			}
			app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabs.ID, Phase: core.GestureBegan, Point: core.Point{X: 12}})
			app.Settle()
			ind := app.Find("env-tabs").Children[0].Children[0]
			if ind.Style.Glass != core.GlassNone || ind.Style.Transform.Scale != 0 || ind.Style.Background&0xff != 0xff {
				t.Fatalf("expected solid drag indicator without glass/scale, got Glass=%v Scale=%v Bg=%#08x",
					ind.Style.Glass, ind.Style.Transform.Scale, uint32(ind.Style.Background))
			}
		})
	}

	t.Run("ReduceMotion disables drag lift and scale", func(t *testing.T) {
		app, tabs := renderTabs(t, core.Environment{
			OS:           core.OSMacOS,
			OSVersion:    core.OSVersion{Major: 26},
			ReduceMotion: true,
		})
		app.Report(nsgotest.Event{Kind: nsgotest.EventPan, ID: tabs.ID, Phase: core.GestureBegan, Point: core.Point{X: 12}})
		app.Settle()
		ind := app.Find("env-tabs").Children[0].Children[0]
		if ind.Style.Glass != core.GlassNone || ind.Style.Transform.Scale != 0 {
			t.Fatalf("expected ReduceMotion to disable lifted glass and scale, got Glass=%v Scale=%v",
				ind.Style.Glass, ind.Style.Transform.Scale)
		}
	})
}

func TestResolveSurfaceModeForMaterial(t *testing.T) {
	if got := ResolveSurfaceModeForMaterial(nil, models.MaterialSolid); got != SurfaceSolid {
		t.Fatalf("expected MaterialSolid -> SurfaceSolid, got %v", got)
	}
	if got := ResolveSurfaceModeForMaterial(nil, models.MaterialBlur); got != SurfaceBlur {
		t.Fatalf("expected MaterialBlur -> SurfaceBlur, got %v", got)
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		if got := ResolveSurfaceModeForMaterial(cx.Env(), models.MaterialBlur); got != SurfaceBlur {
			t.Fatalf("expected Android MaterialBlur -> SurfaceBlur, got %v", got)
		}
		if got := ResolveSurfaceModeForMaterial(cx.Env(), models.MaterialGlass); got != SurfaceBlur {
			t.Fatalf("expected Android MaterialGlass fallback -> SurfaceBlur, got %v", got)
		}
		mode := SurfaceBlur
		androidStyle := FloatingSurfaceStyle(FloatingSurfaceOptions{
			Theme:   theme.Of(cx),
			Mode:    &mode,
			Android: true,
		})
		if len(androidStyle.BackdropFilters) != 1 || androidStyle.BackdropFilters[0] != core.Blur(6) {
			t.Fatalf("expected Android SurfaceBlur to use Blur(6), got %+v", androidStyle.BackdropFilters)
		}
		if len(androidStyle.Shadows) != 0 {
			t.Fatalf("expected Android SurfaceBlur to omit shadows, got %+v", androidStyle.Shadows)
		}
		return core.View{}
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid}))
	_ = app
}
