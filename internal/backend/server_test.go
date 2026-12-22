package backend

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

func TestDuplicateSessionCookies(t *testing.T) {
	const origin = "http://127.0.0.1:8800"
	s := New(Options{Origin: origin, TTL: time.Minute, Ports: engine.Ports{
		Languages: &language.Registry{}, Adapters: &gates.Registry{},
	}})
	defer s.Close()
	start := httptest.NewRequest(http.MethodPost, origin+"/api/v1/session", nil)
	start.Header.Set("Origin", origin)
	start.Header.Set("X-GateProof-Request", "1")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, start)
	if w.Code != http.StatusCreated || len(w.Result().Cookies()) != 1 {
		t.Fatalf("bootstrap status %d, want one cookie", w.Code)
	}
	grant := cookieName + "=" + w.Result().Cookies()[0].Value
	const other = cookieName + "=synthetic"
	for _, tc := range []struct {
		name   string
		header string
		want   int
	}{
		{"valid first", grant + "; " + other, http.StatusUnauthorized},
		{"valid last", other + "; " + grant, http.StatusUnauthorized},
		{"valid alone", grant, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, origin+"/api/v1/capabilities", nil)
			r.Header.Set("Cookie", tc.header)
			response := httptest.NewRecorder()
			s.ServeHTTP(response, r)
			if response.Code != tc.want {
				t.Fatalf("status %d, want %d", response.Code, tc.want)
			}
			if tc.want == http.StatusUnauthorized {
				var body struct{ Code string }
				if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Code != "SESSION_UNAVAILABLE" {
					t.Errorf("expected SESSION_UNAVAILABLE, got %q (%v)", body.Code, err)
				}
			}
		})
	}
}
