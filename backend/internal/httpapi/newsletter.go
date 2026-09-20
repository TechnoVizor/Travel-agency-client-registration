package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
)

type newsletterRequest struct {
	Email string `json:"email"`
	// Website is a honeypot, same pattern as the contact form: real visitors
	// never see or fill this field, but form-scraping bots fill in every
	// input, marking the submission as spam.
	Website string `json:"website"`
	// TurnstileToken is the Cloudflare Turnstile token from the form's widget.
	TurnstileToken string `json:"turnstileToken"`
}

const newsletterCooldown = 60 * time.Second

var newsletterIPLimiter = &perIPLimiter{last: make(map[string]time.Time)}

func (s *Server) handleCreateNewsletterSubscriber(w http.ResponseWriter, r *http.Request) {
	var req newsletterRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	// Bots fill in every field, including ones hidden from real users.
	// Pretend the signup went through rather than tipping them off.
	if strings.TrimSpace(req.Website) != "" {
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}
	// After the honeypot on purpose, see handleCreateInquiry.
	if !s.humanCheck(w, r, req.TurnstileToken) {
		return
	}

	if !isValidEmail(req.Email) {
		writeError(w, http.StatusUnprocessableEntity, "enter a valid email address")
		return
	}

	if !newsletterIPLimiter.allow(r.RemoteAddr, newsletterCooldown) {
		writeError(w, http.StatusTooManyRequests, "please wait a moment before trying again")
		return
	}

	sub := models.NewsletterSubscriber{Email: req.Email}
	if err := s.db.Create(&sub).Error; err != nil {
		// A repeat signup from the same address hits the unique index -
		// treat it the same as a fresh one instead of leaking whether the
		// address is already subscribed.
		if isUniqueViolation(err) {
			writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
			return
		}
		writeError(w, http.StatusInternalServerError, "could not save your subscription")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}
