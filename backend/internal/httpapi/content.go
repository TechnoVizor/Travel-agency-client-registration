package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/models"
)

// handleLocales lists the locale codes the API can serve.
func (s *Server) handleLocales(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"locales": SupportedLocales,
		"default": defaultLocale,
	})
}

// handleMessages returns the ContentBlock tree for one locale as a nested
// { namespace: { key: value } } object, ready to hand to next-intl.
// Missing locale keys fall back to "en".
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	locale := chi.URLParam(r, "locale")
	if !slices.Contains(SupportedLocales, locale) {
		locale = defaultLocale
	}

	var blocks []models.ContentBlock
	if err := s.db.Order("namespace, key").Find(&blocks).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "could not load messages")
		return
	}

	tree := map[string]map[string]any{}
	for _, b := range blocks {
		var perLocale map[string]json.RawMessage
		if err := json.Unmarshal(b.Value, &perLocale); err != nil {
			continue
		}
		raw, ok := perLocale[locale]
		if !ok {
			raw, ok = perLocale[defaultLocale]
		}
		if !ok {
			continue
		}
		var val any
		if err := json.Unmarshal(raw, &val); err != nil {
			continue
		}
		if tree[b.Namespace] == nil {
			tree[b.Namespace] = map[string]any{}
		}
		tree[b.Namespace][b.Key] = val
	}

	w.Header().Set("Cache-Control", "public, max-age=300")
	writeJSON(w, http.StatusOK, tree)
}
