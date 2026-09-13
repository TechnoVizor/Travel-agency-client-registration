package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHandleRegister(t *testing.T) {
	s, _ := newTestServer(t)

	cases := []struct {
		name       string
		body       registerRequest
		wantStatus int
	}{
		{"valid", registerRequest{FullName: "Jamie Doe", Email: "jamie1@example.com", Password: "correcthorse", Travelers: 2, Preferences: []string{}}, http.StatusCreated},
		{"invalid email", registerRequest{FullName: "Jamie Doe", Email: "not-an-email", Password: "correcthorse", Travelers: 2, Preferences: []string{}}, http.StatusUnprocessableEntity},
		{"short password", registerRequest{FullName: "Jamie Doe", Email: "jamie2@example.com", Password: "short", Travelers: 2, Preferences: []string{}}, http.StatusUnprocessableEntity},
		{"password over 72 bytes", registerRequest{FullName: "Jamie Doe", Email: "jamie3@example.com", Password: repeatByte("a", 73), Travelers: 2, Preferences: []string{}}, http.StatusUnprocessableEntity},
		{"name with digits", registerRequest{FullName: "Jamie123", Email: "jamie4@example.com", Password: "correcthorse", Travelers: 2, Preferences: []string{}}, http.StatusUnprocessableEntity},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doJSON(t, s.handleRegister, http.MethodPost, "/auth/register", mustJSON(t, c.body))
			if rec.Code != c.wantStatus {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.wantStatus, rec.Body.String())
			}
			if c.wantStatus == http.StatusCreated {
				var res authResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if res.Token == "" {
					t.Fatal("no token in response")
				}
				if res.Client.PasswordHash != "" {
					t.Fatal("password hash leaked in response")
				}
			}
		})
	}

	t.Run("duplicate email", func(t *testing.T) {
		body := mustJSON(t, registerRequest{FullName: "Jamie Doe", Email: "dupe@example.com", Password: "correcthorse", Travelers: 2, Preferences: []string{}})
		first := doJSON(t, s.handleRegister, http.MethodPost, "/auth/register", body)
		if first.Code != http.StatusCreated {
			t.Fatalf("first register: got %d, want %d", first.Code, http.StatusCreated)
		}
		second := doJSON(t, s.handleRegister, http.MethodPost, "/auth/register", body)
		if second.Code != http.StatusConflict {
			t.Fatalf("duplicate register: got %d, want %d", second.Code, http.StatusConflict)
		}
	})
}

func TestHandleLogin(t *testing.T) {
	s, tx := newTestServer(t)
	createTestClient(t, tx, "login@example.com", "correcthorse")

	cases := []struct {
		name       string
		body       loginRequest
		wantStatus int
	}{
		{"correct credentials", loginRequest{Email: "login@example.com", Password: "correcthorse"}, http.StatusOK},
		{"correct credentials, different email case", loginRequest{Email: "LOGIN@example.com", Password: "correcthorse"}, http.StatusOK},
		{"wrong password", loginRequest{Email: "login@example.com", Password: "wrong-one"}, http.StatusUnauthorized},
		{"unknown email", loginRequest{Email: "nobody@example.com", Password: "correcthorse"}, http.StatusUnauthorized},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doJSON(t, s.handleLogin, http.MethodPost, "/auth/login", mustJSON(t, c.body))
			if rec.Code != c.wantStatus {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestHandleMe(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "me@example.com", "correcthorse")
	token := tokenFor(t, s, client)

	t.Run("valid token", func(t *testing.T) {
		rec := doJSON(t, authed(s, token, s.handleMe), http.MethodGet, "/auth/me", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("missing token", func(t *testing.T) {
		rec := doJSON(t, s.requireAuth(http.HandlerFunc(s.handleMe)).ServeHTTP, http.MethodGet, "/auth/me", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("garbage token", func(t *testing.T) {
		rec := doJSON(t, authed(s, "not-a-real-token", s.handleMe), http.MethodGet, "/auth/me", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}

// TestHandleChangePassword covers the token_version revocation added
// alongside bug 7 (password length bound): a password change must
// invalidate the token used to make the request while handing back a fresh
// one that still works.
func TestHandleChangePassword(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "changepw@example.com", "correcthorse")
	oldToken := tokenFor(t, s, client)

	t.Run("wrong current password", func(t *testing.T) {
		body := mustJSON(t, changePasswordRequest{CurrentPassword: "wrong-one", NewPassword: "newpassword1"})
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password", body)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("password too long", func(t *testing.T) {
		body := mustJSON(t, changePasswordRequest{CurrentPassword: "correcthorse", NewPassword: repeatByte("a", 73)})
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password", body)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}
	})

	t.Run("success rotates the token", func(t *testing.T) {
		body := mustJSON(t, changePasswordRequest{CurrentPassword: "correcthorse", NewPassword: "newpassword1"})
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
		var res struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || res.Token == "" {
			t.Fatalf("no new token in response: %v (body: %s)", err, rec.Body.String())
		}

		if got := doJSON(t, authed(s, oldToken, s.handleMe), http.MethodGet, "/auth/me", ""); got.Code != http.StatusUnauthorized {
			t.Fatalf("old token still works after password change: got %d, want %d", got.Code, http.StatusUnauthorized)
		}
		if got := doJSON(t, authed(s, res.Token, s.handleMe), http.MethodGet, "/auth/me", ""); got.Code != http.StatusOK {
			t.Fatalf("new token from the response doesn't work: got %d, want %d", got.Code, http.StatusOK)
		}
	})
}

func TestHandleLogoutAll(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "logoutall@example.com", "correcthorse")
	token := tokenFor(t, s, client)

	if rec := doJSON(t, authed(s, token, s.handleMe), http.MethodGet, "/auth/me", ""); rec.Code != http.StatusOK {
		t.Fatalf("token should work before logout-all: got %d", rec.Code)
	}

	rec := doJSON(t, authed(s, token, s.handleLogoutAll), http.MethodPost, "/me/logout-all", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("logout-all: got %d, want %d", rec.Code, http.StatusOK)
	}

	if rec := doJSON(t, authed(s, token, s.handleMe), http.MethodGet, "/auth/me", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token used to call logout-all should itself be revoked: got %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func repeatByte(s string, n int) string {
	out := make([]byte, 0, n)
	for len(out) < n {
		out = append(out, s...)
	}
	return string(out[:n])
}
