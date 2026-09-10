// Package currency keeps a small USD-based exchange-rate table fresh from
// the ECB reference feed (via frankfurter.app, no key) and converts money
// between currencies. Every priceCents in the catalog is USD; one row per
// quote currency holds "1 USD = Rate <code>".
//
// Task #12 (table + conversion). Wiring the conversion into API responses
// is #13.
package currency

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	base        = "USD"
	feedURL     = "https://api.frankfurter.app/latest?base=USD"
	httpTimeout = 10 * time.Second
)

// Refresh pulls the latest USD rates and upserts them. On a fetch or parse
// error it returns the error and leaves the existing rows untouched, so a
// flaky feed never blanks the table.
func Refresh(ctx context.Context, db *gorm.DB) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: httpTimeout}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("exchange feed: http %d", resp.StatusCode)
	}

	var body struct {
		Base  string             `json:"base"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	if body.Base != base || len(body.Rates) == 0 {
		return fmt.Errorf("exchange feed: unexpected payload (base=%q, %d rates)", body.Base, len(body.Rates))
	}

	rows := make([]models.ExchangeRate, 0, len(body.Rates)+1)
	rows = append(rows, models.ExchangeRate{Code: base, Rate: 1})
	for code, rate := range body.Rates {
		if rate > 0 {
			rows = append(rows, models.ExchangeRate{Code: code, Rate: rate})
		}
	}

	return db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "code"}},
		DoUpdates: clause.AssignmentColumns([]string{"rate", "updated_at"}),
	}).Create(&rows).Error
}

// Rate returns "1 USD = <rate> code". USD (and "") is always 1. ok is false
// when the currency isn't in the table.
func Rate(db *gorm.DB, code string) (rate float64, ok bool) {
	if code == "" || code == base {
		return 1, true
	}
	var r models.ExchangeRate
	if err := db.Where("code = ?", code).First(&r).Error; err != nil {
		return 0, false
	}
	return r.Rate, true
}

// Convert turns a USD cents amount into the minor units of `to`, rounded to
// the nearest unit. Unknown currency -> error.
//
// Minor units are treated as 1/100 on both sides; a zero-decimal currency
// like JPY comes back over-scaled by 100 and is the caller's to format
// (#13).
func Convert(db *gorm.DB, usdCents int, to string) (int, error) {
	rate, ok := Rate(db, to)
	if !ok {
		return 0, fmt.Errorf("unknown currency %q", to)
	}
	return ConvertAt(usdCents, rate), nil
}

// ConvertAt is the pure arithmetic half, split out so callers with a rate
// already in hand (one lookup per request) skip a second DB round trip, and
// so it's testable without a database.
func ConvertAt(usdCents int, rate float64) int {
	return int(math.Round(float64(usdCents) * rate))
}
