package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// Wikipedia's REST summary endpoint is free and keyless, same shape of
// integration as MyMemory in translate.go. City summaries are effectively
// static content, so responses are cached in-process instead of hitting
// Wikipedia on every page load (the destinations grid re-requests the same
// handful of cities constantly).
const (
	wikiTimeout  = 8 * time.Second
	wikiCacheTTL = 24 * time.Hour
	wikiEndpoint = "https://en.wikipedia.org/api/rest_v1/page/summary/"
)

type citySummary struct {
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	Extract      string `json:"extract"`
	ThumbnailURL string `json:"thumbnailUrl,omitempty"`
	WikipediaURL string `json:"wikipediaUrl,omitempty"`
}

type wikiCacheEntry struct {
	summary   citySummary
	expiresAt time.Time
}

type wikiSummaryCache struct {
	mu    sync.Mutex
	items map[string]wikiCacheEntry
}

func (c *wikiSummaryCache) get(key string) (citySummary, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.expiresAt) {
		return citySummary{}, false
	}
	return e.summary, true
}

func (c *wikiSummaryCache) set(key string, s citySummary) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = wikiCacheEntry{summary: s, expiresAt: time.Now().Add(wikiCacheTTL)}
}

var wikiCache = &wikiSummaryCache{items: make(map[string]wikiCacheEntry)}

// handleCitySummary returns a short Wikipedia summary for a city name, used
// to enrich the destinations grid with real-world context. Public, no auth:
// it only ever surfaces public encyclopedia content.
func (s *Server) handleCitySummary(w http.ResponseWriter, r *http.Request) {
	city := strings.TrimSpace(chi.URLParam(r, "city"))
	if city == "" {
		writeError(w, http.StatusBadRequest, "missing city")
		return
	}

	key := strings.ToLower(city)
	if cached, ok := wikiCache.get(key); ok {
		writeJSON(w, http.StatusOK, cached)
		return
	}

	summary, err := fetchWikipediaSummary(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not load city summary")
		return
	}
	wikiCache.set(key, summary)
	writeJSON(w, http.StatusOK, summary)
}

func fetchWikipediaSummary(ctx context.Context, title string) (citySummary, error) {
	ctx, cancel := context.WithTimeout(ctx, wikiTimeout)
	defer cancel()

	// Wikipedia's canonical title form uses underscores for spaces; the REST
	// endpoint redirects most of the time without this, but matching the
	// convention avoids relying on that.
	slug := strings.ReplaceAll(title, " ", "_")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wikiEndpoint+url.PathEscape(slug), nil)
	if err != nil {
		return citySummary{}, err
	}
	// Wikimedia throttles or rejects requests with no identifying User-Agent.
	req.Header.Set("User-Agent", "Farhaven/1.0 (https://farhaven.example; hello@farhaven.example)")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return citySummary{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return citySummary{}, fmt.Errorf("wikipedia http %d", resp.StatusCode)
	}

	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Extract     string `json:"extract"`
		Thumbnail   struct {
			Source string `json:"source"`
		} `json:"thumbnail"`
		ContentUrls struct {
			Desktop struct {
				Page string `json:"page"`
			} `json:"desktop"`
		} `json:"content_urls"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return citySummary{}, err
	}

	return citySummary{
		Title:        body.Title,
		Description:  body.Description,
		Extract:      body.Extract,
		ThumbnailURL: body.Thumbnail.Source,
		WikipediaURL: body.ContentUrls.Desktop.Page,
	}, nil
}
