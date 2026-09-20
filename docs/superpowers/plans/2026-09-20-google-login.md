# Google Sign-In Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the demo `GoogleButton` stub with a working "Continue with Google" sign-in and sign-up on the login and register forms.

**Architecture:** Google's own Identity Services button returns an ID token to a JS callback in the browser. `POST /api/v1/auth/google` verifies that token against Google's JWKS with `golang-jwt`, finds, links or creates the `Client`, and answers with our normal `{ token, client }`. Only the public Client ID is needed (no secret, no redirect URI), passed as one `GOOGLE_CLIENT_ID` value to both the api and the web build.

**Tech Stack:** Go 1.23 (chi, GORM, `golang-jwt/jwt/v5`, existing `internal/cache`), Postgres, Next.js 16 / React 19, next-intl, next-themes, sonner, Docker Compose.

**Spec:** `docs/superpowers/specs/2026-09-20-google-login-design.md` (read it first; this plan implements it, with two small corrections listed in Task 1 and Task 3).

## Global Constraints

- No new Go dependencies. `github.com/golang-jwt/jwt/v5 v5.2.1` is already in `go.mod`; the JWKS is fetched with the standard library. `go.mod` says `go 1.23.0`, so nothing newer than Go 1.23 (`for range 3`, `sync.OnceValue`, `strings.ContainsFunc` are fine).
- Never write an em-dash or en-dash in any file, comment, commit message or user-facing copy. Use a hyphen, a comma or a colon.
- Verifier: RS256 only; `aud` must equal `GOOGLE_CLIENT_ID`; `iss` must be `accounts.google.com` or `https://accounts.google.com`; `exp` required; leeway 1 minute; `email_verified` must be true; non-empty `sub` and `email`. JWKS URL `https://www.googleapis.com/oauth2/v3/certs`, cached 1 hour, an unknown `kid` may force a refetch at most once per minute, HTTP timeout 5 seconds.
- Endpoint throttle: `rateLimitMiddleware` with a 3 second per-IP cooldown. Errors: 503 unconfigured, 422 missing credential, 401 bad token, 403 unverified email, 409 email linked to a different Google account, 502 Google's keys unreachable, 500 database.
- Linking to an existing password account replaces its password hash with a hash of a random token and bumps `token_version` (this is the user's decision, see the spec).
- Google button: `type standard`, `text continue_with`, `theme outline` (`filled_black` in dark mode), width capped at 400 px, `locale` = site locale. Renders nothing (button and "or" divider) when `NEXT_PUBLIC_GOOGLE_CLIENT_ID` is unset.
- Config names: `GOOGLE_CLIENT_ID` (api env, root `.env`, `.env.staging`) and `NEXT_PUBLIC_GOOGLE_CLIENT_ID` (web build arg and env), always the same value.
- Tests must not spell a `password`-named field with a quoted literal (`Password: "x"`): GitGuardian flags that shape. Reuse the `testPassword` constant from `auth_test.go`.
- After editing any Go struct, run `gofmt -l .` on its own line and read its output (tag alignment drifts silently).
- The host has no `node_modules`. Frontend lint/tsc/build run only through the disposable-container command in Task 4.
- Conventional commits (`feat(api):`, `feat(web):`, `feat(devops):`, `docs:`). Work on branch `dev`. **Commit locally in Tasks 1-5 and do not push**: a push to `dev` triggers CI and a staging deploy, which only makes sense once Task 6 says so.
- Existing behavior that must not change: password login timing-safety (`dummyPasswordHash`), register 409 on duplicate email, the `X-Real-IP`/`True-Client-IP` handling in `Caddyfile`.

---

## File Structure

| File | Change | Responsibility |
|---|---|---|
| `backend/internal/models/models.go` | modify | `Client.GoogleSub`, `Client.MarshalJSON` adds `googleLinked` |
| `backend/internal/models/models_test.go` | create | JSON shape test |
| `backend/internal/auth/google.go` | create | `GoogleVerifier`: JWKS fetch + cache, ID token verification |
| `backend/internal/auth/google_test.go` | create | verifier tests with a fake JWKS server |
| `backend/internal/config/config.go` | modify | `Config.GoogleClientID` |
| `backend/internal/httpapi/router.go` | modify | `Server.google`, `ExternalAPIs.GoogleClientID`, `/auth/google` route |
| `backend/internal/httpapi/middleware.go` | modify | `googleIPLimiter`, `googleAttemptCooldown` |
| `backend/internal/httpapi/google.go` | create | `handleGoogleLogin`, account resolution, name sanitizing |
| `backend/internal/httpapi/google_test.go` | create | DB-backed handler tests |
| `backend/cmd/api/main.go` | modify | pass `GoogleClientID` into `ExternalAPIs` |
| `frontend/lib/types.ts` | modify | `Client.googleLinked?` |
| `frontend/lib/api.ts` | modify | `authApi.google` |
| `frontend/components/forms/google-button.tsx` | rewrite | GIS loader + `renderButton` + divider |
| `frontend/components/forms/login-form.tsx`, `register-form.tsx` | modify | divider moves into `GoogleButton` |
| `frontend/app/[locale]/profile/page.tsx` | modify | hide the password section for Google accounts |
| `docker-compose.yml`, `docker-compose.staging.yml`, `frontend/Dockerfile` | modify | pass `GOOGLE_CLIENT_ID` to api and web (the dev and prod overlays inherit it by map merge) |
| `deploy/.env.prod.example`, `deploy/.env.staging.example` | modify | document the variable |
| `docs/API.md`, `CLAUDE.md` | modify | endpoint docs, design notes |
| `docs/superpowers/specs/2026-09-20-google-login-design.md` | modify | two corrections (column size, 502) |

Nothing is created under `i18n`: the two now-unused keys `forms.continueWithGoogle` and `forms.googleDemoToast` stay in the seed (the seed is upsert-only, see the spec).

---

### Task 1: Client model gets `GoogleSub` and `googleLinked`

**Files:**
- Modify: `backend/internal/models/models.go` (imports, `Client` struct at lines 17-32, new method after it)
- Create: `backend/internal/models/models_test.go`
- Modify: `docs/superpowers/specs/2026-09-20-google-login-design.md` (column size correction)

**Interfaces:**
- Produces: `models.Client.GoogleSub *string` (`gorm:"size:255;uniqueIndex"`, never serialized); every JSON encoding of a `Client` (value or pointer) carries `"googleLinked": <bool>`.

Correction to the spec: Google documents `sub` as up to 255 ASCII characters, so the column is `size:255`, not 64.

- [ ] **Step 1: Write the failing test**

Create `backend/internal/models/models_test.go`:

```go
package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestClientJSONGoogleLinked(t *testing.T) {
	sub := "google-sub-123"

	linked, err := json.Marshal(Client{ID: 1, Email: "a@example.com", GoogleSub: &sub})
	if err != nil {
		t.Fatalf("marshal linked client: %v", err)
	}
	if !strings.Contains(string(linked), `"googleLinked":true`) {
		t.Errorf("linked client JSON is missing googleLinked:true: %s", linked)
	}
	if strings.Contains(string(linked), sub) {
		t.Errorf("google sub leaked into the JSON: %s", linked)
	}

	unlinked, err := json.Marshal(Client{ID: 2, Email: "b@example.com"})
	if err != nil {
		t.Fatalf("marshal unlinked client: %v", err)
	}
	if !strings.Contains(string(unlinked), `"googleLinked":false`) {
		t.Errorf("unlinked client JSON is missing googleLinked:false: %s", unlinked)
	}
	// The embedded struct's own fields must still be serialized.
	if !strings.Contains(string(unlinked), `"email":"b@example.com"`) {
		t.Errorf("unlinked client JSON lost its regular fields: %s", unlinked)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run (from the repo root):
```bash
cd backend && go test ./internal/models/ -run TestClientJSONGoogleLinked -v
```
Expected: FAIL to compile, `unknown field GoogleSub in struct literal of type Client`.

- [ ] **Step 3: Implement**

In `backend/internal/models/models.go`, add `"encoding/json"` to the imports (before `"time"`):

```go
import (
	"encoding/json"
	"time"

	"gorm.io/datatypes"
)
```

In the `Client` struct, add the field right after `AvatarURL`:

```go
	AvatarURL    string       `gorm:"size:500" json:"avatarUrl"`
	// GoogleSub is Google's stable account id (the ID token "sub" claim), set
	// once the account signs in with Google. NULL for password-only accounts;
	// the unique index allows any number of NULLs. Never serialized.
	GoogleSub *string `gorm:"size:255;uniqueIndex" json:"-"`
```

Add this method directly after the `Client` struct (before the `// Preference is one travel interest` comment):

```go
// MarshalJSON adds googleLinked (derived from GoogleSub, which is never
// serialized itself) so every response that carries a Client - register,
// login, me, google - tells the frontend whether the account signs in with
// Google, in one place instead of at each handler.
func (c Client) MarshalJSON() ([]byte, error) {
	type plain Client // no methods, so no recursion into this one
	return json.Marshal(struct {
		plain
		GoogleLinked bool `json:"googleLinked"`
	}{plain(c), c.GoogleSub != nil})
}
```

Apply gofmt and read its output on its own:

```bash
cd backend && gofmt -w internal/models/models.go
echo GOFMT:; gofmt -l .
```
Expected: `GOFMT:` followed by nothing.

- [ ] **Step 4: Run the test to verify it passes**

```bash
cd backend && go test ./internal/models/ -v && go build ./... && go vet ./...
```
Expected: `--- PASS: TestClientJSONGoogleLinked`, build and vet silent.

- [ ] **Step 5: Correct the spec's column size**

In `docs/superpowers/specs/2026-09-20-google-login-design.md`, replace `gorm:"size:64;uniqueIndex"` with `gorm:"size:255;uniqueIndex"` (Edit, old string `size:64;uniqueIndex`, new string `size:255;uniqueIndex`).

- [ ] **Step 6: Commit**

```bash
git add backend/internal/models/models.go backend/internal/models/models_test.go docs/superpowers/specs/2026-09-20-google-login-design.md
git commit -m "feat(api): add Client.GoogleSub and a derived googleLinked JSON flag

GoogleSub is nullable and uniquely indexed, sized 255 because Google documents
sub as up to 255 ASCII characters (spec said 64, corrected). MarshalJSON adds
googleLinked so every Client response carries it without touching each handler."
```

---

### Task 2: Google ID token verifier

**Files:**
- Create: `backend/internal/auth/google.go`
- Test: `backend/internal/auth/google_test.go`

**Interfaces:**
- Produces:
  - `const GoogleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"`
  - `auth.NewGoogleVerifier(clientID, jwksURL string) *auth.GoogleVerifier`
  - `(*GoogleVerifier).Verify(ctx context.Context, credential string) (auth.GoogleClaims, error)`
  - `type GoogleClaims struct{ Sub, Email, Name string }`
  - errors `auth.ErrInvalidGoogleToken`, `auth.ErrEmailUnverified`, `auth.ErrGoogleUnavailable`
- Consumes: `cache.New[K, V](ttl)`, `(*TTLCache).GetOrLoad(key, load)`, `(*TTLCache).Set(key, v)` from `internal/cache`.

- [ ] **Step 1: Write the failing tests**

Create `backend/internal/auth/google_test.go`:

```go
package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testClientID = "test-client.apps.googleusercontent.com"

func mustKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	return k
}

// jwksServer serves a JWKS document built from keys and counts fetches.
type jwksServer struct {
	*httptest.Server
	hits atomic.Int32
	keys atomic.Pointer[map[string]*rsa.PublicKey]
}

func newJWKSServer(t *testing.T, keys map[string]*rsa.PublicKey) *jwksServer {
	t.Helper()
	j := &jwksServer{}
	j.keys.Store(&keys)
	j.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		j.hits.Add(1)
		var out []map[string]string
		for kid, pub := range *j.keys.Load() {
			out = append(out, map[string]string{
				"kid": kid, "kty": "RSA", "alg": "RS256", "use": "sig",
				"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": out})
	}))
	t.Cleanup(j.Close)
	return j
}

// idToken signs a token the way Google would. override replaces claims, and
// a nil value removes the claim entirely.
func idToken(t *testing.T, key *rsa.PrivateKey, kid string, override jwt.MapClaims) string {
	t.Helper()
	claims := jwt.MapClaims{
		"iss": "https://accounts.google.com", "aud": testClientID,
		"sub": "sub-1", "email": "gina@example.com", "email_verified": true,
		"name": "Gina Google", "exp": time.Now().Add(time.Hour).Unix(),
	}
	for k, v := range override {
		if v == nil {
			delete(claims, k)
		} else {
			claims[k] = v
		}
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign test token: %v", err)
	}
	return signed
}

func TestGoogleVerifierVerify(t *testing.T) {
	key, other := mustKey(t), mustKey(t)
	srv := newJWKSServer(t, map[string]*rsa.PublicKey{"k1": &key.PublicKey})
	v := NewGoogleVerifier(testClientID, srv.URL)

	hs256 := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": "https://accounts.google.com", "aud": testClientID, "sub": "s",
		"email": "e@example.com", "email_verified": true, "exp": time.Now().Add(time.Hour).Unix(),
	})
	hs256.Header["kid"] = "k1"
	hs256Signed, err := hs256.SignedString([]byte("shared-secret"))
	if err != nil {
		t.Fatalf("sign hs256 token: %v", err)
	}

	cases := []struct {
		name    string
		token   string
		wantErr error
	}{
		{"valid", idToken(t, key, "k1", nil), nil},
		{"issuer without scheme", idToken(t, key, "k1", jwt.MapClaims{"iss": "accounts.google.com"}), nil},
		{"wrong audience", idToken(t, key, "k1", jwt.MapClaims{"aud": "someone-else"}), ErrInvalidGoogleToken},
		{"wrong issuer", idToken(t, key, "k1", jwt.MapClaims{"iss": "https://evil.example"}), ErrInvalidGoogleToken},
		{"expired", idToken(t, key, "k1", jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()}), ErrInvalidGoogleToken},
		{"no expiry", idToken(t, key, "k1", jwt.MapClaims{"exp": nil}), ErrInvalidGoogleToken},
		{"unverified email", idToken(t, key, "k1", jwt.MapClaims{"email_verified": false}), ErrEmailUnverified},
		{"no sub", idToken(t, key, "k1", jwt.MapClaims{"sub": nil}), ErrInvalidGoogleToken},
		{"no email", idToken(t, key, "k1", jwt.MapClaims{"email": nil}), ErrInvalidGoogleToken},
		{"signed by another key", idToken(t, other, "k1", nil), ErrInvalidGoogleToken},
		{"HS256 instead of RS256", hs256Signed, ErrInvalidGoogleToken},
		{"not a jwt", "garbage", ErrInvalidGoogleToken},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := v.Verify(context.Background(), c.token)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestGoogleVerifierClaims(t *testing.T) {
	key := mustKey(t)
	srv := newJWKSServer(t, map[string]*rsa.PublicKey{"k1": &key.PublicKey})
	v := NewGoogleVerifier(testClientID, srv.URL)

	got, err := v.Verify(context.Background(), idToken(t, key, "k1", nil))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	want := GoogleClaims{Sub: "sub-1", Email: "gina@example.com", Name: "Gina Google"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestGoogleVerifierKeyRotation(t *testing.T) {
	old, rotated := mustKey(t), mustKey(t)
	srv := newJWKSServer(t, map[string]*rsa.PublicKey{"old": &old.PublicKey})
	v := NewGoogleVerifier(testClientID, srv.URL)
	ctx := context.Background()

	if _, err := v.Verify(ctx, idToken(t, old, "old", nil)); err != nil {
		t.Fatalf("verify with the current key: %v", err)
	}
	if got := srv.hits.Load(); got != 1 {
		t.Fatalf("JWKS fetches after the first verify = %d, want 1", got)
	}

	// Google rotates: the new key is published and the old one dropped.
	next := map[string]*rsa.PublicKey{"new": &rotated.PublicKey}
	srv.keys.Store(&next)
	newToken := idToken(t, rotated, "new", nil)

	// Right after a fetch, an unknown kid is rejected without another fetch, so
	// a flood of garbage tokens cannot turn into a flood of requests to Google.
	if _, err := v.Verify(ctx, newToken); !errors.Is(err, ErrInvalidGoogleToken) {
		t.Fatalf("unknown kid inside the refetch window: got %v, want ErrInvalidGoogleToken", err)
	}
	if got := srv.hits.Load(); got != 1 {
		t.Fatalf("JWKS fetches inside the refetch window = %d, want 1", got)
	}

	// Once the window has passed, the unknown kid triggers one refetch and the
	// rotated key is picked up.
	v.minRefetch = 0
	if _, err := v.Verify(ctx, newToken); err != nil {
		t.Fatalf("verify after rotation: %v", err)
	}
	if got := srv.hits.Load(); got != 2 {
		t.Fatalf("JWKS fetches after rotation = %d, want 2", got)
	}
}

func TestGoogleVerifierUnavailable(t *testing.T) {
	key := mustKey(t)
	srv := newJWKSServer(t, map[string]*rsa.PublicKey{"k1": &key.PublicKey})
	srv.Close() // Google's key endpoint is unreachable
	v := NewGoogleVerifier(testClientID, srv.URL)

	_, err := v.Verify(context.Background(), idToken(t, key, "k1", nil))
	if !errors.Is(err, ErrGoogleUnavailable) {
		t.Fatalf("got %v, want ErrGoogleUnavailable", err)
	}
}
```

- [ ] **Step 2: Run them to verify they fail**

```bash
cd backend && go test ./internal/auth/ -run GoogleVerifier -v
```
Expected: FAIL to compile, `undefined: NewGoogleVerifier` (and the other new names).

- [ ] **Step 3: Implement**

Create `backend/internal/auth/google.go`:

```go
package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/technovizor/travel-agency/internal/cache"
)

// GoogleJWKSURL is where Google publishes the public keys its ID tokens are
// signed with.
const GoogleJWKSURL = "https://www.googleapis.com/oauth2/v3/certs"

var (
	// ErrInvalidGoogleToken covers every way a credential can be bad:
	// malformed, wrong signature, algorithm, audience or issuer, expired, or
	// missing sub/email.
	ErrInvalidGoogleToken = errors.New("invalid google token")
	// ErrEmailUnverified is a valid token whose email Google has not verified.
	ErrEmailUnverified = errors.New("google email not verified")
	// ErrGoogleUnavailable means Google's signing keys could not be fetched.
	// That is not the caller's fault, so callers answer 502, not 401.
	ErrGoogleUnavailable = errors.New("google signing keys unavailable")
)

const (
	jwksCacheKey = "jwks"
	jwksTTL      = time.Hour
)

// GoogleClaims is the part of a verified ID token the API uses.
type GoogleClaims struct {
	Sub   string
	Email string
	Name  string
}

// GoogleVerifier checks the ID token ("credential") the Google Identity
// Services button hands to the browser: signature against Google's published
// keys, audience (our client ID), issuer, expiry and a verified email.
type GoogleVerifier struct {
	clientID string
	jwksURL  string
	http     *http.Client
	keys     *cache.TTLCache[string, map[string]*rsa.PublicKey]

	// minRefetch bounds how soon after a fetch an unknown kid may trigger
	// another one. A field, not a constant, only so tests can shrink it.
	minRefetch time.Duration

	mu        sync.Mutex
	lastFetch time.Time
}

// NewGoogleVerifier builds a verifier for tokens issued to clientID. jwksURL
// is GoogleJWKSURL in production and a test server's URL in tests.
//
// ponytail: a fixed 1h key TTL instead of honoring Cache-Control, and no
// single-flight on concurrent refetches. Upgrade if Google's rotation window
// or our traffic ever makes either matter.
func NewGoogleVerifier(clientID, jwksURL string) *GoogleVerifier {
	return &GoogleVerifier{
		clientID:   clientID,
		jwksURL:    jwksURL,
		http:       &http.Client{Timeout: 5 * time.Second},
		keys:       cache.New[string, map[string]*rsa.PublicKey](jwksTTL),
		minRefetch: time.Minute,
	}
}

// Verify validates credential and returns the identity it asserts.
func (v *GoogleVerifier) Verify(ctx context.Context, credential string) (GoogleClaims, error) {
	var c struct {
		jwt.RegisteredClaims
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	_, err := jwt.ParseWithClaims(credential, &c, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		k, err := v.key(ctx, kid)
		if err != nil {
			return nil, err
		}
		return k, nil
	},
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(v.clientID),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(time.Minute),
	)
	if errors.Is(err, ErrGoogleUnavailable) {
		return GoogleClaims{}, ErrGoogleUnavailable
	}
	if err != nil {
		return GoogleClaims{}, ErrInvalidGoogleToken
	}
	if c.Issuer != "accounts.google.com" && c.Issuer != "https://accounts.google.com" {
		return GoogleClaims{}, ErrInvalidGoogleToken
	}
	if c.Subject == "" || c.Email == "" {
		return GoogleClaims{}, ErrInvalidGoogleToken
	}
	if !c.EmailVerified {
		return GoogleClaims{}, ErrEmailUnverified
	}
	return GoogleClaims{Sub: c.Subject, Email: c.Email, Name: c.Name}, nil
}

// key returns the public key for kid. A kid the cached set does not know may
// mean Google rotated its keys, so it forces one refetch - but only if the
// last fetch was longer ago than minRefetch, so garbage tokens cannot flood
// Google with requests.
func (v *GoogleVerifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	set, err := v.keys.GetOrLoad(jwksCacheKey, func() (map[string]*rsa.PublicKey, error) {
		return v.fetch(ctx)
	})
	if err != nil {
		return nil, err
	}
	if k, ok := set[kid]; ok {
		return k, nil
	}

	v.mu.Lock()
	recent := time.Since(v.lastFetch) < v.minRefetch
	v.mu.Unlock()
	if recent {
		return nil, ErrInvalidGoogleToken
	}
	if set, err = v.fetch(ctx); err != nil {
		return nil, err
	}
	v.keys.Set(jwksCacheKey, set)
	if k, ok := set[kid]; ok {
		return k, nil
	}
	return nil, ErrInvalidGoogleToken
}

// fetch downloads the current key set, recording when it did so. Every
// failure is reported as ErrGoogleUnavailable.
func (v *GoogleVerifier) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	v.mu.Lock()
	v.lastFetch = time.Now()
	v.mu.Unlock()

	set, err := v.fetchKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrGoogleUnavailable, err)
	}
	return set, nil
}

func (v *GoogleVerifier) fetchKeys(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, err
	}
	res, err := v.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}

	var body struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return nil, err
	}

	set := make(map[string]*rsa.PublicKey, len(body.Keys))
	for _, k := range body.Keys {
		if k.Kty != "RSA" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			continue
		}
		set[k.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(n),
			E: int(new(big.Int).SetBytes(e).Int64()),
		}
	}
	if len(set) == 0 {
		return nil, errors.New("no usable keys in response")
	}
	return set, nil
}
```

- [ ] **Step 4: Run the tests to verify they pass**

```bash
cd backend && go test ./internal/auth/ -v
```
Expected: every `TestGoogleVerifier*` subtest PASS and the pre-existing `TestIssueAndParse` and password tests still PASS. RSA key generation makes the run take a second or two.

- [ ] **Step 5: vet and gofmt**

```bash
cd backend && go vet ./... && echo GOFMT: && gofmt -l .
```
Expected: `go vet` silent, `GOFMT:` with nothing after it.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/auth/google.go backend/internal/auth/google_test.go
git commit -m "feat(api): verify Google ID tokens against Google's JWKS

RS256 only, aud/iss/exp checked, email_verified required. Keys are fetched with
the standard library and cached for an hour in the existing TTLCache; an
unknown kid forces one refetch at most once a minute. A key fetch failure is
ErrGoogleUnavailable so callers can answer 502 instead of blaming the caller."
```

---

### Task 3: `POST /auth/google` endpoint

**Files:**
- Modify: `backend/internal/config/config.go`
- Modify: `backend/internal/httpapi/router.go`
- Modify: `backend/internal/httpapi/middleware.go`
- Modify: `backend/cmd/api/main.go`
- Create: `backend/internal/httpapi/google.go`
- Test: `backend/internal/httpapi/google_test.go`
- Modify: `docs/superpowers/specs/2026-09-20-google-login-design.md` (add the 502 error)

**Interfaces:**
- Consumes (Task 1): `models.Client.GoogleSub *string`. (Task 2): `auth.NewGoogleVerifier`, `auth.GoogleJWKSURL`, `(*auth.GoogleVerifier).Verify`, `auth.GoogleClaims`, `auth.ErrEmailUnverified`, `auth.ErrGoogleUnavailable`. Existing: `s.issueAndRespond(w, status, client)`, `isUniqueViolation(err)`, `randomToken()`, `nameMaxLength`, `decodeJSON`, `writeError`, `perIPLimiter`, `rateLimitMiddleware`.
- Produces: `POST /api/v1/auth/google` with body `{"credential": "<ID token>"}`; 201 for a created account, 200 otherwise, both `{ "token": ..., "client": ... }`. `Server.google *auth.GoogleVerifier` (nil when unconfigured). `ExternalAPIs.GoogleClientID string`, `Config.GoogleClientID string`.

Precondition for running the DB-backed tests: Postgres from the dev compose stack.

- [ ] **Step 1: Start the test database**

```bash
docker compose up -d --wait db
```
Expected: `db` reported healthy. It publishes `localhost:5432`, which is the default DSN `TestMain` uses. Every test runs in a rolled-back transaction, so this is safe against the dev database.

- [ ] **Step 2: Write the failing tests**

Create `backend/internal/httpapi/google_test.go`:

```go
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
```

- [ ] **Step 3: Run them to verify they fail**

```bash
cd backend && go test ./internal/httpapi/ -run 'Google' 2>&1 | head -20
```
Expected: FAIL to compile, `s.google undefined`, `undefined: googleRequest`, `undefined: googleDisplayName` and similar.

- [ ] **Step 4: Config, wiring and limiter**

In `backend/internal/config/config.go`:

Add `"strings"` to the imports:
```go
import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)
```
Add the field to `Config`, after `GeoapifyAPIKey string`:
```go
	// GoogleClientID is the public OAuth client ID for Sign In With Google
	// (not a secret). Empty disables the feature: the button is hidden and
	// POST /auth/google answers 503.
	GoogleClientID string
```
Add to the literal in `Load()`, after the `GeoapifyAPIKey:` line:
```go
		// Sign In With Google - public client ID from Google Cloud Console.
		GoogleClientID: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
```

In `backend/internal/httpapi/router.go`:

`Server` struct - add the field after `hotels`:
```go
	google  *auth.GoogleVerifier // nil when GOOGLE_CLIENT_ID is unset
```
`ExternalAPIs` - add after `GeoapifyAPIKey`:
```go
	GoogleClientID string
```
`NewServer` - build the verifier before the return and set it in the literal:
```go
func NewServer(db *gorm.DB, tokens *auth.Issuer, ext ExternalAPIs) *Server {
	var google *auth.GoogleVerifier
	if ext.GoogleClientID != "" {
		google = auth.NewGoogleVerifier(ext.GoogleClientID, auth.GoogleJWKSURL)
	}
	return &Server{
		db:      db,
		tokens:  tokens,
		viator:  viator.NewClient(ext.ViatorAPIKey, ext.ViatorBaseURL),
		hotels:  newHotelsClient(ext.GeoapifyAPIKey),
		google:  google,
		siteURL: strings.TrimRight(ext.SiteURL, "/"),
	}
}
```
Route - in the `/auth` group, right after the login line:
```go
			r.With(rateLimitMiddleware(loginIPLimiter, authAttemptCooldown)).Post("/login", s.handleLogin)
			r.With(rateLimitMiddleware(googleIPLimiter, googleAttemptCooldown)).Post("/google", s.handleGoogleLogin)
```

In `backend/internal/httpapi/middleware.go`, next to the other limiters:
```go
// googleAttemptCooldown is much shorter than authAttemptCooldown: a Google
// sign-in has no password to brute-force (the token must be validly signed by
// Google), so this only stops rapid double-submits and cheap floods of
// garbage tokens, not credential guessing.
const googleAttemptCooldown = 3 * time.Second

var (
	loginIPLimiter    = &perIPLimiter{last: make(map[string]time.Time)}
	registerIPLimiter = &perIPLimiter{last: make(map[string]time.Time)}
	googleIPLimiter   = &perIPLimiter{last: make(map[string]time.Time)}
)
```
(replace the existing two-line `var (...)` block with the three-line one and add the const above it).

In `backend/cmd/api/main.go`, add to the `httpapi.ExternalAPIs{...}` literal:
```go
		GoogleClientID: cfg.GoogleClientID,
```

- [ ] **Step 5: The handler**

Create `backend/internal/httpapi/google.go`:

```go
package httpapi

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type googleRequest struct {
	Credential string `json:"credential"`
}

// errGoogleEmailTaken: the Google email belongs to an account that is already
// linked to a different Google account.
var errGoogleEmailTaken = errors.New("email linked to a different google account")

// handleGoogleLogin turns a Google ID token into our own session: it signs in
// the client already linked to that Google account, links a matching password
// account, or creates a new one, then answers exactly like a password login.
func (s *Server) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if s.google == nil {
		writeError(w, http.StatusServiceUnavailable, "google sign-in is not configured")
		return
	}
	var req googleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Credential) == "" {
		writeError(w, http.StatusUnprocessableEntity, "missing google credential")
		return
	}

	claims, err := s.google.Verify(r.Context(), req.Credential)
	switch {
	case errors.Is(err, auth.ErrEmailUnverified):
		writeError(w, http.StatusForbidden, "your google email is not verified")
		return
	case errors.Is(err, auth.ErrGoogleUnavailable):
		writeError(w, http.StatusBadGateway, "could not reach google, please try again")
		return
	case err != nil:
		writeError(w, http.StatusUnauthorized, "google sign-in failed")
		return
	}

	client, created, err := s.resolveGoogleClient(claims)
	if errors.Is(err, errGoogleEmailTaken) {
		writeError(w, http.StatusConflict, "this email is linked to a different Google account")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not sign in")
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.issueAndRespond(w, status, client)
}

// resolveGoogleClient finds, links or creates the client for a verified Google
// identity, in that order: by google_sub, then by email, then a new account.
// The loop covers a concurrent request winning the race between our lookup and
// our write (a unique violation, or a link that already happened): resolve
// again from the top.
func (s *Server) resolveGoogleClient(c auth.GoogleClaims) (models.Client, bool, error) {
	email := strings.ToLower(strings.TrimSpace(c.Email))
	for range 3 {
		var client models.Client
		err := s.db.Preload("Preferences").Where("google_sub = ?", c.Sub).First(&client).Error
		if err == nil {
			return client, false, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return models.Client{}, false, err
		}

		err = s.db.Where("email = ?", email).First(&client).Error
		switch {
		case err == nil && client.GoogleSub != nil:
			return models.Client{}, false, errGoogleEmailTaken
		case err == nil:
			linked, lerr := s.linkGoogle(client.ID, c.Sub)
			if lerr != nil {
				if isUniqueViolation(lerr) {
					continue
				}
				return models.Client{}, false, lerr
			}
			if !linked {
				continue
			}
			err = s.db.Preload("Preferences").First(&client, client.ID).Error
			return client, false, err
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return models.Client{}, false, err
		}

		hash, err := auth.HashPassword(randomToken())
		if err != nil {
			return models.Client{}, false, err
		}
		sub := c.Sub
		client = models.Client{
			FullName:     googleDisplayName(c.Name, email),
			Email:        email,
			PasswordHash: hash,
			Travelers:    2,
			GoogleSub:    &sub,
		}
		err = s.db.Create(&client).Error
		if err == nil {
			return client, true, nil
		}
		if !isUniqueViolation(err) {
			return models.Client{}, false, err
		}
	}
	return models.Client{}, false, errors.New("google sign-in kept racing another request")
}

// linkGoogle attaches sub to an existing password account and disables its
// password: the account gets a hash of a random token nobody knows, and
// token_version is bumped so every earlier session dies. Registration does not
// verify email, so leaving the old password usable would let whoever
// pre-registered someone else's email keep access after that person signs in
// with Google. It reports false when the account was linked in the meantime.
func (s *Server) linkGoogle(id uint, sub string) (bool, error) {
	hash, err := auth.HashPassword(randomToken())
	if err != nil {
		return false, err
	}
	res := s.db.Model(&models.Client{}).
		Where("id = ? AND google_sub IS NULL", id).
		Updates(map[string]any{
			"google_sub":    sub,
			"password_hash": hash,
			"token_version": gorm.Expr("token_version + 1"),
		})
	return res.RowsAffected == 1, res.Error
}

var nameJunkRe = regexp.MustCompile(`[^\p{L} .'-]+`)

// googleDisplayName turns Google's display name into something that satisfies
// the rule registration enforces on FullName (letters, spaces, . ' -) instead
// of rejecting a Google user whose name has a digit or an emoji. It falls back
// to the email's local part, then to "Traveler".
func googleDisplayName(name, email string) string {
	if n := cleanName(name); n != "" {
		return n
	}
	local, _, _ := strings.Cut(email, "@")
	if n := cleanName(local); n != "" {
		return n
	}
	return "Traveler"
}

// cleanName drops disallowed characters, collapses spaces and cuts to the
// column size. It returns "" when no letter is left.
func cleanName(s string) string {
	s = strings.Join(strings.Fields(nameJunkRe.ReplaceAllString(s, "")), " ")
	if !strings.ContainsFunc(s, unicode.IsLetter) {
		return ""
	}
	if r := []rune(s); len(r) > nameMaxLength {
		s = strings.TrimSpace(string(r[:nameMaxLength]))
	}
	return s
}
```

- [ ] **Step 6: Format and run the tests**

```bash
cd backend && gofmt -w internal/httpapi internal/config cmd/api
echo GOFMT:; gofmt -l .
go build ./... && go vet ./...
go test ./internal/httpapi/ -run 'Google' -v
```
Expected: `GOFMT:` with nothing after it; every listed test PASS (`TestHandleGoogleLogin_CreatesAccount`, `_SignsInAgain`, `_LinksExistingAccount`, `_EmailLinkedToAnotherGoogleAccount`, `_Rejects` with its 4 subtests, `_NotConfigured`, `TestGoogleRouteIsRegistered`, `TestGoogleDisplayName`). If the database is not reachable the DB-backed tests print `SKIP`, which is NOT a pass: start the database (Step 1) and rerun.

- [ ] **Step 7: Run the whole backend suite**

```bash
cd backend && go test ./...
```
Expected: `ok` for every package that has tests, no `FAIL`. The existing register, login, me, bookings and currency tests must be unaffected.

- [ ] **Step 8: Add the 502 error to the spec**

In `docs/superpowers/specs/2026-09-20-google-login-design.md`, replace the text `above, 500 database.` with:
```
above, 502 Google's signing keys could not be fetched (not the caller's
fault, so not a 401), 500 database.
```

- [ ] **Step 9: Commit**

```bash
git add backend docs/superpowers/specs/2026-09-20-google-login-design.md
git commit -m "feat(api): POST /auth/google signs in, links or creates an account

The endpoint verifies a Google ID token, then resolves the client by google_sub,
else by email, else creates one. Linking to an existing password account
disables its password and bumps token_version, because registration does not
verify email. Answers 503 while GOOGLE_CLIENT_ID is unset, 502 when Google's
keys are unreachable. Throttled to one attempt per 3s per IP."
```

---

### Task 4: Frontend: the real Google button

**Files:**
- Modify: `frontend/lib/types.ts` (the `Client` type, around line 73)
- Modify: `frontend/lib/api.ts` (`authApi`, around line 68)
- Rewrite: `frontend/components/forms/google-button.tsx`
- Modify: `frontend/components/forms/login-form.tsx` (lines 57-63)
- Modify: `frontend/components/forms/register-form.tsx` (lines 114-120)
- Modify: `frontend/app/[locale]/profile/page.tsx` (lines 87-90)

**Interfaces:**
- Consumes (Task 3): `POST /api/v1/auth/google`, body `{ credential }`, response `{ token, client }`, `client.googleLinked`.
- Produces: `authApi.google(payload: { credential: string }) => Promise<AuthResponse>`; `Client.googleLinked?: boolean`; `<GoogleButton />` now renders the button and the "or" divider (nothing when `NEXT_PUBLIC_GOOGLE_CLIENT_ID` is unset).

The frontend has no unit-test tooling, so the verification here is eslint, tsc and a production build in a disposable container (a real sign-in is checked in Task 6).

- [ ] **Step 1: Type and API client**

In `frontend/lib/types.ts`, add the field to `Client` between `avatarUrl` and `preferences`:
```ts
  avatarUrl: string;
  // True once the account signs in with Google (its password is disabled).
  // Absent on sessions saved before this field existed, treated as false.
  googleLinked?: boolean;
  preferences?: Preference[];
```

In `frontend/lib/api.ts`, extend `authApi` (after `login`):
```ts
  login: (payload: { email: string; password: string }) =>
    api<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  /** `credential` is the ID token Google's button hands to the browser. */
  google: (payload: { credential: string }) =>
    api<AuthResponse>("/auth/google", {
      method: "POST",
      body: JSON.stringify(payload),
    }),
};
```

- [ ] **Step 2: Rewrite the button**

Replace the whole content of `frontend/components/forms/google-button.tsx` with:

```tsx
"use client";

import { useEffect, useRef } from "react";
import { useLocale, useTranslations } from "next-intl";
import { useTheme } from "next-themes";
import { toast } from "sonner";
import { ApiError, authApi } from "@/lib/api";
import { useRouter } from "@/lib/i18n/navigation";
import { saveSession } from "@/lib/session";

// Public OAuth client ID, inlined at build time. Unset (a deploy that has not
// configured Google yet) renders nothing at all, not a dead button.
const CLIENT_ID = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;
const GSI_SRC = "https://accounts.google.com/gsi/client";
const MAX_WIDTH = 400; // Google's cap for renderButton

type GoogleId = {
  initialize: (config: {
    client_id: string;
    callback: (response: { credential: string }) => void;
  }) => void;
  renderButton: (parent: HTMLElement, options: Record<string, string | number>) => void;
};

declare global {
  interface Window {
    google?: { accounts: { id: GoogleId } };
  }
}

// One script tag and one initialize() for the page's lifetime (Google's docs
// say to call initialize once), so the callback goes through a module-level
// handler that whichever GoogleButton is mounted keeps pointing at itself.
const handler: { onCredential?: (credential: string) => void } = {};
let gsi: Promise<GoogleId> | undefined;

function loadGsi(clientId: string): Promise<GoogleId> {
  gsi ??= new Promise<GoogleId>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = GSI_SRC;
    script.async = true;
    script.onload = () => {
      const id = window.google?.accounts.id;
      if (!id) {
        gsi = undefined;
        reject(new Error("Google Identity script loaded without window.google"));
        return;
      }
      id.initialize({
        client_id: clientId,
        callback: (response) => handler.onCredential?.(response.credential),
      });
      resolve(id);
    };
    script.onerror = () => {
      gsi = undefined; // let a later mount try again
      reject(new Error("Google Identity script failed to load"));
    };
    document.head.appendChild(script);
  });
  return gsi;
}

export function GoogleButton() {
  const t = useTranslations("forms");
  const router = useRouter();
  const locale = useLocale();
  const { resolvedTheme } = useTheme();
  const slot = useRef<HTMLDivElement>(null);

  useEffect(() => {
    handler.onCredential = async (credential) => {
      try {
        const res = await authApi.google({ credential });
        saveSession(res.token, res.client);
        toast.success(t("loginDoneTitle"));
        router.push("/");
      } catch (err) {
        toast.error(err instanceof ApiError ? err.message : t("submitError"));
      }
    };
  }, [t, router]);

  useEffect(() => {
    if (!CLIENT_ID) return;
    let cancelled = false;
    loadGsi(CLIENT_ID)
      .then((id) => {
        const el = slot.current;
        if (cancelled || !el) return;
        el.replaceChildren();
        // ponytail: the width is measured when the button renders, not on
        // window resize. Re-render on resize if a fixed width ever looks off.
        id.renderButton(el, {
          type: "standard",
          text: "continue_with",
          shape: "rectangular",
          size: "large",
          logo_alignment: "left",
          theme: resolvedTheme === "dark" ? "filled_black" : "outline",
          width: Math.min(Math.round(el.clientWidth) || MAX_WIDTH, MAX_WIDTH),
          locale,
        });
      })
      .catch(() => {
        // Script blocked (ad blocker, tracking protection): the email and
        // password form below still works.
      });
    return () => {
      cancelled = true;
    };
  }, [locale, resolvedTheme]);

  if (!CLIENT_ID) return null;

  return (
    <>
      <div ref={slot} className="min-h-10" />
      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        {t("orDivider")}
        <span className="h-px flex-1 bg-hairline" />
      </div>
    </>
  );
}
```

- [ ] **Step 3: Move the divider out of both forms**

In `frontend/components/forms/login-form.tsx`, replace
```tsx
      <GoogleButton />

      <div className="flex items-center gap-3 text-[13px] text-ink-muted">
        <span className="h-px flex-1 bg-hairline" />
        {t("orDivider")}
        <span className="h-px flex-1 bg-hairline" />
      </div>
```
with
```tsx
      <GoogleButton />
```
Make the identical replacement in `frontend/components/forms/register-form.tsx` (same block, lines 114-120).

- [ ] **Step 4: Hide the password section for Google accounts**

In `frontend/app/[locale]/profile/page.tsx`, replace
```tsx
      <section className="border-b border-hairline py-10">
        <h2 className="mb-4 text-lg font-semibold text-ink">{t("passwordTitle")}</h2>
        <ChangePasswordForm />
      </section>
```
with
```tsx
      {!client.googleLinked && (
        <section className="border-b border-hairline py-10">
          <h2 className="mb-4 text-lg font-semibold text-ink">{t("passwordTitle")}</h2>
          <ChangePasswordForm />
        </section>
      )}
```

- [ ] **Step 5: Lint and typecheck in a disposable container**

Run from the repo root (Git Bash). The source is mounted read-only and copied, so nothing is written back to the repo:
```bash
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)/frontend:/src:ro" node:22-bookworm-slim \
  sh -c "mkdir /app && cp -r /src/. /app && cd /app && npm ci --no-audit --no-fund >/dev/null 2>&1 && npx eslint . ; echo ESLINT_EXIT=\$? ; npx tsc --noEmit && echo TSC_OK"
```
Expected: `ESLINT_EXIT=0` and `TSC_OK`. ESLint may still print the 4 known pre-existing `react-hooks/set-state-in-effect` warnings (`site-header.tsx`, `count-up.tsx`, `session.ts`, `wishlist-context.tsx`); there must be NO warning or error that names `google-button.tsx`, `login-form.tsx`, `register-form.tsx`, `profile/page.tsx`, `api.ts` or `types.ts`. If the new file trips a rule, fix the code; do not add an eslint-disable.

- [ ] **Step 6: Production build**

```bash
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)/frontend:/src:ro" node:22-bookworm-slim \
  sh -c "mkdir /app && cp -r /src/. /app && cd /app && npm ci --no-audit --no-fund >/dev/null 2>&1 && npm run build 2>&1 | tail -15"
```
Expected: the build finishes with the route table and no `Failed to compile`. (It fetches the Inter font from Google, so it needs internet.)

- [ ] **Step 7: Commit**

```bash
git add frontend
git commit -m "feat(web): real Google sign-in button on login and register

Renders Google's own button through Identity Services (theme follows dark mode,
locale follows the site), posts the ID token to /auth/google and stores the
session like a password login. The 'or' divider moves into the component so a
deploy without NEXT_PUBLIC_GOOGLE_CLIENT_ID shows neither. The password section
of the profile page is hidden for Google accounts."
```

---

### Task 5: Configuration plumbing and docs

**Files:**
- Modify: `docker-compose.yml`, `docker-compose.staging.yml`
- Modify: `frontend/Dockerfile`
- Modify: `deploy/.env.prod.example`, `deploy/.env.staging.example`
- Modify: `docs/API.md`, `CLAUDE.md`

**Interfaces:**
- Consumes: the env names from the Global Constraints.
- Produces: `GOOGLE_CLIENT_ID` reaching the api container's env and the web image's build (`NEXT_PUBLIC_GOOGLE_CLIENT_ID`).

- [ ] **Step 1: Base compose**

In `docker-compose.yml`, api service, right after the `GEOAPIFY_API_KEY` line:
```yaml
      GEOAPIFY_API_KEY: ${GEOAPIFY_API_KEY:-}
      # Sign In With Google client ID (public, not a secret). The same value
      # the web build below inlines as NEXT_PUBLIC_GOOGLE_CLIENT_ID. Set it in
      # a root .env (gitignored) - while empty the button is hidden and
      # POST /auth/google answers 503.
      GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
```
Web service, replace
```yaml
      args:
        NEXT_PUBLIC_API_URL: http://localhost:8080
        NEXT_PUBLIC_ADMIN_URL: http://localhost:9033
    environment:
      NEXT_PUBLIC_API_URL: http://localhost:8080
      NEXT_PUBLIC_ADMIN_URL: http://localhost:9033
```
with
```yaml
      args:
        NEXT_PUBLIC_API_URL: http://localhost:8080
        NEXT_PUBLIC_ADMIN_URL: http://localhost:9033
        NEXT_PUBLIC_GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
    environment:
      NEXT_PUBLIC_API_URL: http://localhost:8080
      NEXT_PUBLIC_ADMIN_URL: http://localhost:9033
      NEXT_PUBLIC_GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
```
The prod overlay (`docker-compose.prod.yml`) needs no edit: compose merges the `args` and `environment` maps, so it inherits these.

- [ ] **Step 2: Staging compose**

In `docker-compose.staging.yml`, `staging-api` environment, after `GEOAPIFY_API_KEY: ${GEOAPIFY_API_KEY:-}`:
```yaml
      GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
```
`staging-web`, replace
```yaml
      args:
        NEXT_PUBLIC_API_URL: https://staging.farhaven.cloud
        NEXT_PUBLIC_ADMIN_URL: https://staging.farhaven.cloud
    container_name: staging-web-1
    environment:
      NEXT_PUBLIC_API_URL: https://staging.farhaven.cloud
      NEXT_PUBLIC_ADMIN_URL: https://staging.farhaven.cloud
```
with
```yaml
      args:
        NEXT_PUBLIC_API_URL: https://staging.farhaven.cloud
        NEXT_PUBLIC_ADMIN_URL: https://staging.farhaven.cloud
        NEXT_PUBLIC_GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
    container_name: staging-web-1
    environment:
      NEXT_PUBLIC_API_URL: https://staging.farhaven.cloud
      NEXT_PUBLIC_ADMIN_URL: https://staging.farhaven.cloud
      NEXT_PUBLIC_GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID:-}
```

- [ ] **Step 3: Dockerfile**

`docker-compose.dev.yml` needs no edit: it overrides `web` with `build: !reset null` but its `environment` map merges with the base file's, so `NEXT_PUBLIC_GOOGLE_CLIENT_ID` from Step 1 reaches `next dev` as a runtime env var.

In `frontend/Dockerfile`, build stage, replace
```dockerfile
ARG NEXT_PUBLIC_ADMIN_URL=http://localhost:9033
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_ADMIN_URL=$NEXT_PUBLIC_ADMIN_URL
```
with
```dockerfile
ARG NEXT_PUBLIC_ADMIN_URL=http://localhost:9033
ARG NEXT_PUBLIC_GOOGLE_CLIENT_ID=
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_ADMIN_URL=$NEXT_PUBLIC_ADMIN_URL
ENV NEXT_PUBLIC_GOOGLE_CLIENT_ID=$NEXT_PUBLIC_GOOGLE_CLIENT_ID
```

- [ ] **Step 4: Env examples**

Append to `deploy/.env.prod.example`:
```
# Sign In With Google: the public OAuth client ID from Google Cloud Console
# (not a secret). One value feeds both the api and the web build. Empty hides
# the button and makes POST /auth/google answer 503. The web image is built
# with it, so after changing it redeploy (rebuild), not just restart.
GOOGLE_CLIENT_ID=
```
Append the same block to `deploy/.env.staging.example` (the staging stack reads only `.env.staging`, so the variable must live there too).

- [ ] **Step 5: Verify the compose plumbing**

```bash
GOOGLE_CLIENT_ID=abc123.apps.googleusercontent.com POSTGRES_PASSWORD=x JWT_SECRET=x \
  docker compose -f docker-compose.yml -f docker-compose.prod.yml config | grep -n "GOOGLE"
```
Expected: 3 lines, all ending in `abc123.apps.googleusercontent.com` (api env `GOOGLE_CLIENT_ID`, web build arg and web env `NEXT_PUBLIC_GOOGLE_CLIENT_ID`).
```bash
GOOGLE_CLIENT_ID=abc123.apps.googleusercontent.com STAGING_POSTGRES_PASSWORD=x STAGING_JWT_SECRET=x \
  docker compose -f docker-compose.staging.yml config | grep -n "GOOGLE"
GOOGLE_CLIENT_ID=abc123.apps.googleusercontent.com \
  docker compose -f docker-compose.yml -f docker-compose.dev.yml config | grep -n "GOOGLE"
```
Expected: staging shows 3 lines (api env, web build arg, web env); the dev overlay shows 2 lines (api env and web env, the overlay drops the web `build` section so there is no build arg). With the variable unset, the same commands must still succeed and print empty values.

- [ ] **Step 6: Prove the value is inlined into the client bundle**

```bash
MSYS_NO_PATHCONV=1 docker build --target build -t gsi-inline-check \
  --build-arg NEXT_PUBLIC_GOOGLE_CLIENT_ID=inline-check.apps.googleusercontent.com frontend
docker run --rm gsi-inline-check sh -c 'grep -rl "inline-check.apps.googleusercontent.com" .next/static | head -3'
docker rmi gsi-inline-check
```
Expected: at least one `.js` chunk path is printed. No output means the build arg does not reach the bundle: recheck the Dockerfile `ARG`/`ENV` lines from Step 3.

- [ ] **Step 7: Commit the plumbing**

```bash
git add docker-compose.yml docker-compose.staging.yml frontend/Dockerfile deploy/.env.prod.example deploy/.env.staging.example
git commit -m "feat(devops): pass GOOGLE_CLIENT_ID to the api and the web build

One value feeds the api env and the web build arg (NEXT_PUBLIC_ is inlined at
build time). Prod inherits it through the base compose; staging reads it from
.env.staging."
```

- [ ] **Step 8: Document the endpoint in `docs/API.md`**

Rate-limit table: after the row `| \`POST /auth/register\`, \`POST /auth/login\` | ~12s per IP (~5/min) |` add:
```
| `POST /auth/google` | 3s per IP |
```
Auth section: insert this before the `### \`GET /auth/me\`` heading:
```markdown
### `POST /auth/google`
Rate-limited (3s/IP). Body: `{ "credential": "<Google ID token>" }`, the value
Google's sign-in button returns to the browser. The token is verified
server-side (signature against Google's keys, audience, issuer, expiry,
verified email). Resolution: an account already linked to that Google `sub`
signs in; else an account with the same email is **linked and its password
disabled** (all earlier sessions are revoked); else a new account is created
(2 travelers, no preferences, no usable password).
200 → `{ token, client }` (sign-in or link), 201 → same shape (new account).
`401` invalid token, `403` Google email not verified, `409` the email belongs
to an account linked to a different Google account, `422` missing credential,
`502` Google's signing keys could not be fetched, `503` when `GOOGLE_CLIENT_ID`
is not configured.
```
Client shape: change the sentence `(also returned by register/login/me, \`passwordHash\`/\`tokenVersion\` never serialized)` to `(also returned by register/login/me/google; \`passwordHash\`, \`tokenVersion\` and \`googleSub\` are never serialized, \`googleLinked\` is derived)`, and add `"googleLinked": false,` after the `"avatarUrl": "",` line of the JSON example.

- [ ] **Step 9: Add the design notes to `CLAUDE.md`**

Insert this section immediately before `### Frontend data flow`:
```markdown
### Google sign-in: we verify the ID token, then it is just our JWT
`POST /auth/google` takes the ID token (`credential`) that Google's own
rendered button hands to the browser (Google Identity Services: no client
secret, no redirect URI), verifies it in `internal/auth/google.go` (RS256
against Google's JWKS cached 1h; `aud` = `GOOGLE_CLIENT_ID`, `iss`, `exp`,
`email_verified`) and answers with the same `{ token, client }` as a password
login. Account resolution lives in `httpapi/google.go`: by `google_sub`, else
by email, else a new account. **Linking to an existing password account
disables its password** (random-token hash plus a `token_version` bump)
because registration does not verify email, so a pre-registered password
would otherwise outlive the real owner's first Google sign-in; there is no
password reset, so that account is Google-only afterwards.
`Client.MarshalJSON` adds `googleLinked`, which hides the change-password
section on the profile page. `GOOGLE_CLIENT_ID` (api env) and
`NEXT_PUBLIC_GOOGLE_CLIENT_ID` (web build arg, inlined at build time) are the
same public value; unset hides the button and makes the endpoint answer 503.
Origins to register in Google Cloud Console: `http://localhost`,
`http://localhost:3000`, staging, apex and `www`, no redirect URIs. The two
i18n keys `forms.continueWithGoogle` and `forms.googleDemoToast` are dead but
left in place (the content seed is upsert-only). Design and rationale:
`docs/superpowers/specs/2026-09-20-google-login-design.md`.
```

- [ ] **Step 10: Check the docs and commit**

```bash
echo ADDED_EM_DASHES:; git diff -U0 -- docs/API.md CLAUDE.md | grep '^+' | grep -c $'\xe2\x80\x94'
echo ADDED_EN_DASHES:; git diff -U0 -- docs/API.md CLAUDE.md | grep '^+' | grep -c $'\xe2\x80\x93'
```
Expected: `0` after each label (both files already contain older dashes, so only the lines this task added are checked; `grep -c` exits 1 when the count is 0, that is fine). Then:
```bash
git diff --cached --check; git add docs/API.md CLAUDE.md
git commit -m "docs: document POST /auth/google and the Google sign-in design notes"
```

---

### Task 6: Rollout and verification

This task is mostly steps only the user can do (Google Cloud Console, writes on the VPS). Every step that writes to the server or pushes needs an explicit go-ahead in chat; the auto-mode classifier blocks unsanctioned SSH writes and `gh pr merge`, so hand those over with `!` when denied.

- [ ] **Step 1 (user): create the Google OAuth client**

1. Open https://console.cloud.google.com, create or pick a project (for example "Farhaven").
2. OAuth consent screen (recently renamed "Google Auth Platform", sections Branding and Audience): user type External; app name `Farhaven`; a support email; authorized domain `farhaven.cloud`; a developer contact email. Leave scopes at the defaults (`openid`, `email`, `profile`). Set the publishing status to **In production** (in Testing only listed test users can sign in).
3. Clients (or Credentials, Create credentials, OAuth client ID): application type **Web application**, name `Farhaven web`.
   - Authorized JavaScript origins: `http://localhost`, `http://localhost:3000`, `https://staging.farhaven.cloud`, `https://farhaven.cloud`, `https://www.farhaven.cloud`
   - Authorized redirect URIs: none.
4. Copy the Client ID (`<digits>-<hash>.apps.googleusercontent.com`). It is public, not a secret; it is used as `<CLIENT_ID>` below.

- [ ] **Step 2: end-to-end check on a local stack (recommended before pushing)**

Put the ID in the root `.env` (gitignored), then rebuild and start the dev stack:
```bash
printf '\nGOOGLE_CLIENT_ID=<CLIENT_ID>\n' >> .env
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build api web
```
(`web` must be recreated, not restarted, for the new env to apply.) Open `http://localhost:3000/login`:
- Google's button appears above the "or" divider; sign in with a real Google account: you land on `/`, the header shows the account, and
  ```bash
  docker exec travel-agency-db-1 psql -U travel -d travel_agency -c "select id, email, google_sub is not null as linked from clients order by id desc limit 3"
  ```
  shows the new row with `linked = t`. The profile page has no password section.
- Link flow: register a password account with a second Google address you own, sign out, click "Continue with Google" with that same address: the password login now fails with 401 and the profile page has no password section.
- Switch to dark mode and to `/ru` and `/lv`: the button re-renders in the matching theme and language.

- [ ] **Step 3 (server write, needs a go-ahead): put the ID on the VPS**

Staging reads `/root/farhaven/.env.staging` and prod reads `/root/farhaven/.env`:
```
! ssh farhaven "printf '\nGOOGLE_CLIENT_ID=%s\n' '<CLIENT_ID>' | tee -a /root/farhaven/.env.staging >> /root/farhaven/.env"
```
Then verify read-only:
```bash
ssh farhaven "grep -c '^GOOGLE_CLIENT_ID=' /root/farhaven/.env /root/farhaven/.env.staging"
```
Expected: `1` for each file. Writing prod's `.env` now is harmless: prod only rebuilds on a merge to `main`.

- [ ] **Step 4 (needs a go-ahead): push `dev`, watch CI and the staging deploy**

```bash
git push origin dev
gh run list --branch dev --limit 1 --json databaseId --jq '.[0].databaseId'
gh run watch <that id> --exit-status
```
Expected: `backend`, `frontend`, `deploy checks` and `deploy` all green. The staging web image rebuilds because the build arg changed.

- [ ] **Step 5: verify staging**

From the VPS (this Windows machine's network intercepts TLS to these domains, so do not test from here):
```bash
ssh farhaven "curl -s -w ' HTTP %{http_code}\n' -X POST https://staging.farhaven.cloud/api/v1/auth/google -H 'Content-Type: application/json' -d '{\"credential\":\"garbage\"}'"
```
Expected: `{"error":"google sign-in failed"} HTTP 401`. A `503` means the api container did not get `GOOGLE_CLIENT_ID` (recheck Step 3 and redeploy staging).
Then, in a browser on `https://staging.farhaven.cloud/login`, repeat the sign-in and link checks from Step 2 with a real Google account, in light and dark themes, on `/ru` and `/lv`.

- [ ] **Step 6 (needs a go-ahead): ship to prod**

Open a PR `dev` into `main` and merge it with `--merge` (do not delete `dev`):
```bash
gh pr create --base main --head dev --title "feat: Google sign-in" --body "Real Google sign-in on login and register. Design: docs/superpowers/specs/2026-09-20-google-login-design.md. Verified on staging."
gh pr merge <number> --merge
```
CI on `main` then deploys prod. Verify from the VPS:
```bash
ssh farhaven "curl -s -w ' HTTP %{http_code}\n' -X POST https://farhaven.cloud/api/v1/auth/google -H 'Content-Type: application/json' -d '{\"credential\":\"garbage\"}'"
```
Expected: `{"error":"google sign-in failed"} HTTP 401`. Then a real Google sign-in on `https://farhaven.cloud/login` and on `https://www.farhaven.cloud/login`.

- [ ] **Step 7: regression check that the rate limit trust boundary is untouched**

Repeat the three-login spoofing check from the earlier fix:
```
! ssh farhaven 'for ip in 1.1.1.1 2.2.2.2 3.3.3.3; do curl -s -o /dev/null -w "%{http_code}\n" --max-time 10 -X POST https://farhaven.cloud/api/v1/auth/login -H "Content-Type: application/json" -H "X-Real-IP: $ip" -H "True-Client-IP: $ip" -d "{\"email\":\"x@example.invalid\",\"password\":\"x\"}"; done'
```
Expected: `401`, `429`, `429`.

- [ ] **Step 8: sync branches**

After the merge, fast-forward local `dev` to `main` (`git checkout dev && git merge --ff-only origin/main`) so the next piece of work starts from a `dev` that contains the merge commit.
