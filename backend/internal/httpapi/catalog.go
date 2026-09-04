package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

func (s *Server) handleListTours(w http.ResponseWriter, r *http.Request) {
	var tours []models.Tour
	q := s.db.Order("featured DESC, rating DESC")
	if r.URL.Query().Get("featured") == "true" {
		q = q.Where("featured = ?", true)
	}
	if err := q.Find(&tours).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tours")
		return
	}
	writeJSON(w, http.StatusOK, tours)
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
	writeJSON(w, http.StatusOK, tour)
}

func (s *Server) handleListExperiences(w http.ResponseWriter, _ *http.Request) {
	var experiences []models.Experience
	if err := s.db.Order("is_new DESC, title ASC").Find(&experiences).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load experiences")
		return
	}
	writeJSON(w, http.StatusOK, experiences)
}

func (s *Server) handleListJournal(w http.ResponseWriter, _ *http.Request) {
	var posts []models.JournalPost
	if err := s.db.Order("id ASC").Find(&posts).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load journal")
		return
	}
	writeJSON(w, http.StatusOK, posts)
}
