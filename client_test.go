package socialcdn

import (
	"net/http"
	"testing"
)

func TestSetTrustedSubjectHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://0trust.social/api/v1/content/mine", nil)
	if err != nil {
		t.Fatal(err)
	}
	setTrustedSubjectHeaders(req, "alice", "williwaw")
	if got := req.Header.Get("X-0Trust-Subject"); got != "alice" {
		t.Fatalf("subject = %q", got)
	}
	if got := req.Header.Get("X-0Trust-Consumer"); got != "williwaw" {
		t.Fatalf("consumer = %q", got)
	}
	if got := req.Header.Get("X-0Trust-DBSC"); got != "bound" {
		t.Fatalf("dbsc = %q, want bound", got)
	}
}