package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

// tourSortOrders maps a ?sort value to its ORDER BY clause. Values not
// listed here (including an absent/unknown param) keep the default
// featured-first ordering; the switch is what keeps the query safe from
// injection, since only these literals ever reach Order().
var tourSortOrders = map[string]string{
	"price_asc":  "price_cents ASC",
	"price_desc": "price_cents DESC",
	"rating":     "rating DESC",
	// tours.review_count/rating are Viator's own synced counters (see
	// models.Tour). Qualified with the table name because handleListTours
	// used to LEFT JOIN a local-review subquery aliasing the same column
	// name here, which made a bare "review_count" ambiguous to Postgres.
	"popular": "tours.review_count DESC, tours.rating DESC",
}

func (s *Server) handleListTours(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var tours []models.Tour
	q := s.db.Model(&models.Tour{})
	if r.URL.Query().Get("featured") == "true" {
		q = q.Where("featured = ?", true)
	}

	sort := r.URL.Query().Get("sort")
	if order, ok := tourSortOrders[sort]; ok {
		q = q.Order(order)
	} else {
		q = q.Order("featured DESC, rating DESC")
	}

	if err := q.Find(&tours).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load tours")
		return
	}
	code, rate := s.currencyOf(r)
	out := make([]map[string]any, len(tours))
	for i, t := range tours {
		out[i] = localized(t, t.Translations, locale)
		priceInto(out[i], code, rate)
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
	m := localized(tour, tour.Translations, resolveLocale(r))
	code, rate := s.currencyOf(r)
	priceInto(m, code, rate)
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleListExperiences(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var experiences []models.Experience
	if err := s.db.Order("is_new DESC, id ASC").Find(&experiences).Error; err != nil {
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
