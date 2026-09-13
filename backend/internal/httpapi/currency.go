package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/technovizor/travel-agency/internal/currency"
	"github.com/technovizor/travel-agency/internal/models"
)

// currencyOf reads ?currency= and returns the ISO code plus its "1 USD ="
// rate. Absent or unknown -> USD at rate 1, so a bad param quietly shows
// original prices rather than 400-ing a catalog page.
func (s *Server) currencyOf(r *http.Request) (code string, rate float64) {
	code = strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("currency")))
	if code == "" || code == "USD" {
		return "USD", 1
	}
	if rt, ok := currency.Rate(s.db, code); ok {
		return code, rt
	}
	return "USD", 1
}

// priceInto rewrites a serialized catalog row's priceCents into `code` and
// tags it with a "currency" field, in place. No-op for USD. priceCents comes
// off json.Unmarshal as float64 (see localized()).
func priceInto(m map[string]any, code string, rate float64) {
	if code == "USD" {
		return
	}
	if cents, ok := m["priceCents"].(float64); ok {
		m["priceCents"] = currency.ConvertAt(int(cents), rate)
	}
	m["currency"] = code
}

// nestedTourPriceInto converts the priceCents of a response's embedded
// "tour" object (WishlistItem, TripHistoryEntry, Booking all shape it this
// way via withLocalizedTour) into `code`. No-op if there's no such key.
func nestedTourPriceInto(m map[string]any, code string, rate float64) {
	if tour, ok := m["tour"].(map[string]any); ok {
		priceInto(tour, code, rate)
	}
}

// handleExchangeRates returns the USD-based rate table (task #12). The
// currency switcher (#31) reads it; response conversion (#13) uses the same
// rows server-side.
func (s *Server) handleExchangeRates(w http.ResponseWriter, _ *http.Request) {
	var rows []models.ExchangeRate
	if err := s.db.Order("code ASC").Find(&rows).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load exchange rates")
		return
	}

	rates := make(map[string]float64, len(rows))
	var updatedAt time.Time
	for _, row := range rows {
		rates[row.Code] = row.Rate
		if row.UpdatedAt.After(updatedAt) {
			updatedAt = row.UpdatedAt
		}
	}

	out := map[string]any{"base": "USD", "rates": rates}
	if !updatedAt.IsZero() {
		out["updatedAt"] = updatedAt.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}
