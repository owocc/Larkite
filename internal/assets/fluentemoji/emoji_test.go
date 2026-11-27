package fluentemoji

import "testing"

func TestCatalogAndSplitText(t *testing.T) {
	all := All()
	if len(all) < 150 {
		t.Fatalf("expected >= 150 bundled Fluent UI emojis, got %d", len(all))
	}
	if data := PNG("😀"); len(data) == 0 {
		t.Fatalf("expected PNG data for 😀")
	}
	if data := PNG("👍"); len(data) == 0 {
		t.Fatalf("expected PNG data for 👍")
	}
	if res := Search("grinning"); len(res) == 0 {
		t.Fatalf("expected search results for 'grinning'")
	}

	segs := SplitTextWithEmojis("Hello 😀 世界 👍!")
	if len(segs) != 5 {
		t.Fatalf("expected 5 segments, got %d: %+v", len(segs), segs)
	}
	if !segs[1].IsEmoji || segs[1].Glyph != "😀" {
		t.Fatalf("expected segment 1 to be 😀, got %+v", segs[1])
	}
	if !segs[3].IsEmoji || segs[3].Glyph != "👍" {
		t.Fatalf("expected segment 3 to be 👍, got %+v", segs[3])
	}
}
