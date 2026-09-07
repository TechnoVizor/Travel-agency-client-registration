package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
)

// Viator Partner API v2.0 (https://docs.viator.com/partner-api/). Real
// third-party excursions, sold through Viator, distinct from Farhaven's own
// tours: this only ever surfaces search results and a bookingUrl that sends
// the traveller to Viator to actually book.
//
// Two calls are chained per request: /destinations resolves a city name to
// Viator's internal destinationId (that list is the same ~3k-row payload
// for everyone, so it's cached for a day), then /products/search runs
// against that id (cached for a few hours - prices/availability move).
// Exact response field names are best-effort from the published docs and
// should be checked against a live sandbox response on first real call.
const (
	viatorTimeout           = 10 * time.Second
	viatorDestinationsTTL   = 24 * time.Hour
	viatorProductsTTL       = 6 * time.Hour
	viatorAcceptVersion     = "application/json;version=2.0"
	viatorDefaultPageSize   = 12
)

type viatorDestination struct {
	DestinationID int    `json:"destinationId"`
	Name          string `json:"name"`
	Type          string `json:"type"`
}

type viatorExperience struct {
	ProductCode string  `json:"productCode"`
	Title       string  `json:"title"`
	PhotoURL    string  `json:"photoUrl,omitempty"`
	Rating      float64 `json:"rating,omitempty"`
	ReviewCount int     `json:"reviewCount,omitempty"`
	PriceLabel  string  `json:"priceLabel,omitempty"`
	DurationMin int     `json:"durationMinutes,omitempty"`
	BookingURL  string  `json:"bookingUrl,omitempty"`
	Provider    string  `json:"provider"`
}

type viatorClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	mu           sync.Mutex
	destinations []viatorDestination
	destExpires  time.Time

	productsMu    sync.Mutex
	productsCache map[int]viatorProductsCacheEntry
}

type viatorProductsCacheEntry struct {
	experiences []viatorExperience
	expiresAt   time.Time
}

func newViatorClient(apiKey, baseURL string) *viatorClient {
	return &viatorClient{
		apiKey:        apiKey,
		baseURL:       strings.TrimRight(baseURL, "/"),
		httpClient:    &http.Client{Timeout: viatorTimeout},
		productsCache: make(map[int]viatorProductsCacheEntry),
	}
}

func (c *viatorClient) available() bool { return c != nil && c.apiKey != "" }

func (c *viatorClient) newRequest(ctx context.Context, method, path string, body []byte) (*http.Request, error) {
	var reader *bytes.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	} else {
		reader = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("exp-api-key", c.apiKey)
	req.Header.Set("Accept", viatorAcceptVersion)
	req.Header.Set("Accept-Language", "en-US")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// resolveDestination maps a city name to Viator's destinationId. Matches a
// CITY-typed entry first (Viator's list also carries countries/regions
// under overlapping names), falling back to any case-insensitive match.
func (c *viatorClient) resolveDestination(ctx context.Context, city string) (viatorDestination, error) {
	dests, err := c.loadDestinations(ctx)
	if err != nil {
		return viatorDestination{}, err
	}
	target := strings.ToLower(strings.TrimSpace(city))
	var fallback *viatorDestination
	for i := range dests {
		if strings.ToLower(dests[i].Name) != target {
			continue
		}
		if strings.EqualFold(dests[i].Type, "CITY") {
			return dests[i], nil
		}
		if fallback == nil {
			fallback = &dests[i]
		}
	}
	if fallback != nil {
		return *fallback, nil
	}
	return viatorDestination{}, fmt.Errorf("no viator destination found for %q", city)
}

func (c *viatorClient) loadDestinations(ctx context.Context) ([]viatorDestination, error) {
	c.mu.Lock()
	if len(c.destinations) > 0 && time.Now().Before(c.destExpires) {
		defer c.mu.Unlock()
		return c.destinations, nil
	}
	c.mu.Unlock()

	req, err := c.newRequest(ctx, http.MethodGet, "/destinations", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("viator destinations http %d", resp.StatusCode)
	}

	var body struct {
		Destinations []viatorDestination `json:"destinations"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.destinations = body.Destinations
	c.destExpires = time.Now().Add(viatorDestinationsTTL)
	c.mu.Unlock()
	return body.Destinations, nil
}

func (c *viatorClient) searchExperiences(ctx context.Context, dest viatorDestination) ([]viatorExperience, error) {
	c.productsMu.Lock()
	if entry, ok := c.productsCache[dest.DestinationID]; ok && time.Now().Before(entry.expiresAt) {
		c.productsMu.Unlock()
		return entry.experiences, nil
	}
	c.productsMu.Unlock()

	reqBody, _ := json.Marshal(map[string]any{
		"filtering": map[string]any{
			"destination": fmt.Sprintf("%d", dest.DestinationID),
		},
		"pagination": map[string]any{
			"start": 1,
			"count": viatorDefaultPageSize,
		},
		"currency": "USD",
	})

	req, err := c.newRequest(ctx, http.MethodPost, "/products/search", reqBody)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("viator products/search http %d", resp.StatusCode)
	}

	var body struct {
		Products []struct {
			ProductCode string `json:"productCode"`
			Title       string `json:"title"`
			ProductURL  string `json:"productUrl"`
			Images      []struct {
				Variants []struct {
					URL   string `json:"url"`
					Width int    `json:"width"`
				} `json:"variants"`
			} `json:"images"`
			Reviews struct {
				CombinedAverageRating float64 `json:"combinedAverageRating"`
				TotalReviews          int     `json:"totalReviews"`
			} `json:"reviews"`
			Pricing struct {
				Summary struct {
					FromPrice float64 `json:"fromPrice"`
				} `json:"summary"`
				Currency string `json:"currency"`
			} `json:"pricing"`
			Duration struct {
				FixedDurationInMinutes int `json:"fixedDurationInMinutes"`
			} `json:"duration"`
		} `json:"products"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	out := make([]viatorExperience, 0, len(body.Products))
	for _, p := range body.Products {
		photo := ""
		if len(p.Images) > 0 && len(p.Images[0].Variants) > 0 {
			photo = largestVariant(p.Images[0].Variants)
		}
		priceLabel := ""
		if p.Pricing.Summary.FromPrice > 0 {
			priceLabel = fmt.Sprintf("from $%.0f", p.Pricing.Summary.FromPrice)
		}
		out = append(out, viatorExperience{
			ProductCode: p.ProductCode,
			Title:       p.Title,
			PhotoURL:    photo,
			Rating:      p.Reviews.CombinedAverageRating,
			ReviewCount: p.Reviews.TotalReviews,
			PriceLabel:  priceLabel,
			DurationMin: p.Duration.FixedDurationInMinutes,
			BookingURL:  p.ProductURL,
			Provider:    "viator",
		})
	}

	c.productsMu.Lock()
	c.productsCache[dest.DestinationID] = viatorProductsCacheEntry{
		experiences: out,
		expiresAt:   time.Now().Add(viatorProductsTTL),
	}
	c.productsMu.Unlock()
	return out, nil
}

func largestVariant(variants []struct {
	URL   string `json:"url"`
	Width int    `json:"width"`
}) string {
	best := variants[0]
	for _, v := range variants[1:] {
		if v.Width > best.Width {
			best = v
		}
	}
	return best.URL
}

// handleCityExperiences returns real, bookable Viator excursions for a
// city. 503 until VIATOR_API_KEY is configured.
func (s *Server) handleCityExperiences(w http.ResponseWriter, r *http.Request) {
	if !s.viator.available() {
		writeError(w, http.StatusServiceUnavailable, "excursions integration not configured")
		return
	}

	city := strings.TrimSpace(chi.URLParam(r, "city"))
	if city == "" {
		writeError(w, http.StatusBadRequest, "missing city")
		return
	}

	dest, err := s.viator.resolveDestination(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusNotFound, "no excursions found for this city")
		return
	}

	experiences, err := s.viator.searchExperiences(r.Context(), dest)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not load excursions")
		return
	}
	writeJSON(w, http.StatusOK, experiences)
}
