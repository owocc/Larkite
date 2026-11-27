package state

import "testing"

func TestExtractAuthCode(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"abc123", "abc123"},
		{"http://127.0.0.1:8989/callback?code=xyz789&state=larkite", "xyz789"},
		{"code=hello999&state=1", "hello999"},
		{"   ", ""},
	}
	for _, c := range cases {
		if got := ExtractAuthCode(c.input); got != c.want {
			t.Fatalf("ExtractAuthCode(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}
