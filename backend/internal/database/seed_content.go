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
