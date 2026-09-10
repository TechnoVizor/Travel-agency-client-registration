package httpapi

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/langdetect"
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
	// Popularity has no dedicated counter; review count is the closest signal
	// already in the schema (every tour is seeded with reviews, so it's
	// always populated, unlike bookings which start empty).
	"popular": "COALESCE(review_count, 0) DESC, rating DESC",
}

func (s *Server) handleListTours(w http.ResponseWriter, r *http.Request) {
	locale := resolveLocale(r)
	var tours []models.Tour
	q := s.db.Model(&models.Tour{})
	if r.URL.Query().Get("featured") == "true" {
		q = q.Where("featured = ?", true)
	}

	sort := r.URL.Query().Get("sort")
	if sort == "popular" {
		q = q.Joins("LEFT JOIN (SELECT tour_id, COUNT(*) AS review_count FROM reviews GROUP BY tour_id) rc ON rc.tour_id = tours.id").
			Select("tours.*, rc.review_count")
	}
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
	// Newest first, so a review a traveller just posted is the first one they
	// see rather than being buried behind the seeded persona reviews.
	if err := s.db.Where("tour_id = ?", tour.ID).Order("created_at DESC, id DESC").Find(&reviews).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	writeJSON(w, http.StatusOK, reviews)
}

type createReviewRequest struct {
	Rating float64 `json:"rating"`
	Text   string  `json:"text"`
}

const (
	reviewTextMin = 10
	reviewTextMax = 2000
)

// handleCreateTourReview stores one review for the authenticated client,
// then recomputes the tour's headline rating. One review per (tour, client),
// enforced by idx_review_client_tour.
func (s *Server) handleCreateTourReview(w http.ResponseWriter, r *http.Request) {
	clientID, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	slug := chi.URLParam(r, "slug")
	var tour models.Tour
	if err := s.db.Select("id").Where("slug = ?", slug).First(&tour).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load tour")
		return
	}

	var req createReviewRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 0.5 .. 5.0 in half-star steps.
	steps := req.Rating * 2
	if req.Rating < 0.5 || req.Rating > 5 || steps != math.Trunc(steps) {
		writeError(w, http.StatusUnprocessableEntity, "rating must be between 0.5 and 5 in half-star steps")
		return
	}

	// Match the inquiry form: strip angle brackets so no tag can be stored,
	// without touching anything a real review would contain.
	text := strings.NewReplacer("<", "", ">", "").Replace(strings.TrimSpace(req.Text))
	if len(text) < reviewTextMin || len(text) > reviewTextMax {
		writeError(w, http.StatusUnprocessableEntity, "review must be between 10 and 2000 characters")
		return
	}

	var client models.Client
	if err := s.db.Select("full_name").First(&client, clientID).Error; err != nil {
		writeError(w, http.StatusUnauthorized, "client not found")
		return
	}

	cid := clientID
	review := models.Review{
		TourID:     tour.ID,
		ClientID:   &cid,
		AuthorName: client.FullName,
		Rating:     req.Rating,
		Date:       time.Now().Format("Jan 2006"),
		Text:       text,
		Lang:       langdetect.Code(text),
	}
	if err := s.db.Create(&review).Error; err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "you've already reviewed this trip")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not save your review")
		return
	}

	// Keep the tour's headline rating in step with its reviews.
	var avg float64
	if err := s.db.Model(&models.Review{}).
		Where("tour_id = ?", tour.ID).
		Select("COALESCE(ROUND(AVG(rating), 2), 0)").Scan(&avg).Error; err == nil {
		s.db.Model(&models.Tour{}).Where("id = ?", tour.ID).Update("rating", avg)
	}

	writeJSON(w, http.StatusCreated, review)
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
