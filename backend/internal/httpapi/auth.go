package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

var allowedPreferences = map[string]bool{
	"beach": true, "mountain": true, "city": true,
	"culture": true, "safari": true, "wellness": true,
}

type registerRequest struct {
	FullName    string   `json:"fullName"`
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	Travelers   int      `json:"travelers"`
	Preferences []string `json:"preferences"`
	// TurnstileToken is the Cloudflare Turnstile token from the form's widget.
	TurnstileToken string `json:"turnstileToken"`
}

type authResponse struct {
	Token  string        `json:"token"`
	Client models.Client `json:"client"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !s.humanCheck(w, r, req.TurnstileToken) {
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.FullName == "" || len(req.FullName) > nameMaxLength || !isValidName(req.FullName) {
		writeError(w, http.StatusUnprocessableEntity, "enter a full name using letters only, up to 160 characters")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusUnprocessableEntity, "enter a valid email address")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 72 {
		writeError(w, http.StatusUnprocessableEntity, "use a password between 8 and 72 characters")
		return
	}
	if req.Travelers < 1 || req.Travelers > 12 {
		req.Travelers = 2
	}

	prefs := make([]models.Preference, 0, len(req.Preferences))
	for _, key := range req.Preferences {
		if allowedPreferences[key] {
			prefs = append(prefs, models.Preference{Key: key})
		}
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	client := models.Client{
		FullName:     req.FullName,
		Email:        req.Email,
		PasswordHash: hash,
		Travelers:    req.Travelers,
		Preferences:  prefs,
	}

	if err := s.db.Create(&client).Error; err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "an account with that email already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create account")
		return
	}

	s.issueAndRespond(w, http.StatusCreated, client)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// dummyPasswordHash exists only so a login against a nonexistent email can
// still run a bcrypt compare, burning roughly the same CPU time as a real
// wrong-password attempt. Without it, "no such user" returns measurably
// faster than "wrong password", letting an attacker enumerate registered
// emails by response time alone.
var dummyPasswordHash, _ = auth.HashPassword(randomToken())

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var client models.Client
	err := s.db.Preload("Preferences").Where("email = ?", req.Email).First(&client).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		auth.CheckPassword(dummyPasswordHash, req.Password)
		writeError(w, http.StatusUnauthorized, "incorrect email or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not sign in")
		return
	}
	if !auth.CheckPassword(client.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "incorrect email or password")
		return
	}

	s.issueAndRespond(w, http.StatusOK, client)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var client models.Client
	if err := s.db.Preload("Preferences").First(&client, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "client not found")
		return
	}
	writeJSON(w, http.StatusOK, client)
}

func (s *Server) issueAndRespond(w http.ResponseWriter, status int, client models.Client) {
	token, err := s.tokens.Issue(client.ID, client.TokenVersion)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	client.PasswordHash = ""
	writeJSON(w, status, authResponse{Token: token, Client: client})
}
