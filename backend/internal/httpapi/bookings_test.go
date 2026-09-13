package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func futureDate(days int) string { return time.Now().AddDate(0, 0, days).Format(bookingDateLayout) }

func TestHandleCreateBooking(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "booker@example.com", "correcthorse")
	tour := createTestTour(t, tx, "test-tour-create")
	token := tokenFor(t, s, client)
	future := futureDate(30)

	cases := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", fmt.Sprintf(`{"tourId":%d,"travelers":2,"startDate":"%s"}`, tour.ID, future), http.StatusCreated},
		{"unknown tour", fmt.Sprintf(`{"tourId":999999,"travelers":2,"startDate":"%s"}`, future), http.StatusNotFound},
		{"too many travelers", fmt.Sprintf(`{"tourId":%d,"travelers":13,"startDate":"%s"}`, tour.ID, futureDate(31)), http.StatusUnprocessableEntity},
		{"zero travelers", fmt.Sprintf(`{"tourId":%d,"travelers":0,"startDate":"%s"}`, tour.ID, futureDate(32)), http.StatusUnprocessableEntity},
		{"bad date format", fmt.Sprintf(`{"tourId":%d,"travelers":2,"startDate":"not-a-date"}`, tour.ID), http.StatusUnprocessableEntity},
		{"date in the past", fmt.Sprintf(`{"tourId":%d,"travelers":2,"startDate":"%s"}`, tour.ID, futureDate(-1)), http.StatusUnprocessableEntity},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings", c.body)
			if rec.Code != c.wantStatus {
				t.Fatalf("got %d, want %d (body: %s)", rec.Code, c.wantStatus, rec.Body.String())
			}
		})
	}
}

// TestHandleCreateBooking_PriceCalculation covers #10: the booking's total
// is the tour's per-person price times travelers, snapshotted onto the row
// rather than recomputed live - and every priceCents in the response
// (booking total and the nested tour's per-person rate) respects
// ?currency= the same as the catalog endpoints.
func TestHandleCreateBooking_PriceCalculation(t *testing.T) {
	s, tx := newTestServer(t)
	upsertRate(t, tx, "EUR", 0.5)
	client := createTestClient(t, tx, "pricer@example.com", "correcthorse")
	tour := createTestTour(t, tx, "test-tour-price") // PriceCents: 10000
	token := tokenFor(t, s, client)
	body := fmt.Sprintf(`{"tourId":%d,"travelers":3,"startDate":"%s"}`, tour.ID, futureDate(30))

	rec := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings?currency=EUR", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var got struct {
		PriceCents int `json:"priceCents"`
		Tour       struct {
			PriceCents int `json:"priceCents"`
		} `json:"tour"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if want := 15000; got.PriceCents != want { // 10000 * 3 * 0.5
		t.Fatalf("booking priceCents = %d, want %d", got.PriceCents, want)
	}
	if want := 5000; got.Tour.PriceCents != want { // 10000 * 0.5
		t.Fatalf("nested tour priceCents = %d, want %d", got.Tour.PriceCents, want)
	}
}

// TestHandleCreateBooking_Duplicate covers bug 6 from the Sep 2026 audit: a
// double-click or retried submit used to create N identical bookings.
func TestHandleCreateBooking_Duplicate(t *testing.T) {
	s, tx := newTestServer(t)
	client := createTestClient(t, tx, "dupebooker@example.com", "correcthorse")
	tour := createTestTour(t, tx, "test-tour-dupe")
	token := tokenFor(t, s, client)
	body := fmt.Sprintf(`{"tourId":%d,"travelers":1,"startDate":"%s"}`, tour.ID, futureDate(30))

	first := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("first booking: got %d, want %d (body: %s)", first.Code, http.StatusCreated, first.Body.String())
	}

	second := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings", body)
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate booking: got %d, want %d (body: %s)", second.Code, http.StatusConflict, second.Body.String())
	}
}

func TestHandleListBookings(t *testing.T) {
	s, tx := newTestServer(t)
	tour := createTestTour(t, tx, "test-tour-list")

	clientA := createTestClient(t, tx, "lista@example.com", "correcthorse")
	clientB := createTestClient(t, tx, "listb@example.com", "correcthorse")
	tokenA := tokenFor(t, s, clientA)
	tokenB := tokenFor(t, s, clientB)

	bodyA := fmt.Sprintf(`{"tourId":%d,"travelers":1,"startDate":"%s"}`, tour.ID, futureDate(10))
	if rec := doJSON(t, authed(s, tokenA, s.handleCreateBooking), http.MethodPost, "/me/bookings", bodyA); rec.Code != http.StatusCreated {
		t.Fatalf("seed booking for client A: got %d", rec.Code)
	}

	rec := doJSON(t, authed(s, tokenB, s.handleListBookings), http.MethodGet, "/me/bookings", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
	}
	var bookingsB []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &bookingsB); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(bookingsB) != 0 {
		t.Fatalf("client B sees %d bookings, want 0 - client A's booking leaked", len(bookingsB))
	}

	rec = doJSON(t, authed(s, tokenA, s.handleListBookings), http.MethodGet, "/me/bookings", "")
	var bookingsA []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &bookingsA); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(bookingsA) != 1 {
		t.Fatalf("client A sees %d bookings, want 1", len(bookingsA))
	}
}

// cancelBookingRouter is the one route under test that needs a real chi
// URL param (bookingID) - handleCancelBooking reads it via chi.URLParam,
// which only resolves inside an actual chi routing context.
func cancelBookingRouter(s *Server) http.Handler {
	r := chi.NewRouter()
	r.Use(s.requireAuth)
	r.Post("/bookings/{bookingID}/cancel", s.handleCancelBooking)
	return r
}

func TestHandleCancelBooking(t *testing.T) {
	s, tx := newTestServer(t)
	tour := createTestTour(t, tx, "test-tour-cancel")
	client := createTestClient(t, tx, "canceller@example.com", "correcthorse")
	other := createTestClient(t, tx, "notowner@example.com", "correcthorse")
	token := tokenFor(t, s, client)
	otherToken := tokenFor(t, s, other)
	router := cancelBookingRouter(s)

	postCancel := func(token string, bookingID uint) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/bookings/%d/cancel", bookingID), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	createBooking := func(startDate string) uint {
		body := fmt.Sprintf(`{"tourId":%d,"travelers":1,"startDate":"%s"}`, tour.ID, startDate)
		rec := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed booking: got %d (body: %s)", rec.Code, rec.Body.String())
		}
		var b struct {
			ID uint `json:"id"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
			t.Fatalf("decode seed booking: %v", err)
		}
		return b.ID
	}

	t.Run("owner can cancel", func(t *testing.T) {
		id := createBooking(futureDate(20))
		if rec := postCancel(token, id); rec.Code != http.StatusOK {
			t.Fatalf("got %d, want %d (body: %s)", rec.Code, http.StatusOK, rec.Body.String())
		}
	})

	t.Run("cancelling twice conflicts", func(t *testing.T) {
		id := createBooking(futureDate(21))
		postCancel(token, id)
		if rec := postCancel(token, id); rec.Code != http.StatusConflict {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusConflict)
		}
	})

	t.Run("another client can't cancel it", func(t *testing.T) {
		id := createBooking(futureDate(22))
		if rec := postCancel(otherToken, id); rec.Code != http.StatusNotFound {
			t.Fatalf("got %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("cancelling frees the slot for a rebooking", func(t *testing.T) {
		date := futureDate(23)
		id := createBooking(date)
		if rec := postCancel(token, id); rec.Code != http.StatusOK {
			t.Fatalf("cancel: got %d", rec.Code)
		}
		body := fmt.Sprintf(`{"tourId":%d,"travelers":1,"startDate":"%s"}`, tour.ID, date)
		rec := doJSON(t, authed(s, token, s.handleCreateBooking), http.MethodPost, "/me/bookings", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("rebooking after cancel: got %d, want %d (body: %s) - the partial unique index should exclude cancelled rows", rec.Code, http.StatusCreated, rec.Body.String())
		}
	})
}
