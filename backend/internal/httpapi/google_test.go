package httpapi

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

const testGoogleClientID = "test-client.apps.googleusercontent.com"

// One throwaway key for all of this package's Google tests: RSA generation is
// the slow part and nothing here needs a distinct key per test.
var googleTestKey = sync.OnceValue(func() *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return k
})

// newGoogleTestServer is newTestServer plus a verifier that trusts
// googleTestKey, served from an httptest JWKS endpoint.
func newGoogleTestServer(t *testing.T) (*Server, *gorm.DB) {
	t.Helper()
	s, tx := newTestServer(t)
	pub := &googleTestKey().PublicKey
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "test-kid", "kty": "RSA", "alg": "RS256", "use": "sig",
			"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}}})
	}))
	t.Cleanup(jwks.Close)
	s.google = auth.NewGoogleVerifier(testGoogleClientID, jwks.URL)
	return s, tx
}

// googleIDToken mints an ID token as Google would; override replaces claims.
func googleIDToken(t *testing.T, override jwt.MapClaims) string {
	t.Helper()
	claims := jwt.MapClaims{
		"iss": "https://accounts.google.com", "aud": testGoogleClientID,
		"sub": "google-sub-1", "email": "gina@example.com", "email_verified": true,
		"name": "Gina Google", "exp": time.Now().Add(time.Hour).Unix(),
	}
	for k, v := range override {
		claims[k] = v
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = "test-kid"
	signed, err := tok.SignedString(googleTestKey())
	if err != nil {
		t.Fatalf("sign google test token: %v", err)
	}
	return signed
}

func postGoogle(t *testing.T, s *Server, credential string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSON(t, s.handleGoogleLogin, http.MethodPost, "/auth/google", mustJSON(t, googleRequest{Credential: credential}))
}

func TestHandleGoogleLogin_CreatesAccount(t *testing.T) {
	s, tx := newGoogleTestServer(t)

	rec := postGoogle(t, s, googleIDToken(t, nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var res authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Token == "" {
		t.Fatal("no token in response")
	}
	if res.Client.Email != "gina@example.com" || res.Client.FullName != "Gina Google" || res.Client.Travelers != 2 {
		t.Fatalf("unexpected client: %+v", res.Client)
	}
	if !strings.Contains(rec.Body.String(), `"googleLinked":true`) {
		t.Fatalf("response is missing googleLinked:true: %s", rec.Body.String())
	}

	var stored models.Client
	if err := tx.Where("email = ?", "gina@example.com").First(&stored).Error; err != nil {
		t.Fatalf("load stored client: %v", err)
	}
	if stored.GoogleSub == nil || *stored.GoogleSub != "google-sub-1" {
		t.Fatalf("google_sub not stored: %v", stored.GoogleSub)
	}

	// A Google-created account has no password anyone could type.
	login := doJSON(t, s.handleLogin, http.MethodPost, "/auth/login", mustJSON(t, loginRequest{Email: "gina@example.com", Password: testPassword}))
	if login.Code != http.StatusUnauthorized {
		t.Fatalf("password login on a google account: got %d, want %d", login.Code, http.StatusUnauthorized)
	}
}

func TestHandleGoogleLogin_SignsInAgain(t *testing.T) {
	s, tx := newGoogleTestServer(t)

	first := postGoogle(t, s, googleIDToken(t, nil))
	var created authResponse
	if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode first response: %v", err)
	}

	// Same Google account, but its email has since changed at Google: the
	// stable sub still finds the same client.
	second := postGoogle(t, s, googleIDToken(t, jwt.MapClaims{"email": "gina.renamed@example.com"}))
	if second.Code != http.StatusOK {
		t.Fatalf("got %d, want %d (body: %s)", second.Code, http.StatusOK, second.Body.String())
	}
	var again authResponse
	if err := json.Unmarshal(second.Body.Bytes(), &again); err != nil {
		t.Fatalf("decode second response: %v", err)
	}
	if again.Client.ID != created.Client.ID {
		t.Fatalf("second sign-in landed on client %d, want %d", again.Client.ID, created.Client.ID)
	}

	var n int64
	if err := tx.Model(&models.Client{}).Where("google_sub = ?", "google-sub-1").Count(&n).Error; err != nil {
		t.Fatalf("count clients: %v", err)
	}
	if n != 1 {
		t.Fatalf("clients with that google_sub = %d, want 1", n)
	}
}

func TestHandleGoogleLogin_LinksExistingAccount(t *testing.T) {
	s, tx := newGoogleTestServer(t)
	existing := createTestClient(t, tx, "gina@example.com", testPassword)
	oldToken := tokenFor(t, s, existing)

	rec := postGoogle(t, s, googleIDToken(t, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var res authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Client.ID != existing.ID {
		t.Fatalf("linked client %d, want the existing %d", res.Client.ID, existing.ID)
	}

	// The old password no longer works.
	login := doJSON(t, s.handleLogin, http.MethodPost, "/auth/login", mustJSON(t, loginRequest{Email: "gina@example.com", Password: testPassword}))
	if login.Code != http.StatusUnauthorized {
		t.Fatalf("password login after linking: got %d, want %d", login.Code, http.StatusUnauthorized)
	}
	// A session issued before the link is revoked.
	old := doJSON(t, authed(s, oldToken, s.handleMe), http.MethodGet, "/auth/me", "")
	if old.Code != http.StatusUnauthorized {
		t.Fatalf("pre-link token: got %d, want %d", old.Code, http.StatusUnauthorized)
	}
	// The token from the link response works.
	fresh := doJSON(t, authed(s, res.Token, s.handleMe), http.MethodGet, "/auth/me", "")
	if fresh.Code != http.StatusOK {
		t.Fatalf("post-link token: got %d, want %d", fresh.Code, http.StatusOK)
	}

	var stored models.Client
	if err := tx.First(&stored, existing.ID).Error; err != nil {
		t.Fatalf("reload client: %v", err)
	}
	if stored.GoogleSub == nil || *stored.GoogleSub != "google-sub-1" || stored.TokenVersion != 1 {
		t.Fatalf("stored client after link: google_sub=%v token_version=%d", stored.GoogleSub, stored.TokenVersion)
	}
}

func TestHandleGoogleLogin_EmailLinkedToAnotherGoogleAccount(t *testing.T) {
	s, tx := newGoogleTestServer(t)
	existing := createTestClient(t, tx, "gina@example.com", testPassword)
	if err := tx.Model(&existing).Update("google_sub", "someone-elses-sub").Error; err != nil {
		t.Fatalf("set google_sub: %v", err)
	}

	rec := postGoogle(t, s, googleIDToken(t, nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusConflict, rec.Body.String())
	}
}

func TestHandleGoogleLogin_Rejects(t *testing.T) {
	s, _ := newGoogleTestServer(t)

	cases := []struct {
		name       string
		credential string
		want       int
	}{
		{"missing credential", "", http.StatusUnprocessableEntity},
		{"garbage", "not-a-jwt", http.StatusUnauthorized},
		{"wrong audience", googleIDToken(t, jwt.MapClaims{"aud": "someone-else"}), http.StatusUnauthorized},
		{"unverified email", googleIDToken(t, jwt.MapClaims{"email_verified": false}), http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := postGoogle(t, s, c.credential)
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestHandleGoogleLogin_NotConfigured(t *testing.T) {
	s := &Server{} // no DB and no verifier: must answer before touching either
	rec := postGoogle(t, s, "anything")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

// The route itself must be registered, not just the handler written.
func TestGoogleRouteIsRegistered(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", strings.NewReader(`{"credential":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Router("http://localhost:3000").ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST /api/v1/auth/google: got %d, want %d (body: %s)", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
	}
}

func TestGoogleDisplayName(t *testing.T) {
	long := strings.Repeat("a", nameMaxLength+40)
	cases := []struct {
		name, email, want string
	}{
		{"Gina Google", "gina@example.com", "Gina Google"},
		{"Jamie 🙂 Doe1", "jamie@example.com", "Jamie Doe"},
		{"", "john.doe123@example.com", "john.doe"},
		{"1234", "9876@example.com", "Traveler"},
		{"   ", "", "Traveler"},
		{"...", "a@example.com", "a"},
		{long, "x@example.com", strings.Repeat("a", nameMaxLength)},
	}
	for _, c := range cases {
		if got := googleDisplayName(c.name, c.email); got != c.want {
			t.Errorf("googleDisplayName(%q, %q) = %q, want %q", c.name, c.email, got, c.want)
		}
	}
}
