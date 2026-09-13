package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// upsertRate seeds (or updates) an exchange rate row - the same
// insert-or-update-by-code pattern currency.Refresh itself uses in
// production. Plain Create would collide: these tests run against the dev
// database's live "exchange_rates" table (rolled back after, see
// newTestServer), which already has real rows from the api container's own
// background refresh job.
func upsertRate(t *testing.T, db *gorm.DB, code string, rate float64) {
	t.Helper()
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"rate"}),
	}).Create(&models.ExchangeRate{Code: code, Rate: rate}).Error
	if err != nil {
		t.Fatalf("seed exchange rate %s: %v", code, err)
	}
}

func TestPriceInto(t *testing.T) {
	cases := []struct {
		name         string
		code         string
		rate         float64
		wantCents    any
		wantCurrency any
	}{
		{"USD is a no-op", "USD", 1, float64(1000), nil},
		{"non-USD rewrites cents and tags currency", "EUR", 0.9, 900, "EUR"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := map[string]any{"priceCents": float64(1000)}
			priceInto(m, c.code, c.rate)
			if m["priceCents"] != c.wantCents {
				t.Fatalf("priceCents: got %v (%T), want %v (%T)", m["priceCents"], m["priceCents"], c.wantCents, c.wantCents)
			}
			if m["currency"] != c.wantCurrency {
				t.Fatalf("currency: got %v, want %v", m["currency"], c.wantCurrency)
			}
		})
	}
}

func TestCurrencyOf(t *testing.T) {
	s, tx := newTestServer(t)
	upsertRate(t, tx, "EUR", 0.9)

	cases := []struct {
		name     string
		query    string
		wantCode string
		wantRate float64
	}{
		{"no param defaults to USD", "", "USD", 1},
		{"explicit USD", "?currency=USD", "USD", 1},
		{"known code, case-insensitive", "?currency=eur", "EUR", 0.9},
		{"unknown code falls back to USD", "?currency=ZZZ", "USD", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tours"+c.query, nil)
			code, rate := s.currencyOf(req)
			if code != c.wantCode || rate != c.wantRate {
				t.Fatalf("got (%s, %v), want (%s, %v)", code, rate, c.wantCode, c.wantRate)
			}
		})
	}
}

func TestHandleExchangeRates(t *testing.T) {
	s, tx := newTestServer(t)
	upsertRate(t, tx, "EUR", 0.9)
	upsertRate(t, tx, "GBP", 0.8)

	rec := doJSON(t, s.handleExchangeRates, http.MethodGet, "/exchange-rates", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusOK)
	}
	var out struct {
		Base  string             `json:"base"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Base != "USD" {
		t.Fatalf("base: got %q, want USD", out.Base)
	}
	if out.Rates["EUR"] != 0.9 || out.Rates["GBP"] != 0.8 {
		t.Fatalf("rates: got %v", out.Rates)
	}
}
