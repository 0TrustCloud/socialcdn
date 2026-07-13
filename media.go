package socialcdn

import "strings"

// MediaItem is a library entry for pickers (replaces Tenor GIF tiles).
type MediaItem struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Preview string `json:"preview"`
	Kind    string `json:"kind"`
}

// FilterMedia returns items whose title/kind/id match query (empty query = all).
func FilterMedia(items []map[string]interface{}, query string, limit int) []MediaItem {
	if limit <= 0 || limit > 48 {
		limit = 24
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]MediaItem, 0, limit)
	for _, raw := range items {
		item := mapToMediaItem(raw)
		if item.URL == "" {
			continue
		}
		if q != "" {
			hay := strings.ToLower(item.Title + " " + item.Kind + " " + item.ID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, item)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func mapToMediaItem(raw map[string]interface{}) MediaItem {
	item := MediaItem{
		ID:    stringField(raw, "id"),
		Title: stringField(raw, "title"),
		URL:   stringField(raw, "url"),
		Kind:  stringField(raw, "kind"),
	}
	if item.Title == "" {
		item.Title = item.Kind
	}
	if item.Title == "" {
		item.Title = "media"
	}
	item.Preview = item.URL
	return item
}

func stringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}