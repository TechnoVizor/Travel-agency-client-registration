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
