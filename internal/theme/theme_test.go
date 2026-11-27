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
