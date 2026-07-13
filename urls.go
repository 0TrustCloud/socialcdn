package socialcdn

import (
	"net/url"
	"strings"
)

// IsCDNURL reports whether raw is a 0trust.social content URL (/c/{id}).
func IsCDNURL(raw string, origins ...string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	path := strings.TrimPrefix(u.Path, "/")
	if !strings.HasPrefix(path, "c/") {
		return false
	}
	id := strings.Trim(strings.TrimPrefix(path, "c/"), "/")
	if id == "" || strings.Contains(id, "/") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, origin := range origins {
		if hostMatchesOrigin(host, origin) {
			return true
		}
	}
	return host == "0trust.social" || strings.HasSuffix(host, ".0trust.social")
}

func hostMatchesOrigin(host, origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return false
	}
	if u, err := url.Parse(origin); err == nil && u.Host != "" {
		origin = u.Hostname()
	}
	origin = strings.ToLower(strings.TrimPrefix(origin, "https://"))
	origin = strings.TrimPrefix(origin, "http://")
	origin = strings.TrimSuffix(origin, "/")
	if i := strings.Index(origin, "/"); i >= 0 {
		origin = origin[:i]
	}
	origin = strings.ToLower(origin)
	return host == origin || strings.HasSuffix(host, "."+origin)
}

// ContentID extracts the hash id from a CDN URL.
func ContentID(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	path := strings.TrimPrefix(u.Path, "/")
	if !strings.HasPrefix(path, "c/") {
		return ""
	}
	return strings.Trim(strings.TrimPrefix(path, "c/"), "/")
}

// ServeURL builds the public delivery URL for a content id.
func (c Config) ServeURL(id string) string {
	id = strings.Trim(strings.TrimSpace(id), "/")
	if id == "" {
		return ""
	}
	return c.Origin() + "/c/" + id
}