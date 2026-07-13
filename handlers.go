package socialcdn

import (
	"encoding/json"
	"net/http"
	"strings"
)

// SessionFunc validates the caller and returns their subject.
type SessionFunc func(w http.ResponseWriter, r *http.Request) (string, bool)

// UserFunc returns the authenticated subject without writing a response.
type UserFunc func(r *http.Request) (string, bool)

// RelaxedAPISession gates CDN JSON routes via a read-only user resolver.
// Prefer BoundAPISession so clients get explicit dbsc_required errors.
func RelaxedAPISession(user UserFunc) SessionFunc {
	return func(w http.ResponseWriter, r *http.Request) (string, bool) {
		subject, ok := user(r)
		if !ok || subject == "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return "", false
		}
		return subject, true
	}
}

// BoundAPISession uses the product APISession (or equivalent) that already
// writes unauthorized vs dbsc_required — matching 0trust.services / VPN gates.
func BoundAPISession(api func(http.ResponseWriter, *http.Request) (string, bool)) SessionFunc {
	return func(w http.ResponseWriter, r *http.Request) (string, bool) {
		if api == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return "", false
		}
		return api(w, r)
	}
}

// Handlers exposes CDN proxy routes for product apps.
type Handlers struct {
	Client  *Client
	Session SessionFunc
}

func NewHandlers(cfg Config, session SessionFunc) *Handlers {
	return &Handlers{Client: NewClient(cfg), Session: session}
}

func (h *Handlers) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, ok := h.Session(w, r)
	if !ok {
		return
	}
	out, code, err := h.Client.Upload(user, r)
	if err != nil {
		if code == 0 {
			code = http.StatusBadGateway
		}
		// Pass through JSON error bodies (rate limit / size) so the browser can nudge williwaw.
		msg := err.Error()
		if strings.HasPrefix(strings.TrimSpace(msg), "{") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = w.Write([]byte(msg))
			return
		}
		// Normalize opaque body-limit errors from reverse proxies / MaxBytesReader.
		low := strings.ToLower(msg)
		if code == http.StatusRequestEntityTooLarge || strings.Contains(low, "too large") || strings.Contains(low, "request body too large") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"error":        "payload_too_large",
				"message":      "File is too large for chat upload. Post it on williwaw.app and share the link instead.",
				"williwaw_url": "https://williwaw.app",
			})
			return
		}
		http.Error(w, msg, code)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if code == 0 {
		code = http.StatusCreated
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(out)
}

func (h *Handlers) HandleMine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	user, ok := h.Session(w, r)
	if !ok {
		return
	}
	items, err := h.Client.ListMine(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	q := r.URL.Query().Get("q")
	media := FilterMedia(items, q, 48)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"items": media,
		"gifs":  media,
	})
}

func (h *Handlers) HandlePolicy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	out, err := h.Client.Policy()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (h *Handlers) HandleJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(socialcdnJS)
}
