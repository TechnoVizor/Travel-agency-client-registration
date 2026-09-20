package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/technovizor/travel-agency/internal/turnstile"
	"gorm.io/gorm"
)

// captchaFake stands in for Cloudflare's Siteverify: the token "good-token"
// passes, "broken-secret" makes it complain about our own secret, and anything
// else is an invalid token.
type captchaFake struct {
	*httptest.Server
	hits atomic.Int32
	form atomic.Pointer[url.Values]
}

func newCaptchaServer(t *testing.T) (*Server, *gorm.DB, *captchaFake) {
	t.Helper()
	s, tx := newTestServer(t)
	f := &captchaFake{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		_ = r.ParseForm()
		form := r.PostForm
		f.form.Store(&form)
		out := map[string]any{"success": false, "error-codes": []string{"invalid-input-response"}}
		switch form.Get("response") {
		case "good-token":
			out = map[string]any{"success": true}
		case "broken-secret":
			out = map[string]any{"success": false, "error-codes": []string{"invalid-input-secret"}}
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(f.Close)
	// Built at run time so no secret-shaped literal sits in the source.
	s.turnstile = turnstile.New(strings.Repeat("s", 12), f.URL)
	return s, tx, f
}

// postFrom posts body as JSON to h with the given client address. Every test
// uses its own address: the per-IP limiters of the inquiry and newsletter
// handlers are package-level state.
func postFrom(t *testing.T, h http.HandlerFunc, body any, remoteAddr string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(mustJSON(t, body)))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRegisterCaptcha(t *testing.T) {
	s, _, fake := newCaptchaServer(t)

	cases := []struct {
		name  string
		token string
		want  int
	}{
		{"valid token", "good-token", http.StatusCreated},
		{"no token", "", http.StatusUnprocessableEntity},
		{"invalid token", "forged", http.StatusUnprocessableEntity},
		{"our own secret is wrong: the visitor is let through", "broken-secret", http.StatusCreated},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			body := registerRequest{FullName: "Jamie Doe", Email: fmt.Sprintf("captcha%d@example.com", i), Password: testPassword, Travelers: 2, Preferences: []string{}, TurnstileToken: c.token}
			rec := postFrom(t, s.handleRegister, body, "198.51.100.9:4321")
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}

	// What Cloudflare received for the last call that had a token: the token and
	// the visitor's bare IP (no port).
	form := fake.form.Load()
	if form == nil {
		t.Fatal("siteverify was never called")
	}
	if got := form.Get("remoteip"); got != "198.51.100.9" {
		t.Errorf("remoteip = %q, want 198.51.100.9", got)
	}
}

func TestRegisterCaptchaCloudflareDown(t *testing.T) {
	s, _, fake := newCaptchaServer(t)
	fake.Close() // Siteverify cannot be reached

	body := registerRequest{FullName: "Jamie Doe", Email: "cfdown@example.com", Password: testPassword, Travelers: 2, Preferences: []string{}, TurnstileToken: "good-token"}
	rec := postFrom(t, s.handleRegister, body, "198.51.100.10:4321")
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d: an outage at Cloudflare must not block sign-ups (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
}

func TestCaptchaOffWithoutSecret(t *testing.T) {
	s, _ := newTestServer(t) // s.turnstile is nil: no TURNSTILE_SECRET_KEY
	body := registerRequest{FullName: "Jamie Doe", Email: "nocaptcha@example.com", Password: testPassword, Travelers: 2, Preferences: []string{}}
	rec := postFrom(t, s.handleRegister, body, "198.51.100.11:4321")
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
}

func TestNewsletterCaptcha(t *testing.T) {
	s, _, fake := newCaptchaServer(t)
	post := func(email, website, token, addr string) *httptest.ResponseRecorder {
		return postFrom(t, s.handleCreateNewsletterSubscriber, newsletterRequest{Email: email, Website: website, TurnstileToken: token}, addr)
	}

	if rec := post("n1@example.com", "", "good-token", "198.51.100.21:1"); rec.Code != http.StatusCreated {
		t.Fatalf("valid token: got %d (body: %s)", rec.Code, rec.Body.String())
	}
	if rec := post("n2@example.com", "", "", "198.51.100.22:1"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("no token: got %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	// A bot that fills the honeypot is told it worked, without spending a
	// Siteverify call on it.
	before := fake.hits.Load()
	if rec := post("n3@example.com", "http://spam.example", "", "198.51.100.23:1"); rec.Code != http.StatusCreated {
		t.Fatalf("honeypot: got %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := fake.hits.Load(); got != before {
		t.Errorf("siteverify was called for a honeypot submission (%d -> %d)", before, got)
	}
}

func TestInquiryCaptcha(t *testing.T) {
	s, _, fake := newCaptchaServer(t)
	post := func(email, website, token, addr string) *httptest.ResponseRecorder {
		return postFrom(t, s.handleCreateInquiry, inquiryRequest{Name: "Jamie Doe", Email: email, Message: "Hello, I would like to ask about the Bali trip.", Website: website, TurnstileToken: token}, addr)
	}

	if rec := post("i1@example.com", "", "good-token", "198.51.100.31:1"); rec.Code != http.StatusCreated {
		t.Fatalf("valid token: got %d (body: %s)", rec.Code, rec.Body.String())
	}
	if rec := post("i2@example.com", "", "", "198.51.100.32:1"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("no token: got %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
	if rec := post("i3@example.com", "", "forged", "198.51.100.33:1"); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid token: got %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}

	before := fake.hits.Load()
	if rec := post("i4@example.com", "http://spam.example", "", "198.51.100.34:1"); rec.Code != http.StatusCreated {
		t.Fatalf("honeypot: got %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := fake.hits.Load(); got != before {
		t.Errorf("siteverify was called for a honeypot submission (%d -> %d)", before, got)
	}
}
