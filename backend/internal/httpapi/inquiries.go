package httpapi

import (
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
)

type inquiryRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
	TourID  *uint  `json:"tourId"`
	// Website is a honeypot: a field real visitors never see or fill in
	// (hidden off-screen in the form), but that spam bots which auto-fill
	// every input tend to populate. Any value here marks the submission as
	// spam.
	Website string `json:"website"`
	// TurnstileToken is the Cloudflare Turnstile token from the form's widget.
	TurnstileToken string `json:"turnstileToken"`
}

// urlLikeRe catches the "check out my site http://..." link-drop pattern
// common in contact-form spam.
var urlLikeRe = regexp.MustCompile(`(?i)https?://|www\.[a-z0-9-]+\.[a-z]{2,}`)

const (
	inquiryMessageMin = 10
	inquiryMessageMax = 2000
	inquiryCooldown   = 60 * time.Second
)

// perIPLimiter throttles inquiry submissions per client IP. A single map
// guarded by a mutex is enough at this scale; entries are swept on access
// so the map can't grow without bound over a long-running process.
type perIPLimiter struct {
	mu   sync.Mutex
	last map[string]time.Time
}

var inquiryIPLimiter = &perIPLimiter{last: make(map[string]time.Time)}

func (l *perIPLimiter) allow(key string, cooldown time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	for k, t := range l.last {
		if now.Sub(t) > 10*time.Minute {
			delete(l.last, k)
		}
	}

	if t, ok := l.last[key]; ok && now.Sub(t) < cooldown {
		return false
	}
	l.last[key] = now
	return true
}

// looksLikeSpam applies a few cheap heuristics on top of the honeypot check:
// a link dropped in the name field, or a message that's mostly link-spam.
func looksLikeSpam(name, message string) bool {
	if urlLikeRe.MatchString(name) {
		return true
	}
	return len(urlLikeRe.FindAllString(message, 3)) >= 3
}

func (s *Server) handleCreateInquiry(w http.ResponseWriter, r *http.Request) {
	var req inquiryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	// Message allows normal punctuation, so it can't be locked to a small
	// character set the way Name is. Stripping just angle brackets is enough
	// to make it impossible to store a tag, without touching anything a real
	// message would use. The frontend does the same, but that pass is
	// trivially bypassed by calling this endpoint directly, so it has to be
	// repeated here.
	req.Message = strings.NewReplacer("<", "", ">", "").Replace(strings.TrimSpace(req.Message))

	// Bots fill in every field, including ones hidden from real users.
	// Pretend the message went through rather than tipping them off.
	if strings.TrimSpace(req.Website) != "" {
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
		return
	}
	// After the honeypot on purpose: a bot that filled it is told it worked
	// without costing a Siteverify call.
	if !s.humanCheck(w, r, req.TurnstileToken) {
		return
	}

	if req.Name == "" || len(req.Name) > nameMaxLength || !isValidName(req.Name) {
		writeError(w, http.StatusUnprocessableEntity, "enter a name using letters only, up to 160 characters")
		return
	}
	if !isValidEmail(req.Email) {
		writeError(w, http.StatusUnprocessableEntity, "enter a valid email address")
		return
	}
	if len(req.Message) < inquiryMessageMin || len(req.Message) > inquiryMessageMax {
		writeError(w, http.StatusUnprocessableEntity, "message must be between 10 and 2000 characters")
		return
	}
	if looksLikeSpam(req.Name, req.Message) {
		writeError(w, http.StatusUnprocessableEntity, "message looks like spam — remove links and try again")
		return
	}

	if !inquiryIPLimiter.allow(r.RemoteAddr, inquiryCooldown) {
		writeError(w, http.StatusTooManyRequests, "please wait a moment before sending another message")
		return
	}

	var recent models.Inquiry
	if err := s.db.Where("email = ?", req.Email).
		Order("created_at DESC").
		First(&recent).Error; err == nil && time.Since(recent.CreatedAt) < inquiryCooldown {
		writeError(w, http.StatusTooManyRequests, "please wait a moment before sending another message")
		return
	}

	inquiry := models.Inquiry{
		Name:    req.Name,
		Email:   req.Email,
		Message: req.Message,
		TourID:  req.TourID,
	}
	if err := s.db.Create(&inquiry).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not save your message")
		return
	}
	writeJSON(w, http.StatusCreated, inquiry)
}
