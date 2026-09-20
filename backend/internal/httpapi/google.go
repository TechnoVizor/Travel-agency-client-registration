package httpapi

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type googleRequest struct {
	Code string `json:"code"`
}

// errGoogleEmailTaken: the Google email belongs to an account that is already
// linked to a different Google account.
var errGoogleEmailTaken = errors.New("email linked to a different google account")

// handleGoogleLogin turns the authorization code from Google's popup flow into
// our own session. The code is redeemed at Google's token endpoint (that is
// what needs the client secret) for an ID token, which is verified like any
// other; then the client already linked to that Google account signs in, a
// matching password account gets linked, or a new one is created, and the
// answer is exactly a password login's.
func (s *Server) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if s.google == nil || s.googleCode == nil {
		writeError(w, http.StatusServiceUnavailable, "google sign-in is not configured")
		return
	}
	var req googleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Code) == "" {
		writeError(w, http.StatusUnprocessableEntity, "missing google authorization code")
		return
	}

	// Google's rule for the popup flow: the code is redeemed with the origin of
	// the page that opened the popup as redirect_uri. The browser sets Origin on
	// this POST and a page on another site cannot forge it; a wrong value only
	// makes Google refuse the exchange.
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = s.siteURL
	}
	idToken, err := s.googleCode.Exchange(r.Context(), req.Code, origin)
	if writeGoogleError(w, err) {
		return
	}
	claims, err := s.google.Verify(r.Context(), idToken)
	if writeGoogleError(w, err) {
		return
	}

	client, created, err := s.resolveGoogleClient(claims)
	if errors.Is(err, errGoogleEmailTaken) {
		writeError(w, http.StatusConflict, "this email is linked to a different Google account")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not sign in")
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	s.issueAndRespond(w, status, client)
}

// writeGoogleError answers for a failed code exchange or token verification and
// reports whether err was one. Google being unreachable, or refusing us because
// our own client id, secret or redirect_uri is off, is logged for the operator
// (the message carries Google's error code, never a secret) and shown to the
// caller as a plain 502.
func writeGoogleError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, auth.ErrEmailUnverified):
		writeError(w, http.StatusForbidden, "your google email is not verified")
	case errors.Is(err, auth.ErrGoogleUnavailable):
		log.Printf("google sign-in: %v", err)
		writeError(w, http.StatusBadGateway, "could not reach google, please try again")
	default:
		writeError(w, http.StatusUnauthorized, "google sign-in failed")
	}
	return true
}

// resolveGoogleClient finds, links or creates the client for a verified Google
// identity, in that order: by google_sub, then by email, then a new account.
// The loop covers a concurrent request winning the race between our lookup and
// our write (a unique violation, or a link that already happened): resolve
// again from the top.
func (s *Server) resolveGoogleClient(c auth.GoogleClaims) (models.Client, bool, error) {
	email := strings.ToLower(strings.TrimSpace(c.Email))
	for range 3 {
		var client models.Client
		err := s.db.Preload("Preferences").Where("google_sub = ?", c.Sub).First(&client).Error
		if err == nil {
			return client, false, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return models.Client{}, false, err
		}

		err = s.db.Where("email = ?", email).First(&client).Error
		switch {
		case err == nil && client.GoogleSub != nil:
			return models.Client{}, false, errGoogleEmailTaken
		case err == nil:
			linked, lerr := s.linkGoogle(client.ID, c.Sub)
			if lerr != nil {
				if isUniqueViolation(lerr) {
					continue
				}
				return models.Client{}, false, lerr
			}
			if !linked {
				continue
			}
			err = s.db.Preload("Preferences").First(&client, client.ID).Error
			return client, false, err
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return models.Client{}, false, err
		}

		hash, err := auth.HashPassword(randomToken())
		if err != nil {
			return models.Client{}, false, err
		}
		sub := c.Sub
		client = models.Client{
			FullName:     googleDisplayName(c.Name, email),
			Email:        email,
			PasswordHash: hash,
			Travelers:    2,
			GoogleSub:    &sub,
		}
		err = s.db.Create(&client).Error
		if err == nil {
			return client, true, nil
		}
		if !isUniqueViolation(err) {
			return models.Client{}, false, err
		}
	}
	return models.Client{}, false, errors.New("google sign-in kept racing another request")
}

// linkGoogle attaches sub to an existing password account and disables its
// password: the account gets a hash of a random token nobody knows, and
// token_version is bumped so every earlier session dies. Registration does not
// verify email, so leaving the old password usable would let whoever
// pre-registered someone else's email keep access after that person signs in
// with Google. It reports false when the account was linked in the meantime.
func (s *Server) linkGoogle(id uint, sub string) (bool, error) {
	hash, err := auth.HashPassword(randomToken())
	if err != nil {
		return false, err
	}
	res := s.db.Model(&models.Client{}).
		Where("id = ? AND google_sub IS NULL", id).
		Updates(map[string]any{
			"google_sub":    sub,
			"password_hash": hash,
			"token_version": gorm.Expr("token_version + 1"),
		})
	return res.RowsAffected == 1, res.Error
}

var nameJunkRe = regexp.MustCompile(`[^\p{L} .'-]+`)

// googleDisplayName turns Google's display name into something that satisfies
// the rule registration enforces on FullName (letters, spaces, . ' -) instead
// of rejecting a Google user whose name has a digit or an emoji. It falls back
// to the email's local part, then to "Traveler".
func googleDisplayName(name, email string) string {
	if n := cleanName(name); n != "" {
		return n
	}
	local, _, _ := strings.Cut(email, "@")
	if n := cleanName(local); n != "" {
		return n
	}
	return "Traveler"
}

// cleanName drops disallowed characters, collapses spaces and cuts to the
// column size. It returns "" when no letter is left.
func cleanName(s string) string {
	s = strings.Join(strings.Fields(nameJunkRe.ReplaceAllString(s, "")), " ")
	if !strings.ContainsFunc(s, unicode.IsLetter) {
		return ""
	}
	if r := []rune(s); len(r) > nameMaxLength {
		s = strings.TrimSpace(string(r[:nameMaxLength]))
	}
	return s
}
