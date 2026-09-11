package httpapi

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// handleCityExperiences returns real, bookable Viator excursions for a
// city. 503 until VIATOR_API_KEY is configured. See internal/viator for the
// client itself (shared with the tour-catalog sync in internal/database).
func (s *Server) handleCityExperiences(w http.ResponseWriter, r *http.Request) {
	if !s.viator.Available() {
		writeError(w, http.StatusServiceUnavailable, "excursions integration not configured")
		return
	}

	city := strings.TrimSpace(chi.URLParam(r, "city"))
	if city == "" {
		writeError(w, http.StatusBadRequest, "missing city")
		return
	}

	dest, err := s.viator.ResolveDestination(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusNotFound, "no excursions found for this city")
		return
	}

	experiences, err := s.viator.SearchExperiences(r.Context(), dest)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not load excursions")
		return
	}
	writeJSON(w, http.StatusOK, experiences)
}
