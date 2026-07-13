package socialcdn

import "testing"

func TestFilterMedia(t *testing.T) {
	items := []map[string]interface{}{
		{"id": "a1", "title": "Party GIF", "url": "https://0trust.social/c/a1", "kind": "image"},
		{"id": "b2", "title": "Demo clip", "url": "https://0trust.social/c/b2", "kind": "video"},
	}
	got := FilterMedia(items, "party", 10)
	if len(got) != 1 || got[0].ID != "a1" {
		t.Fatalf("FilterMedia = %+v", got)
	}
}