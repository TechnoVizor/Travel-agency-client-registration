package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func isValidEmail(value string) bool {
	return emailRe.MatchString(value)
}

// A person's name: letters in any script, spaces, and the handful of marks
// real names use (hyphen, apostrophe, period for initials). No digits, no
// markup — matches the same rule enforced client-side.
var nameRe = regexp.MustCompile(`^[\p{L} .'-]+$`)

func isValidName(value string) bool {
	return nameRe.MatchString(value)
}

// nameMaxLength matches the `size:160` column on both Client.FullName and
// Inquiry.Name.
const nameMaxLength = 160

func randomToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// clientRateLimitKey namespaces a perIPLimiter key by client id, so the same
// limiter type doubles as a per-account cooldown on an authenticated route
// (#21 audit) instead of only its original per-IP use (login/register,
// inquiries, newsletter).
func clientRateLimitKey(id uint) string {
	return fmt.Sprintf("client:%d", id)
}

// isUniqueViolation reports whether err looks like a Postgres unique-constraint
// failure (SQLSTATE 23505), without importing the pq/pgx error types.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "23505") ||
		strings.Contains(msg, "duplicate key value") ||
		strings.Contains(msg, "unique constraint")
}
