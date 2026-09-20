package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
)

type ctxKey string

const clientIDKey ctxKey = "clientID"

// requireAuth rejects requests without a valid bearer token and stashes the
// resolved client ID in the request context.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		id, tokenVersion, err := s.tokens.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		// Reject a token whose version doesn't match the account's current
		// one - it was issued before a password change or "sign out
		// everywhere" bumped it. This is the only way to revoke a JWT
		// before it naturally expires.
		var client models.Client
		if err := s.db.Select("token_version").First(&client, id).Error; err != nil || client.TokenVersion != tokenVersion {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		ctx := context.WithValue(r.Context(), clientIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func clientIDFrom(r *http.Request) (uint, bool) {
	id, ok := r.Context().Value(clientIDKey).(uint)
	return id, ok
}

// authAttemptCooldown throttles login/register to roughly one attempt every
// 12s per client IP (~5/min) - both were completely unthrottled before,
// letting a script brute-force a password or mass-register accounts at line
// speed. r.RemoteAddr is already RealIP-resolved by the time this runs (see
// middleware.RealIP in Router), and nginx overwrites any client-supplied
// X-Forwarded-For with the real connecting address, so this can't be routed
// around by spoofing the header.
//
// ponytail: reuses perIPLimiter (inquiries.go) as-is - a fixed per-IP
// cooldown, not a real rolling-window bucket. Simplest thing that closes the
// gap; upgrade to a token bucket if 12s between legitimate retries (e.g. a
// mistyped password) proves too strict in practice.
const authAttemptCooldown = 12 * time.Second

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

// rateLimitMiddleware rejects a request with 429 when limiter has already
// let this client through within cooldown.
func rateLimitMiddleware(limiter *perIPLimiter, cooldown time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !limiter.allow(r.RemoteAddr, cooldown) {
				writeError(w, http.StatusTooManyRequests, "too many attempts - please wait a moment and try again")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
