package models

import (
	"strings"
	"testing"
)

func TestEncodeAndParseSetupURL(t *testing.T) {
	in := SetupSharePayload{
		Brand:       BrandLark,
		Name:        "测试应用",
		AppID:       "cli_a1b2c3d4",
		AppSecret:   "sec_xyz123",
		RedirectURI: "http://127.0.0.1:9000/callback",
	}

	encoded := EncodeSetupURL(in)
	if !strings.HasPrefix(encoded, "larkite://setup?") {
		t.Fatalf("unexpected encoded URL: %s", encoded)
	}

	got, err := ParseSetupImport(encoded)
	if err != nil {
		t.Fatalf("ParseSetupImport failed: %v", err)
	}
	if got != in {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", got, in)
	}
}

func TestParseSetupImportJSONAndErrors(t *testing.T) {
	got, err := ParseSetupImport(`{"brand":"feishu","app_id":"cli_123","app_secret":"sec_456"}`)
	if err != nil {
		t.Fatalf("JSON parse failed: %v", err)
	}
	if got.Brand != BrandFeishu || got.AppID != "cli_123" || got.AppSecret != "sec_456" {
		t.Fatalf("unexpected JSON parse result: %+v", got)
	}

	for _, invalid := range []string{"", "not a url", "larkite://setup?app_id=only_id", `{"app_id":"only_id"}`} {
		if _, err := ParseSetupImport(invalid); err == nil {
			t.Errorf("expected error for %q, got nil", invalid)
		}
	}
}
