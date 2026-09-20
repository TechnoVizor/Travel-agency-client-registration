package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GoogleTokenURL is Google's OAuth 2.0 token endpoint.
const GoogleTokenURL = "https://oauth2.googleapis.com/token"

// GoogleCodeExchanger trades the one-time authorization code that the Google
// Identity Services popup flow hands to the browser for the user's ID token,
// which GoogleVerifier then checks. It needs the OAuth client secret, so it
// only ever runs on the server.
type GoogleCodeExchanger struct {
	clientID     string
	clientSecret string
	tokenURL     string
	http         *http.Client
}

// NewGoogleCodeExchanger builds an exchanger for codes issued to clientID.
// tokenURL is GoogleTokenURL in production and a test server's URL in tests.
func NewGoogleCodeExchanger(clientID, clientSecret, tokenURL string) *GoogleCodeExchanger {
	return &GoogleCodeExchanger{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     tokenURL,
		http:         &http.Client{Timeout: 10 * time.Second},
	}
}

// Exchange redeems code and returns the ID token from Google's response.
// redirectURI must be the origin of the page that opened the popup: Google's
// rule for ux_mode "popup". A rejected code (expired, already used) is
// ErrInvalidGoogleToken; anything else that goes wrong (Google down, a wrong
// client secret, a redirect_uri mismatch) is ErrGoogleUnavailable with Google's
// own error code in the message, since none of it is the caller's fault.
func (e *GoogleCodeExchanger) Exchange(ctx context.Context, code, redirectURI string) (string, error) {
	form := url.Values{
		"code":          {code},
		"client_id":     {e.clientID},
		"client_secret": {e.clientSecret},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrGoogleUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := e.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrGoogleUnavailable, err)
	}
	defer res.Body.Close()

	var body struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body)

	switch {
	case res.StatusCode == http.StatusOK && body.IDToken != "":
		return body.IDToken, nil
	case body.Error == "invalid_grant":
		return "", ErrInvalidGoogleToken
	default:
		return "", fmt.Errorf("%w: token endpoint status %d, error %q", ErrGoogleUnavailable, res.StatusCode, body.Error)
	}
}
