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

// StayAPI (https://stayapi.com) wraps live Booking.com search results.
// Replaces the Amadeus Self-Service integration, whose portal Amadeus shut
// down (self-service keys deactivated July 17 2026) - and, before that,
// Hotellook, which shut down entirely. Confirmed against StayAPI's public
// OpenAPI schema (api.stayapi.com/openapi.json) plus one live test call,
// not guessed from docs prose.
//
// Two calls chained per request, same shape as the Viator integration:
// /v1/booking/destinations/lookup resolves a city name to Booking.com's
// internal dest_id (cached indefinitely - a city's id never changes), then
// /v1/booking/search lists real hotels for it (cached a few hours). No
// checkin/checkout dates are sent, so "price" comes back null - this is a
// browsable roster, not a live quote; that's a separate feature once an
// actual date range exists somewhere in the booking flow.
const (
	stayAPITimeout    = 10 * time.Second
	stayAPIBaseURL    = "https://api.stayapi.com"
	stayAPIDestTTL    = 30 * 24 * time.Hour
	stayAPIHotelsTTL  = 6 * time.Hour
	stayAPIURLTTL     = 30 * 24 * time.Hour
	stayAPIMaxResults = 12
)

type stayHotel struct {
	HotelID     string  `json:"hotelId"`
	Name        string  `json:"name"`
	Address     string  `json:"address,omitempty"`
	Lat         float64 `json:"lat,omitempty"`
	Lng         float64 `json:"lng,omitempty"`
	StarRating  int     `json:"starRating,omitempty"`
	Rating      float64 `json:"rating,omitempty"`
	ReviewCount int     `json:"reviewCount,omitempty"`
	PhotoURL    string  `json:"photoUrl,omitempty"`
	Provider    string  `json:"provider"`
}

type stayAPIDestination struct {
	DestID   int    `json:"dest_id"`
	DestType string `json:"dest_type"`
}

type stayHotelsResult struct {
	Hotels    []stayHotel `json:"hotels"`
	SearchURL string      `json:"searchUrl,omitempty"`
}

type stayAPICacheEntry[T any] struct {
	value     T
	expiresAt time.Time
}

type stayAPIClient struct {
	apiKey     string
	httpClient *http.Client

	destMu    sync.Mutex
	destCache map[string]stayAPICacheEntry[stayAPIDestination]

	hotelsMu    sync.Mutex
	hotelsCache map[int]stayAPICacheEntry[stayHotelsResult]

	urlMu    sync.Mutex
	urlCache map[string]stayAPICacheEntry[string]
}

func newStayAPIClient(apiKey string) *stayAPIClient {
	return &stayAPIClient{
		apiKey:      apiKey,
		httpClient:  &http.Client{Timeout: stayAPITimeout},
		destCache:   make(map[string]stayAPICacheEntry[stayAPIDestination]),
		hotelsCache: make(map[int]stayAPICacheEntry[stayHotelsResult]),
		urlCache:    make(map[string]stayAPICacheEntry[string]),
	}
}

func (c *stayAPIClient) available() bool { return c != nil && c.apiKey != "" }

func (c *stayAPIClient) get(ctx context.Context, path string, query url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		stayAPIBaseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("stayapi %s http %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *stayAPIClient) resolveDestination(ctx context.Context, city string) (stayAPIDestination, error) {
	key := strings.ToLower(strings.TrimSpace(city))
	c.destMu.Lock()
	if entry, ok := c.destCache[key]; ok && time.Now().Before(entry.expiresAt) {
		c.destMu.Unlock()
		return entry.value, nil
	}
	c.destMu.Unlock()

	var body struct {
		Success  bool   `json:"success"`
		DestID   *int   `json:"dest_id"`
		DestType string `json:"dest_type"`
	}
	err := c.get(ctx, "/v1/booking/destinations/lookup", url.Values{"query": {city}}, &body)
	if err != nil {
		return stayAPIDestination{}, err
	}
	if !body.Success || body.DestID == nil {
		return stayAPIDestination{}, fmt.Errorf("no stayapi destination found for %q", city)
	}

	dest := stayAPIDestination{DestID: *body.DestID, DestType: body.DestType}
	c.destMu.Lock()
	c.destCache[key] = stayAPICacheEntry[stayAPIDestination]{value: dest, expiresAt: time.Now().Add(stayAPIDestTTL)}
	c.destMu.Unlock()
	return dest, nil
}

func (c *stayAPIClient) searchHotels(ctx context.Context, dest stayAPIDestination) (stayHotelsResult, error) {
	c.hotelsMu.Lock()
	if entry, ok := c.hotelsCache[dest.DestID]; ok && time.Now().Before(entry.expiresAt) {
		c.hotelsMu.Unlock()
		return entry.value, nil
	}
	c.hotelsMu.Unlock()

	destType := dest.DestType
	if destType == "" {
		destType = "CITY"
	}
	var body struct {
		Success bool   `json:"success"`
		URL     string `json:"url"`
		Data    struct {
			Hotels []struct {
				HotelID    string  `json:"hotel_id"`
				Name       string  `json:"name"`
				Address    string  `json:"address"`
				Latitude   float64 `json:"latitude"`
				Longitude  float64 `json:"longitude"`
				StarRating int     `json:"star_rating"`
				Rating     struct {
					Score       float64 `json:"score"`
					ReviewCount int     `json:"review_count"`
				} `json:"rating"`
				ImageURL string `json:"image_url"`
			} `json:"hotels"`
		} `json:"data"`
	}
	err := c.get(ctx, "/v1/booking/search", url.Values{
		"dest_id":       {fmt.Sprintf("%d", dest.DestID)},
		"dest_type":     {destType},
		"rows_per_page": {fmt.Sprintf("%d", stayAPIMaxResults)},
	}, &body)
	if err != nil {
		return stayHotelsResult{}, err
	}

	hotels := make([]stayHotel, 0, len(body.Data.Hotels))
	for _, h := range body.Data.Hotels {
		hotels = append(hotels, stayHotel{
			HotelID:     h.HotelID,
			Name:        h.Name,
			Address:     h.Address,
			Lat:         h.Latitude,
			Lng:         h.Longitude,
			StarRating:  h.StarRating,
			Rating:      h.Rating.Score,
			ReviewCount: h.Rating.ReviewCount,
			PhotoURL:    h.ImageURL,
			Provider:    "stayapi",
		})
	}
	out := stayHotelsResult{Hotels: hotels, SearchURL: body.URL}

	c.hotelsMu.Lock()
	c.hotelsCache[dest.DestID] = stayAPICacheEntry[stayHotelsResult]{value: out, expiresAt: time.Now().Add(stayAPIHotelsTTL)}
	c.hotelsMu.Unlock()
	return out, nil
}

// hotelURL resolves a real Booking.com hotel page URL. Not pre-fetched for
// every card in a search result - that's up to 12 extra calls per city
// against StayAPI's free-tier request budget for links most visitors never
// click. Resolved (and cached, essentially forever - a hotel's slug never
// changes) only when a visitor actually clicks through, via
// handleHotelRedirect.
func (c *stayAPIClient) hotelURL(ctx context.Context, hotelID string) (string, error) {
	c.urlMu.Lock()
	if entry, ok := c.urlCache[hotelID]; ok && time.Now().Before(entry.expiresAt) {
		c.urlMu.Unlock()
		return entry.value, nil
	}
	c.urlMu.Unlock()

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Country  string `json:"country"`
			PageName string `json:"page_name"`
		} `json:"data"`
	}
	err := c.get(ctx, "/v2/booking/hotel/details", url.Values{"hotel_id": {hotelID}}, &body)
	if err != nil {
		return "", err
	}
	if !body.Success || body.Data.Country == "" || body.Data.PageName == "" {
		return "", fmt.Errorf("no booking.com page found for hotel %q", hotelID)
	}

	real := fmt.Sprintf("https://www.booking.com/hotel/%s/%s.html", body.Data.Country, body.Data.PageName)
	c.urlMu.Lock()
	c.urlCache[hotelID] = stayAPICacheEntry[string]{value: real, expiresAt: time.Now().Add(stayAPIURLTTL)}
	c.urlMu.Unlock()
	return real, nil
}

// handleHotelRedirect resolves a hotel_id to its real Booking.com page and
// redirects there. Falls back to a Booking.com search for the hotel name
// (passed as ?name=) if the id can't be resolved, so the link still goes
// somewhere useful instead of a dead end.
func (s *Server) handleHotelRedirect(w http.ResponseWriter, r *http.Request) {
	if !s.stayAPI.available() {
		writeError(w, http.StatusServiceUnavailable, "hotel data integration not configured")
		return
	}

	hotelID := strings.TrimSpace(chi.URLParam(r, "hotelID"))
	if hotelID == "" {
		writeError(w, http.StatusBadRequest, "missing hotel id")
		return
	}

	real, err := s.stayAPI.hotelURL(r.Context(), hotelID)
	if err != nil {
		if name := r.URL.Query().Get("name"); name != "" {
			real = "https://www.booking.com/searchresults.html?ss=" + url.QueryEscape(name)
		} else {
			writeError(w, http.StatusNotFound, "could not resolve this hotel")
			return
		}
	}
	http.Redirect(w, r, real, http.StatusFound)
}

// handleCityHotels returns a real hotel roster for a city (no live pricing -
// see the package comment above). 503 until STAYAPI_KEY is configured.
func (s *Server) handleCityHotels(w http.ResponseWriter, r *http.Request) {
	if !s.stayAPI.available() {
		writeError(w, http.StatusServiceUnavailable, "hotel data integration not configured")
		return
	}

	city := strings.TrimSpace(chi.URLParam(r, "city"))
	if city == "" {
		writeError(w, http.StatusBadRequest, "missing city")
		return
	}

	dest, err := s.stayAPI.resolveDestination(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusNotFound, "no hotels found for this city")
		return
	}

	hotels, err := s.stayAPI.searchHotels(r.Context(), dest)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not load hotels")
		return
	}
	writeJSON(w, http.StatusOK, hotels)
}
