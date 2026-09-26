// Package viator wraps the Viator Partner API v2.0
// (https://docs.viator.com/partner-api/). Shared by internal/httpapi (the
// live /cities/:city/experiences proxy) and internal/database (the tour
// catalog sync) - same reason auth/langdetect/config are their own
// packages: more than one layer needs this client.
//
// Two calls are chained to search: /destinations resolves a city name to
// Viator's internal destinationId (the full list is the same ~3k-row
// payload for everyone, cached a day), then /products/search runs against
// that id (cached a few hours - prices/availability move). Product detail
// (/products/{code}) is fetched separately, uncached, only by the catalog
// sync. Field names are confirmed against live sandbox responses this
// session, not guessed from docs prose.
package viator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/technovizor/travel-agency/internal/cache"
)

const (
	timeout         = 20 * time.Second
	destinationsTTL = 24 * time.Hour
	productsTTL     = 6 * time.Hour
	acceptVersion   = "application/json;version=2.0"
	defaultPageSize = 12
)

// Destination is one entry from GET /destinations.
type Destination struct {
	DestinationID int    `json:"destinationId"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Center        struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"center"`
}

// Experience is the trimmed shape /cities/:city/experiences returns, and
// also what the catalog sync picks its tours from - /products/search
// already carries real USD pricing, rating and duration, so there's no
// need for the sync to re-derive them from anywhere else.
type Experience struct {
	ProductCode string  `json:"productCode"`
	Title       string  `json:"title"`
	PhotoURL    string  `json:"photoUrl,omitempty"`
	Rating      float64 `json:"rating,omitempty"`
	ReviewCount int     `json:"reviewCount,omitempty"`
	PriceLabel  string  `json:"priceLabel,omitempty"`
	// PriceCents is PriceLabel's underlying value, in USD cents - the sync
	// needs the number, the live proxy only ever shows the label.
	PriceCents  int    `json:"-"`
	DurationMin int    `json:"durationMinutes,omitempty"`
	BookingURL  string `json:"bookingUrl,omitempty"`
	Provider    string `json:"provider"`
}

// ItineraryStop is one entry of ProductDetail.Itinerary.
type ItineraryStop struct{ Title, Text string }

// ProductDetail is the mapped, UI-shaped result of GET /products/{code} -
// used by the tour-catalog sync for the long-form content /products/search
// doesn't carry (full gallery, description, itinerary, inclusions/
// exclusions). Title, price, rating, duration and the booking link all come
// from the Experience the sync already has from search, not from here.
type ProductDetail struct {
	Description string
	Gallery     []string
	Included    []string
	Excluded    []string
	Itinerary   []ItineraryStop
}

// destinationsCacheKey is the sole key of destinationsCache - the
// /destinations payload is the same ~3k-row list for every caller, so it's
// cached as one entry rather than per-city.
const destinationsCacheKey = "all"

// Client is a Viator Partner API client. Safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	destinationsCache *cache.TTLCache[string, []Destination]
	productsCache     *cache.TTLCache[int, []Experience]
}

// NewClient builds a Client. apiKey may be empty - Available() reports
// false and callers should degrade gracefully (503) rather than call
// through with no key.
func NewClient(apiKey, baseURL string) *Client {
	return &Client{
		apiKey:            apiKey,
		baseURL:           strings.TrimRight(baseURL, "/"),
		httpClient:        &http.Client{Timeout: timeout},
		destinationsCache: cache.New[string, []Destination](destinationsTTL),
		productsCache:     cache.New[int, []Experience](productsTTL),
	}
}

func (c *Client) Available() bool { return c != nil && c.apiKey != "" }

// IsProduction reports whether the client talks to Viator's live Partner API
// rather than the sandbox (api.sandbox.viator.com), whose products, prices and
// booking links are test data.
func (c *Client) IsProduction() bool {
	return c != nil && strings.Contains(c.baseURL, "//api.viator.com")
}

func (c *Client) newRequest(ctx context.Context, method, path string, body []byte) (*http.Request, error) {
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
	req.Header.Set("Accept", acceptVersion)
	req.Header.Set("Accept-Language", "en-US")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// ResolveDestination maps a city name to Viator's destinationId. Matches a
// CITY-typed entry first (Viator's list also carries countries/regions
// under overlapping names), falling back to any case-insensitive match.
func (c *Client) ResolveDestination(ctx context.Context, city string) (Destination, error) {
	dests, err := c.loadDestinations(ctx)
	if err != nil {
		return Destination{}, err
	}
	target := strings.ToLower(strings.TrimSpace(city))
	var fallback *Destination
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
	return Destination{}, fmt.Errorf("no viator destination found for %q", city)
}

func (c *Client) loadDestinations(ctx context.Context) ([]Destination, error) {
	return c.destinationsCache.GetOrLoad(destinationsCacheKey, func() ([]Destination, error) {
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
			Destinations []Destination `json:"destinations"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			return nil, err
		}
		return body.Destinations, nil
	})
}

// SearchExperiences lists real, bookable excursions for a destination, in
// Viator's default relevance order - what the live /cities/:city/experiences
// proxy shows. Cached: this is called on every page view of that endpoint.
func (c *Client) SearchExperiences(ctx context.Context, dest Destination) ([]Experience, error) {
	return c.productsCache.GetOrLoad(dest.DestinationID, func() ([]Experience, error) {
		return c.searchProducts(ctx, dest.DestinationID, defaultPageSize, nil)
	})
}

// TopRatedExperiences returns a destination's top `count` products by
// traveller rating - what the catalog sync picks tours from. Uncached: the
// sync calls this at most once per city per boot.
func (c *Client) TopRatedExperiences(ctx context.Context, dest Destination, count int) ([]Experience, error) {
	sorting := map[string]any{"sort": "TRAVELER_RATING", "order": "DESCENDING"}
	return c.searchProducts(ctx, dest.DestinationID, count, sorting)
}

func (c *Client) searchProducts(ctx context.Context, destinationID, count int, sorting map[string]any) ([]Experience, error) {
	filtering := map[string]any{
		"filtering": map[string]any{
			"destination": fmt.Sprintf("%d", destinationID),
		},
		"pagination": map[string]any{
			"start": 1,
			"count": count,
		},
		"currency": "USD",
	}
	if sorting != nil {
		filtering["sorting"] = sorting
	}
	reqBody, _ := json.Marshal(filtering)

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

	out := make([]Experience, 0, len(body.Products))
	for _, p := range body.Products {
		photo := ""
		if len(p.Images) > 0 && len(p.Images[0].Variants) > 0 {
			photo = largestVariant(p.Images[0].Variants)
		}
		priceLabel := ""
		if p.Pricing.Summary.FromPrice > 0 {
			priceLabel = fmt.Sprintf("from $%.0f", p.Pricing.Summary.FromPrice)
		}
		out = append(out, Experience{
			ProductCode: p.ProductCode,
			Title:       p.Title,
			PhotoURL:    photo,
			Rating:      p.Reviews.CombinedAverageRating,
			ReviewCount: p.Reviews.TotalReviews,
			PriceLabel:  priceLabel,
			PriceCents:  int(p.Pricing.Summary.FromPrice * 100),
			DurationMin: p.Duration.FixedDurationInMinutes,
			BookingURL:  p.ProductURL,
			Provider:    "viator",
		})
	}
	return out, nil
}

// ProductDetail fetches the full product page: gallery, description,
// itinerary, inclusions/exclusions - none of which SearchExperiences
// returns. No caching: callers (the catalog sync) fetch each product code
// at most once per boot.
func (c *Client) ProductDetail(ctx context.Context, productCode string) (ProductDetail, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/products/"+productCode, nil)
	if err != nil {
		return ProductDetail{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ProductDetail{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ProductDetail{}, fmt.Errorf("viator products/%s http %d", productCode, resp.StatusCode)
	}

	var body struct {
		Description string `json:"description"`
		Images      []struct {
			Variants []struct {
				URL   string `json:"url"`
				Width int    `json:"width"`
			} `json:"variants"`
		} `json:"images"`
		Inclusions []struct {
			Category         string `json:"category"`
			Type             string `json:"type"`
			OtherDescription string `json:"otherDescription"`
		} `json:"inclusions"`
		Exclusions []struct {
			Category         string `json:"category"`
			Type             string `json:"type"`
			OtherDescription string `json:"otherDescription"`
		} `json:"exclusions"`
		Itinerary struct {
			ItineraryItems []struct {
				Description string `json:"description"`
			} `json:"itineraryItems"`
		} `json:"itinerary"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return ProductDetail{}, err
	}

	gallery := make([]string, 0, len(body.Images))
	for _, img := range body.Images {
		if len(img.Variants) > 0 {
			gallery = append(gallery, largestVariant(img.Variants))
		}
	}

	label := func(category, typ, other string) string {
		if other != "" {
			return other
		}
		if typ != "" {
			return typ
		}
		return category
	}
	// Viator lists one entry per attraction (e.g. six separate
	// ENTRANCE_FEES rows for six different sights), which collapses to the
	// same label under ours - dedupe so the UI doesn't repeat a line 6x.
	dedupeLabels := func(labels []string) []string {
		seen := make(map[string]bool, len(labels))
		out := make([]string, 0, len(labels))
		for _, l := range labels {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
		return out
	}
	included := make([]string, 0, len(body.Inclusions))
	for _, inc := range body.Inclusions {
		if l := label(inc.Category, inc.Type, inc.OtherDescription); l != "" {
			included = append(included, l)
		}
	}
	included = dedupeLabels(included)
	excluded := make([]string, 0, len(body.Exclusions))
	for _, exc := range body.Exclusions {
		if l := label(exc.Category, exc.Type, exc.OtherDescription); l != "" {
			excluded = append(excluded, l)
		}
	}
	excluded = dedupeLabels(excluded)

	itinerary := make([]ItineraryStop, 0, len(body.Itinerary.ItineraryItems))
	for i, item := range body.Itinerary.ItineraryItems {
		if item.Description == "" {
			continue
		}
		itinerary = append(itinerary, ItineraryStop{
			Title: fmt.Sprintf("Stop %d", i+1),
			Text:  item.Description,
		})
	}

	return ProductDetail{
		Description: body.Description,
		Gallery:     gallery,
		Included:    included,
		Excluded:    excluded,
		Itinerary:   itinerary,
	}, nil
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
