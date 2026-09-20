package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// tokenServer stands in for Google's token endpoint: it records the last form
// it was sent and answers with the given status and JSON body.
type tokenServer struct {
	*httptest.Server
	form url.Values
}

func newTokenServer(t *testing.T, status int, body any) *tokenServer {
	t.Helper()
	ts := &tokenServer{}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			http.Error(w, "wrong request shape", http.StatusBadRequest)
			return
		}
		_ = r.ParseForm()
		ts.form = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(ts.Close)
	return ts
}

func TestGoogleCodeExchange(t *testing.T) {
	// Built at run time so no secret-shaped literal sits in the source.
	secret := strings.Repeat("s", 12)
	srv := newTokenServer(t, http.StatusOK, map[string]string{"id_token": "the.id.token", "access_token": "ignored"})
	ex := NewGoogleCodeExchanger(testClientID, secret, srv.URL)

	got, err := ex.Exchange(context.Background(), "one-time-code", "https://farhaven.cloud")
	if err != nil {
		t.Fatalf("Exchange: %v", err)
	}
	if got != "the.id.token" {
		t.Fatalf("got id token %q, want the.id.token", got)
	}

	// What Google's token endpoint must receive for the popup code flow.
	want := map[string]string{
		"code":          "one-time-code",
		"client_id":     testClientID,
		"client_secret": secret,
		"redirect_uri":  "https://farhaven.cloud",
		"grant_type":    "authorization_code",
	}
	for k, v := range want {
		if srv.form.Get(k) != v {
			t.Errorf("form field %s = %q, want %q", k, srv.form.Get(k), v)
		}
	}
}

func TestGoogleCodeExchangeErrors(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    map[string]string
		wantErr error
	}{
		{"code expired or already used", http.StatusBadRequest, map[string]string{"error": "invalid_grant"}, ErrInvalidGoogleToken},
		{"our client is misconfigured", http.StatusUnauthorized, map[string]string{"error": "invalid_client"}, ErrGoogleUnavailable},
		{"redirect uri mismatch", http.StatusBadRequest, map[string]string{"error": "redirect_uri_mismatch"}, ErrGoogleUnavailable},
		{"google is failing", http.StatusServiceUnavailable, map[string]string{"error": "backend_error"}, ErrGoogleUnavailable},
		{"no id_token (openid scope missing)", http.StatusOK, map[string]string{"access_token": "x"}, ErrGoogleUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newTokenServer(t, c.status, c.body)
			ex := NewGoogleCodeExchanger(testClientID, strings.Repeat("s", 12), srv.URL)
			_, err := ex.Exchange(context.Background(), "code", "https://farhaven.cloud")
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestGoogleCodeExchangeUnreachable(t *testing.T) {
	srv := newTokenServer(t, http.StatusOK, map[string]string{"id_token": "x"})
	srv.Close() // Google's token endpoint is unreachable
	ex := NewGoogleCodeExchanger(testClientID, strings.Repeat("s", 12), srv.URL)

	_, err := ex.Exchange(context.Background(), "code", "https://farhaven.cloud")
	if !errors.Is(err, ErrGoogleUnavailable) {
		t.Fatalf("got %v, want ErrGoogleUnavailable", err)
	}
}
