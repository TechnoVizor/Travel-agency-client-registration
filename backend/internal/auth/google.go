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
