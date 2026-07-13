package socialcdn

import "testing"

func TestIsCDNURL(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{"https://0trust.social/c/abc123", true},
		{"https://0trust.social/c/abc123?a=token", true},
		{"https://evil.com/c/abc", false},
		{"https://0trust.social/api/v1/content/x", false},
	}
	for _, tc := range cases {
		if got := IsCDNURL(tc.raw); got != tc.want {
			t.Fatalf("IsCDNURL(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestContentID(t *testing.T) {
	if got := ContentID("https://0trust.social/c/deadbeef"); got != "deadbeef" {
		t.Fatalf("ContentID = %q", got)
	}
}