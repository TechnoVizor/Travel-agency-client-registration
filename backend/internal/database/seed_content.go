package database

import (
	"encoding/json"

	"gorm.io/datatypes"
)

// en wraps a locale-less field map as the { "en": {...} } translations blob.
func en(fields map[string]any) datatypes.JSON {
	b, _ := json.Marshal(map[string]any{"en": fields})
	return datatypes.JSON(b)
}

// tr wraps a per-locale set of field maps as the translations blob, e.g.
// tr(map[string]map[string]any{"en": {...}, "ru": {...}, "lv": {...}}).
// A locale missing here just falls back to "en" per field at read time
// (see mergedFields in httpapi/i18n.go).
func tr(byLocale map[string]map[string]any) datatypes.JSON {
	b, _ := json.Marshal(byLocale)
	return datatypes.JSON(b)
}

func jsonArr(v any) datatypes.JSON {
	b, _ := json.Marshal(v)
	return datatypes.JSON(b)
}

func f(v float64) *float64 { return &v }

// stop is one itinerary entry (day-by-day for hand-typed content, or one
// Viator itinerary item for synced tours).
type stop struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}
