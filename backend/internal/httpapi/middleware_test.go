package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestRateLimitMiddleware covers priority item #9 from the Sep 2026 audit:
// login/register had no rate limiting at all, and the underlying limiter
// must key on the per-request RemoteAddr (RealIP-resolved upstream, see
// router.go) rather than lump every client into one shared bucket.
func TestRateLimitMiddleware(t *testing.T) {
	limiter := &perIPLimiter{last: make(map[string]time.Time)}
	handler := rateLimitMiddleware(limiter, 50*time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	reqFrom := func(remoteAddr string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = remoteAddr
		return r
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, reqFrom("1.2.3.4"))
	if rec.Code != http.StatusOK {
		t.Fatalf("first request from a fresh IP: got %d, want %d", rec.Code, http.StatusOK)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, reqFrom("1.2.3.4"))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request within cooldown: got %d, want %d", rec.Code, http.StatusTooManyRequests)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, reqFrom("5.6.7.8"))
	if rec.Code != http.StatusOK {
		t.Fatalf("request from a different IP: got %d, want %d (buckets must not share)", rec.Code, http.StatusOK)
	}

	time.Sleep(60 * time.Millisecond)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, reqFrom("1.2.3.4"))
	if rec.Code != http.StatusOK {
		t.Fatalf("request after cooldown elapsed: got %d, want %d", rec.Code, http.StatusOK)
	}
}
