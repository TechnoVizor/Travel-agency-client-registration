package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
	"github.com/technovizor/travel-agency/internal/pdf"
	"gorm.io/gorm"
)

// handleTourPostcard renders the one-page branded trip postcard (task #36):
// tour photo, a warm note, before-you-go reminders, and a QR back to the
// tour page. Served as an attachment so the button is just a link.
func (s *Server) handleTourPostcard(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	var tour models.Tour
	if err := s.db.Where("slug = ?", slug).First(&tour).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load tour")
		return
	}

	m := localized(tour, tour.Translations, resolveLocale(r))
	site := s.siteURL
	if site == "" {
		site = "https://farhaven.example"
	}

	var gallery []string
	_ = json.Unmarshal(tour.Gallery, &gallery)
	if len(gallery) == 0 && tour.PhotoURL != "" {
		gallery = []string{tour.PhotoURL}
	}

	body, err := pdf.Render(r.Context(), pdf.Postcard{
		Title:     asString(m["title"]),
		Country:   asString(m["country"]),
		Days:      tour.DurationDays,
		PhotoURLs: gallery,
		TourURL:   fmt.Sprintf("%s/tours/%s", site, slug),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not render postcard")
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", "farhaven-"+slug+".pdf"))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write(body)
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}
