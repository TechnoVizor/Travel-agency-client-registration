package config

import "testing"

// TestResolveJWTSecret covers bug #5 from the Sep 2026 audit: JWT_SECRET
// silently falling back to a known constant in a non-local deployment,
// making every issued token forgeable. Outside "development" that must now
// refuse to start rather than warn-and-continue.
func TestResolveJWTSecret(t *testing.T) {
	cases := []struct {
		name      string
		secretEnv string
		appEnv    string
		wantFatal bool
		wantValue string
	}{
		{"unset, development -> dev fallback", "", "development", false, devJWTSecret},
		{"known dev value, development -> dev fallback", devJWTSecret, "development", false, devJWTSecret},
		{"real secret, development -> real secret", "s3cret", "development", false, "s3cret"},
		{"real secret, production -> real secret", "s3cret", "production", false, "s3cret"},
		{"unset, production -> fatal", "", "production", true, ""},
		{"known dev value, production -> fatal", devJWTSecret, "production", true, ""},
		{"unset, any non-development -> fatal", "", "staging", true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			secret, fatal := resolveJWTSecret(c.secretEnv, c.appEnv)
			if fatal != c.wantFatal {
				t.Fatalf("fatal = %v, want %v", fatal, c.wantFatal)
			}
			if !fatal && secret != c.wantValue {
				t.Errorf("secret = %q, want %q", secret, c.wantValue)
			}
		})
	}
}
