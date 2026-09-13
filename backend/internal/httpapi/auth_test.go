package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestHandleRegister(t *testing.T) {
	s, _ := newTestServer(t)

	cases := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", `{"fullName":"Jamie Doe","email":"jamie1@example.com","password":"correcthorse","travelers":2,"preferences":[]}`, http.StatusCreated},
		{"invalid email", `{"fullName":"Jamie Doe","email":"not-an-email","password":"correcthorse","travelers":2,"preferences":[]}`, http.StatusUnprocessableEntity},
		{"short password", `{"fullName":"Jamie Doe","email":"jamie2@example.com","password":"short","travelers":2,"preferences":[]}`, http.StatusUnprocessableEntity},
		{"password over 72 bytes", fmt.Sprintf(`{"fullName":"Jamie Doe","email":"jamie3@example.com","password":"%s","travelers":2,"preferences":[]}`, repeatByte("a", 73)), http.StatusUnprocessableEntity},
		{"name with digits", `{"fullName":"Jamie123","email":"jamie4@example.com","password":"correcthorse","travelers":2,"preferences":[]}`, http.StatusUnprocessableEntity},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doJSON(t, s.handleRegister, http.MethodPost, "/auth/register", c.body)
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
		body := `{"fullName":"Jamie Doe","email":"dupe@example.com","password":"correcthorse","travelers":2,"preferences":[]}`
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
		body       string
		wantStatus int
	}{
		{"correct credentials", `{"email":"login@example.com","password":"correcthorse"}`, http.StatusOK},
		{"correct credentials, different email case", `{"email":"LOGIN@example.com","password":"correcthorse"}`, http.StatusOK},
		{"wrong password", `{"email":"login@example.com","password":"wrong-password"}`, http.StatusUnauthorized},
		{"unknown email", `{"email":"nobody@example.com","password":"correcthorse"}`, http.StatusUnauthorized},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doJSON(t, s.handleLogin, http.MethodPost, "/auth/login", c.body)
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
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password",
			`{"currentPassword":"not-it","newPassword":"newpassword1"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("password too long", func(t *testing.T) {
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password",
			fmt.Sprintf(`{"currentPassword":"correcthorse","newPassword":"%s"}`, repeatByte("a", 73)))
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}
	})

	t.Run("success rotates the token", func(t *testing.T) {
		rec := doJSON(t, authed(s, oldToken, s.handleChangePassword), http.MethodPut, "/me/password",
			`{"currentPassword":"correcthorse","newPassword":"newpassword1"}`)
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
