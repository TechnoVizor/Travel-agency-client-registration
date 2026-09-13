package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
)

type createBookingRequest struct {
	TourID    uint   `json:"tourId"`
	Travelers int    `json:"travelers"`
	StartDate string `json:"startDate"`
}

// #21 audit note: booking creation has no rate limit, unlike the
// unauthenticated /inquiries and /newsletter forms - deliberately. Every
// caller here already cleared registration's own IP cooldown to get an
// account, a booking spends nothing (no payment taken), only ever writes
// rows the spammer's own account owns (trivial for staff to spot and
// bulk-cancel from the admin panel), and the exact-resubmit case a cooldown
// would mostly catch is already a 409 via the client+tour+date unique
// index (TestHandleCreateBooking_Duplicate). A per-client cooldown here
// would also throttle the legitimate "book two different trips in the same
// session" case. Revisit if abuse is actually observed.
const (
	bookingTravelersMin = 1
	bookingTravelersMax = 12
	bookingDateLayout   = "2006-01-02"
)

// bookingPriceInto converts a serialized booking's own priceCents (the
// party's total) and its nested tour's priceCents (the per-person rate)
// into the caller's requested currency, same conversion as every other
// catalog response.
func bookingPriceInto(m map[string]any, code string, rate float64) {
	priceInto(m, code, rate)
	nestedTourPriceInto(m, code, rate)
}

// handleCreateBooking reserves a spot on a tour for the authenticated client.
// No payment is taken here - staff confirm or cancel the reservation from
// the admin panel (matches the tour page's "not charged yet" copy).
func (s *Server) handleCreateBooking(w http.ResponseWriter, r *http.Request) {
	clientID, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var req createBookingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	var tour models.Tour
	if err := s.db.Select("id", "price_cents").First(&tour, req.TourID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "tour not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load tour")
		return
	}

	if req.Travelers < bookingTravelersMin || req.Travelers > bookingTravelersMax {
		writeError(w, http.StatusUnprocessableEntity, "travelers must be between 1 and 12")
		return
	}

	start, err := time.Parse(bookingDateLayout, req.StartDate)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "startDate must be a valid date (YYYY-MM-DD)")
		return
	}
	if start.Format(bookingDateLayout) < time.Now().Format(bookingDateLayout) {
		writeError(w, http.StatusUnprocessableEntity, "startDate can't be in the past")
		return
	}

	booking := models.Booking{
		ClientID:   clientID,
		TourID:     tour.ID,
		Travelers:  req.Travelers,
		StartDate:  req.StartDate,
		PriceCents: tour.PriceCents * req.Travelers,
	}
	if err := s.db.Create(&booking).Error; err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "you already have a booking for this tour on this date")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not save your booking")
		return
	}

	if err := s.db.Preload("Tour").First(&booking, booking.ID).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load booking")
		return
	}
	m := withLocalizedTour(booking, booking.Tour, resolveLocale(r))
	code, rate := s.currencyOf(r)
	bookingPriceInto(m, code, rate)
	writeJSON(w, http.StatusCreated, m)
}

// handleListBookings returns the authenticated client's reservations,
// soonest start date first.
func (s *Server) handleListBookings(w http.ResponseWriter, r *http.Request) {
	id, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var bookings []models.Booking
	if err := s.db.Preload("Tour").Where("client_id = ?", id).Order("start_date ASC").Find(&bookings).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load bookings")
		return
	}
	locale := resolveLocale(r)
	code, rate := s.currencyOf(r)
	out := make([]map[string]any, len(bookings))
	for i, b := range bookings {
		out[i] = withLocalizedTour(b, b.Tour, locale)
		bookingPriceInto(out[i], code, rate)
	}
	writeJSON(w, http.StatusOK, out)
}

// handleCancelBooking lets a client call off their own reservation. It's a
// status change to "cancelled", not a row delete: staff still see it in the
// admin panel. Cancelling an already-cancelled booking 409s; cancelling a
// trip whose start date has passed 422s.
func (s *Server) handleCancelBooking(w http.ResponseWriter, r *http.Request) {
	clientID, ok := clientIDFrom(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	bookingID, err := strconv.ParseUint(chi.URLParam(r, "bookingID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	var booking models.Booking
	if err := s.db.Where("id = ? AND client_id = ?", bookingID, clientID).First(&booking).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "booking not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load booking")
		return
	}

	if booking.Status == "cancelled" {
		writeError(w, http.StatusConflict, "booking is already cancelled")
		return
	}
	if booking.StartDate < time.Now().Format(bookingDateLayout) {
		writeError(w, http.StatusUnprocessableEntity, "this trip has already started")
		return
	}

	if err := s.db.Model(&booking).Update("status", "cancelled").Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel your booking")
		return
	}

	if err := s.db.Preload("Tour").First(&booking, booking.ID).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load booking")
		return
	}
	m := withLocalizedTour(booking, booking.Tour, resolveLocale(r))
	code, rate := s.currencyOf(r)
	bookingPriceInto(m, code, rate)
	writeJSON(w, http.StatusOK, m)
}
