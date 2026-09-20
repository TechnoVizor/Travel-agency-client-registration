// Package turnstile verifies Cloudflare Turnstile tokens, the anti-bot check on
// the site's public forms.
package turnstile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// VerifyURL is Cloudflare's Siteverify endpoint.
const VerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

var (
	// ErrRejected: Cloudflare says the token is missing, invalid, expired or
	// already used. The visitor has to solve the check again.
	ErrRejected = errors.New("captcha rejected")
	// ErrUnavailable: the check could not be completed - Cloudflare is
	// unreachable or failing, or our own secret is wrong. Not the visitor's
	// fault, so callers let the request through and log it.
	ErrUnavailable = errors.New("captcha service unavailable")
)

// Verifier checks tokens against Siteverify with one widget's secret key.
type Verifier struct {
	secret string
	url    string
	http   *http.Client
}

// New builds a Verifier. verifyURL is VerifyURL in production and a test
// server's URL in tests.
func New(secret, verifyURL string) *Verifier {
	return &Verifier{secret: secret, url: verifyURL, http: &http.Client{Timeout: 5 * time.Second}}
}

// Verify reports whether token, produced by the widget in the visitor's
// browser, is valid: nil for yes, ErrRejected for no, ErrUnavailable when the
// question could not be answered. remoteIP is optional extra signal for
// Cloudflare. A token is single-use and lives five minutes.
func (v *Verifier) Verify(ctx context.Context, token, remoteIP string) error {
	if token == "" {
		return ErrRejected // no round trip for an obviously missing token
	}
	form := url.Values{"secret": {v.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.url, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := v.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 500 {
		return fmt.Errorf("%w: siteverify status %d", ErrUnavailable, res.StatusCode)
	}

	var body struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body); err != nil {
		return fmt.Errorf("%w: unreadable siteverify answer: %v", ErrUnavailable, err)
	}
	if body.Success {
		return nil
	}
	for _, code := range body.ErrorCodes {
		switch code {
		case "missing-input-secret", "invalid-input-secret", "bad-request", "internal-error":
			// Our configuration or Cloudflare itself, not the token.
			return fmt.Errorf("%w: siteverify error %q", ErrUnavailable, code)
		}
	}
	return fmt.Errorf("%w: %s", ErrRejected, strings.Join(body.ErrorCodes, ","))
}
