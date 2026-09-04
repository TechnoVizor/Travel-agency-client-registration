package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

func randomToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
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
