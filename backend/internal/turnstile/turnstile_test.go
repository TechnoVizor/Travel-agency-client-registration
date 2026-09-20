package turnstile

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// siteverify stands in for Cloudflare's endpoint: it counts requests, records
// the last form it received and answers with the given status and JSON body.
type siteverify struct {
	*httptest.Server
	hits atomic.Int32
	form url.Values
}

func newSiteverify(t *testing.T, status int, body any) *siteverify {
	t.Helper()
	sv := &siteverify{}
	sv.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sv.hits.Add(1)
		_ = r.ParseForm()
		sv.form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if s, ok := body.(string); ok {
			_, _ = w.Write([]byte(s)) // raw, for the "not JSON" case
			return
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(sv.Close)
	return sv
}

// secret is built at run time so no secret-shaped literal sits in the source.
func secret() string { return strings.Repeat("s", 12) }

func TestVerifyAccepts(t *testing.T) {
	sv := newSiteverify(t, http.StatusOK, map[string]any{"success": true, "error-codes": []string{}})
	v := New(secret(), sv.URL)

	if err := v.Verify(context.Background(), "the-token", "203.0.113.7"); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	// What Cloudflare must receive.
	for k, want := range map[string]string{"secret": secret(), "response": "the-token", "remoteip": "203.0.113.7"} {
		if got := sv.form.Get(k); got != want {
			t.Errorf("form field %s = %q, want %q", k, got, want)
		}
	}
}

func TestVerifyOmitsRemoteIPWhenUnknown(t *testing.T) {
	sv := newSiteverify(t, http.StatusOK, map[string]any{"success": true})
	if err := New(secret(), sv.URL).Verify(context.Background(), "t", ""); err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if _, present := sv.form["remoteip"]; present {
		t.Errorf("remoteip sent although unknown: %v", sv.form["remoteip"])
	}
}

func TestVerifyMissingTokenNeverCallsCloudflare(t *testing.T) {
	sv := newSiteverify(t, http.StatusOK, map[string]any{"success": true})
	err := New(secret(), sv.URL).Verify(context.Background(), "", "203.0.113.7")
	if !errors.Is(err, ErrRejected) {
		t.Fatalf("got %v, want ErrRejected", err)
	}
	if n := sv.hits.Load(); n != 0 {
		t.Errorf("siteverify was called %d times for an empty token", n)
	}
}

func TestVerifyClassifiesFailures(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    any
		wantErr error
	}{
		{"invalid token", http.StatusOK, map[string]any{"success": false, "error-codes": []string{"invalid-input-response"}}, ErrRejected},
		{"expired or already used", http.StatusOK, map[string]any{"success": false, "error-codes": []string{"timeout-or-duplicate"}}, ErrRejected},
		{"our secret is wrong", http.StatusOK, map[string]any{"success": false, "error-codes": []string{"invalid-input-secret"}}, ErrUnavailable},
		{"our secret is missing", http.StatusOK, map[string]any{"success": false, "error-codes": []string{"missing-input-secret"}}, ErrUnavailable},
		{"cloudflare internal error", http.StatusOK, map[string]any{"success": false, "error-codes": []string{"internal-error"}}, ErrUnavailable},
		{"cloudflare is failing", http.StatusBadGateway, map[string]any{"error": "bad gateway"}, ErrUnavailable},
		{"answer is not JSON", http.StatusOK, "<html>oops</html>", ErrUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sv := newSiteverify(t, c.status, c.body)
			err := New(secret(), sv.URL).Verify(context.Background(), "tok", "203.0.113.7")
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestVerifyUnreachable(t *testing.T) {
	sv := newSiteverify(t, http.StatusOK, map[string]any{"success": true})
	sv.Close() // Cloudflare cannot be reached
	err := New(secret(), sv.URL).Verify(context.Background(), "tok", "203.0.113.7")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v, want ErrUnavailable", err)
	}
}
