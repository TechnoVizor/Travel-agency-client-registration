package httpapi

import (
	"errors"
	"log"
	"net"
	"net/http"

	"github.com/technovizor/travel-agency/internal/turnstile"
)

// humanCheck runs the Cloudflare Turnstile check for a public form's request and
// reports whether the request may go on; when it returns false it has already
// answered. With no TURNSTILE_SECRET_KEY configured the check is off.
//
// A rejected token is a 422: the visitor solves the check again. When the check
// itself cannot be completed (Cloudflare unreachable or failing, or our own
// secret wrong) the request is let through and the operator is told in the log:
// locking every sign-up and contact message out over someone else's outage, or
// our own typo, costs more than the few bots that slip through meanwhile.
func (s *Server) humanCheck(w http.ResponseWriter, r *http.Request, token string) bool {
	if s.turnstile == nil {
		return true
	}
	err := s.turnstile.Verify(r.Context(), token, clientIP(r))
	switch {
	case err == nil:
		return true
	case errors.Is(err, turnstile.ErrUnavailable):
		log.Printf("turnstile: %v (request let through)", err)
		return true
	default:
		writeError(w, http.StatusUnprocessableEntity, "captcha check failed, please try again")
		return false
	}
}

// clientIP is the address the request came from. chi's RealIP has already put
// the client into RemoteAddr, usually as a bare IP, otherwise as host:port.
func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
