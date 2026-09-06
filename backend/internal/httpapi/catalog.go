package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

func (s *Server) handleListTours(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var tours []models.Tour
	q := s.db.Order("featured DESC, rating DESC")
	if r.URL.Query().Get("featured") == "true" {
		q = q.Where("featured = ?", true)
	}
	if err := q.Find(&tours).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tours")
		return
	}
	out := make([]map[string]any, len(tours))
	for i, t := range tours {
		out[i] = localized(t, t.Translations, locale)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetTour(w http.ResponseWriter, r *http.Request) {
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
	writeJSON(w, http.StatusOK, localized(tour, tour.Translations, resolveLocale(r)))
}

func (s *Server) handleListTourReviews(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	var tour models.Tour
	if err := s.db.Select("id").Where("slug = ?", slug).First(&tour).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	var reviews []models.Review
	if err := s.db.Where("tour_id = ?", tour.ID).Order("id ASC").Find(&reviews).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	writeJSON(w, http.StatusOK, reviews)
}

func (s *Server) handleListExperiences(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var experiences []models.Experience
	if err := s.db.Order("is_new DESC, title ASC").Find(&experiences).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load experiences")
		return
	}
	out := make([]map[string]any, len(experiences))
	for i, e := range experiences {
		out[i] = localized(e, e.Translations, locale)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListJournal(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var posts []models.JournalPost
	if err := s.db.Order("id ASC").Find(&posts).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load journal")
		return
	}
	out := make([]map[string]any, len(posts))
	for i, p := range posts {
		out[i] = localized(p, p.Translations, locale)
	}
	writeJSON(w, http.StatusOK, out)
}
