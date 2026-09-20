package httpapi

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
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

// newGoogleTestServer is newTestServer plus everything the Google sign-in
// needs: a verifier that trusts googleTestKey (served from an httptest JWKS
// endpoint) and a code exchanger pointed at a fake token endpoint.
func newGoogleTestServer(t *testing.T) (*Server, *gorm.DB) {
	s, tx, _ := newGoogleTestServerForm(t)
	return s, tx
}

// newGoogleTestServerForm also returns a func that reports the form the fake
// token endpoint received last. The fake treats the authorization code as the
// ID token to hand back (tests pass googleIDToken(...) as the code), except
// the code "expired-code", which Google would answer with invalid_grant.
func newGoogleTestServerForm(t *testing.T) (*Server, *gorm.DB, func() url.Values) {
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

	var lastForm atomic.Pointer[url.Values]
	tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form := r.PostForm
		lastForm.Store(&form)
		w.Header().Set("Content-Type", "application/json")
		if form.Get("code") == "expired-code" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": form.Get("code")})
	}))
	t.Cleanup(tokens.Close)

	s.google = auth.NewGoogleVerifier(testGoogleClientID, jwks.URL)
	// Built at run time so no secret-shaped literal sits in the source.
	s.googleCode = auth.NewGoogleCodeExchanger(testGoogleClientID, strings.Repeat("s", 12), tokens.URL)
	return s, tx, func() url.Values {
		if f := lastForm.Load(); f != nil {
			return *f
		}
		return nil
	}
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

// postGoogleFrom posts an authorization code the way the browser does: with an
// Origin header (empty means none).
func postGoogleFrom(t *testing.T, s *Server, code, origin string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/google", strings.NewReader(mustJSON(t, googleRequest{Code: code})))
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	s.handleGoogleLogin(rec, req)
	return rec
}

func postGoogle(t *testing.T, s *Server, code string) *httptest.ResponseRecorder {
	t.Helper()
	return postGoogleFrom(t, s, code, "https://farhaven.cloud")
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
		name string
		code string
		want int
	}{
		{"missing code", "", http.StatusUnprocessableEntity},
		{"code Google rejects (expired or used)", "expired-code", http.StatusUnauthorized},
		{"code that yields a garbage id token", "not-a-jwt", http.StatusUnauthorized},
		{"id token for another audience", googleIDToken(t, jwt.MapClaims{"aud": "someone-else"}), http.StatusUnauthorized},
		{"unverified email", googleIDToken(t, jwt.MapClaims{"email_verified": false}), http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := postGoogle(t, s, c.code)
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestHandleGoogleLogin_NotConfigured(t *testing.T) {
	// No DB and no Google config: must answer before touching either.
	rec := postGoogle(t, &Server{}, "anything")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("no client id: got %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}

	// The client id alone is not enough: the code exchange needs the secret.
	withID := &Server{google: auth.NewGoogleVerifier(testGoogleClientID, "http://127.0.0.1:1")}
	rec = postGoogle(t, withID, "anything")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("client id without secret: got %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestHandleGoogleLogin_ExchangesWithTheRequestOrigin(t *testing.T) {
	s, _, lastForm := newGoogleTestServerForm(t)

	rec := postGoogleFrom(t, s, googleIDToken(t, nil), "https://staging.farhaven.cloud")
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	form := lastForm()
	if got := form.Get("redirect_uri"); got != "https://staging.farhaven.cloud" {
		t.Errorf("redirect_uri sent to Google = %q, want the request's Origin", got)
	}
	if got := form.Get("grant_type"); got != "authorization_code" {
		t.Errorf("grant_type = %q, want authorization_code", got)
	}
	if got := form.Get("client_id"); got != testGoogleClientID {
		t.Errorf("client_id = %q, want %q", got, testGoogleClientID)
	}
}

func TestHandleGoogleLogin_FallsBackToTheSiteOrigin(t *testing.T) {
	s, _, lastForm := newGoogleTestServerForm(t)
	s.siteURL = "https://farhaven.cloud"

	rec := postGoogleFrom(t, s, googleIDToken(t, nil), "") // no Origin header
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if got := lastForm().Get("redirect_uri"); got != "https://farhaven.cloud" {
		t.Errorf("redirect_uri sent to Google = %q, want the site origin", got)
	}
}

func TestHandleGoogleLogin_GoogleUnreachable(t *testing.T) {
	s, _ := newGoogleTestServer(t)
	// Nothing listens here, so the exchange fails the way a Google outage would.
	s.googleCode = auth.NewGoogleCodeExchanger(testGoogleClientID, strings.Repeat("s", 12), "http://127.0.0.1:1")

	rec := postGoogle(t, s, googleIDToken(t, nil))
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusBadGateway, rec.Body.String())
	}
}

// The route itself must be registered, not just the handler written.
func TestGoogleRouteIsRegistered(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", strings.NewReader(`{"code":"x"}`))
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
