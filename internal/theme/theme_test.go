package theme

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestBuildRegistersAllCustomRoles(t *testing.T) {
	th := New()
	if th == nil {
		t.Fatal("New() returned nil theme")
	}

	requiredRoles := []string{
		"inset", "raised", "field", "fieldBorder", "line", "faint",
		"accentFill", "light", "onLight", "track", "knob", "code", "info", "down",
		roleBrand, roleOnBrand, roleScrim, roleOverlay, roleOverlayStrong, roleOnOverlay,
		roleShadowSubtle, roleShadowMedium, roleShadowStrong,
		roleGlassSurface, roleGlassHeader, roleAccentTint, roleFocusRing, roleTrackMuted,
		roleSidebarHover, roleSidebarSelected, roleSidebarSelectedText, roleSidebarSelectedMute,
	}

	for name, pal := range map[string]core.Palette{"light": th.Light, "dark": th.Dark} {
		for _, role := range requiredRoles {
			if _, ok := pal.Color(role); !ok {
				t.Errorf("%s palette missing role %q", name, role)
			}
		}
	}
}

func TestDefaultOAuthHTMLColors(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.OAuthHTML.Brand != "#3370ff" {
		t.Fatalf("OAuthHTML.Brand = %q, want #3370ff", cfg.OAuthHTML.Brand)
	}
	if cfg.OAuthHTML.Background == "" || cfg.OAuthHTML.Card == "" || cfg.OAuthHTML.Danger == "" {
		t.Fatalf("OAuthHTML colors should all be populated: %+v", cfg.OAuthHTML)
	}
}

func TestApplyAccentOverridePreservesBaseAndOverridesAccent(t *testing.T) {
	col, ok := ParseHexColor("#4B9E48")
	if !ok {
		t.Fatal("ParseHexColor failed")
	}
	if got := FormatHex(col); got != "#4b9e48" {
		t.Fatalf("FormatHex = %q, want #4b9e48", got)
	}

	base := PresetByID(PresetTGDay).Theme
	overridden := ApplyAccentOverride(base, col)

	if overridden.Light.Accent != col || overridden.Dark.Accent != col {
		t.Fatalf("expected Light/Dark Accent to be %v, got light=%v dark=%v", col, overridden.Light.Accent, overridden.Dark.Accent)
	}
	if got, ok := overridden.Light.Color("accentFill"); !ok || got != col {
		t.Fatalf("expected light accentFill=%v, got %v (ok=%v)", col, got, ok)
	}
	if got, ok := overridden.Light.Color(roleSidebarSelected); !ok || got != col {
		t.Fatalf("expected light sidebarSelected=%v, got %v (ok=%v)", col, got, ok)
	}
	if overridden.Light.Background != base.Light.Background {
		t.Fatalf("expected base Light.Background preserved")
	}
}
