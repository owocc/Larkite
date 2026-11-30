package theme

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestParseTDesktopThemeTextAndVars(t *testing.T) {
	src := `
// Comment line
MY_BG: #17212b;
MY_ACCENT: #2aabeecc;
windowBg: MY_BG;
windowFg: #ffffff;
activeButtonBg: MY_ACCENT;
/* block
   comment */
dialogsBg: #0e1621;
`
	parsed, err := ParseTDesktopTheme([]byte(src))
	if err != nil {
		t.Fatalf("ParseTDesktopTheme failed: %v", err)
	}
	if parsed.Format != FormatTDesktop {
		t.Fatalf("Format = %q, want %q", parsed.Format, FormatTDesktop)
	}
	if !parsed.IsDark {
		t.Fatalf("expected IsDark=true for #17212b background")
	}
	if got, want := parsed.Colors["windowBg"], core.RGB(0x17212b); got != want {
		t.Fatalf("windowBg = %#x, want %#x", got, want)
	}
	if got, want := parsed.Colors["activeButtonBg"], core.RGBA(0x2aabee, float32(0xcc)/255.0); got != want {
		t.Fatalf("activeButtonBg = %#x, want %#x", got, want)
	}
}

func TestParseTDesktopThemeZipWithWallpaper(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	f1, err := zw.Create("colors.tdesktop-theme")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f1.Write([]byte("windowBg: #ffffff;\nwindowFg: #111111;\n"))

	f2, err := zw.Create("background.jpg")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f2.Write([]byte("fake-jpg-bytes"))
	_ = zw.Close()

	parsed, err := ParseTelegramTheme("custom.tdesktop-theme", buf.Bytes())
	if err != nil {
		t.Fatalf("ParseTelegramTheme zip failed: %v", err)
	}
	if parsed.IsDark {
		t.Fatalf("expected IsDark=false for #ffffff background")
	}
	if string(parsed.Wallpaper) != "fake-jpg-bytes" {
		t.Fatalf("Wallpaper = %q, want fake-jpg-bytes", string(parsed.Wallpaper))
	}
}

func TestParseATThemeWithSignedIntAndWPS(t *testing.T) {
	// -16777216 == 0xFF000000 (opaque black)
	// -1 == 0xFFFFFFFF (opaque white)
	// -13463057 == 0xFF3291EF (blue)
	src := "# Android theme\nwindowBackgroundWhite=-16777216\nwindowBackgroundWhiteBlackText=-1\nactionBarDefault=#ff3370ff\nWPS\nraw-wallpaper-bytesWPE"
	parsed, err := ParseTelegramTheme("dark.attheme", []byte(src))
	if err != nil {
		t.Fatalf("ParseATTheme failed: %v", err)
	}
	if parsed.Format != FormatAndroid {
		t.Fatalf("Format = %q, want %q", parsed.Format, FormatAndroid)
	}
	if !parsed.IsDark {
		t.Fatalf("expected IsDark=true for black background")
	}
	if got, want := parsed.Colors["windowBackgroundWhite"], core.RGB(0x000000); got != want {
		t.Fatalf("windowBackgroundWhite = %#x, want %#x", got, want)
	}
	if got, want := parsed.Colors["actionBarDefault"], core.RGB(0x3370ff); got != want {
		t.Fatalf("actionBarDefault = %#x, want %#x", got, want)
	}
	if string(parsed.Wallpaper) != "raw-wallpaper-bytes" {
		t.Fatalf("Wallpaper = %q, want raw-wallpaper-bytes", string(parsed.Wallpaper))
	}
}

func TestBuiltinTelegramPresetsLoad(t *testing.T) {
	presets := BuiltinPresets()
	if len(presets) != 4 {
		t.Fatalf("len(BuiltinPresets()) = %d, want 4", len(presets))
	}

	day := PresetByID(PresetTGDay)
	if day.ID != PresetTGDay || day.IsDark {
		t.Fatalf("unexpected Day preset: %+v", day)
	}
	night := PresetByID(PresetTGNight)
	if night.ID != PresetTGNight || !night.IsDark {
		t.Fatalf("unexpected Night preset: %+v", night)
	}
	tinted := PresetByID(PresetTGTinted)
	if tinted.ID != PresetTGTinted || !tinted.IsDark {
		t.Fatalf("unexpected Tinted preset: %+v", tinted)
	}
}
