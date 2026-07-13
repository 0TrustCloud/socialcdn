package socialcdn

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRelaxedAPISessionAllowsSignedInUser(t *testing.T) {
	fn := RelaxedAPISession(func(r *http.Request) (string, bool) {
		return "alice", true
	})
	rec := httptest.NewRecorder()
	user, ok := fn(rec, httptest.NewRequest(http.MethodPost, "/api/cdn/upload", nil))
	if !ok || user != "alice" {
		t.Fatalf("got user=%q ok=%v", user, ok)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRelaxedAPISessionRejectsAnonymous(t *testing.T) {
	fn := RelaxedAPISession(func(r *http.Request) (string, bool) {
		return "", false
	})
	rec := httptest.NewRecorder()
	_, ok := fn(rec, httptest.NewRequest(http.MethodPost, "/api/cdn/upload", nil))
	if ok {
		t.Fatal("expected unauthorized")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}