package httpapi

import (
	"context"
	"net/http"
	"strings"
)

type ctxKey string

const clientIDKey ctxKey = "clientID"

// requireAuth rejects requests without a valid bearer token and stashes the
// resolved client ID in the request context.
func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing bearer token")
			return
		}
		id, err := s.tokens.Parse(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		ctx := context.WithValue(r.Context(), clientIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func clientIDFrom(r *http.Request) (uint, bool) {
	id, ok := r.Context().Value(clientIDKey).(uint)
	return id, ok
}
