package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/datatypes"
)

// SupportedLocales is the set the API will serve. Add a code here once its
// translations exist in the DB.
var SupportedLocales = []string{"en", "ru", "lv"}

const defaultLocale = "en"

// resolveLocale picks the response locale: explicit ?locale wins, then the
// first Accept-Language primary subtag, then "en". Unknown codes fall back.
func resolveLocale(r *http.Request) string {
	if l := r.URL.Query().Get("locale"); l != "" && slices.Contains(SupportedLocales, l) {
		return l
	}
	if al := r.Header.Get("Accept-Language"); al != "" {
		first := strings.TrimSpace(strings.Split(al, ",")[0])
		tag := strings.SplitN(first, "-", 2)[0]
		if slices.Contains(SupportedLocales, tag) {
			return tag
		}
	}
	return defaultLocale
}

// mergedFields returns the requested locale's fields from a
// { "<locale>": { ... } } blob, layered over the "en" defaults per key.
func mergedFields(tx datatypes.JSON, locale string) map[string]any {
	if len(tx) == 0 {
		return nil
	}
	var all map[string]map[string]any
	if err := json.Unmarshal(tx, &all); err != nil {
		return nil
	}
	out := make(map[string]any, len(all[defaultLocale]))
	for k, v := range all[defaultLocale] {
		out[k] = v
	}
	if locale != defaultLocale {
		for k, v := range all[locale] {
			out[k] = v
		}
	}
	return out
}

// localized marshals a model to a map and overlays the flattened
// translation fields, so the response keeps the model's JSON shape with
// localised text merged in.
func localized(model any, tx datatypes.JSON, locale string) map[string]any {
	b, _ := json.Marshal(model)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	for k, v := range mergedFields(tx, locale) {
		m[k] = v
	}
	return m
}

// withLocalizedTour marshals an item that embeds a Tour under its "tour"
// JSON key (WishlistItem, TripHistoryEntry) and replaces that nested object
// with its localized() form, so the embedded tour's title/country/... come
// from Translations instead of the (now-removed) fallback columns.
func withLocalizedTour(item any, tour models.Tour, locale string) map[string]any {
	b, _ := json.Marshal(item)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	m["tour"] = localized(tour, tour.Translations, locale)
	return m
}
