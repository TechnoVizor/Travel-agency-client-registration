package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/technovizor/travel-agency/internal/cache"
)

// Geoapify Places API (https://apidocs.geoapify.com/docs/places/) lists real
// hotels near a city. Replaces StayAPI, whose free-tier credits ran out
// (402 free_tier_limit_reached, confirmed live) after normal dev testing -
// and, before that, Amadeus Self-Service (portal decommissioned) and
// Hotellook (shut down entirely).
//
// No per-city geocoding call of our own: the city's centre coordinates
// already come from the Viator client (shared with the tour-catalog sync),
// so this is just one call - a circle-filtered places search around that
// point, category=accommodation.hotel.
//
// Trade-off versus StayAPI: Geoapify is a general places index, not a
// booking site, so a result carries no rating, review count, star rating,
// or photo - just name/address/coordinates(/website when Geoapify happens
// to have one). HotelCard renders those fields as optional and supplies its
// own stock photo, so this degrades to a plainer card rather than breaking.
const (
	geoapifyTimeout    = 10 * time.Second
	geoapifyBaseURL    = "https://api.geoapify.com/v2/places"
	geoapifyHotelsTTL  = 6 * time.Hour
	geoapifyRadiusM    = 20000
	geoapifyMaxResults = 12
)

type hotel struct {
	HotelID     string  `json:"hotelId"`
	Name        string  `json:"name"`
	Address     string  `json:"address,omitempty"`
	Lat         float64 `json:"lat,omitempty"`
	Lng         float64 `json:"lng,omitempty"`
	StarRating  int     `json:"starRating,omitempty"`
	Rating      float64 `json:"rating,omitempty"`
	ReviewCount int     `json:"reviewCount,omitempty"`
	// Website, when Geoapify has one, is the hotel's own page - a better
	// redirect target than a generic Booking.com name search. Round-tripped
	// through the client (see HotelCard), not resolved server-side per
	// click - there's no per-hotel lookup call to make here.
	Website string `json:"website,omitempty"`
	// RedirectSig authorises Website as a redirect target for this hotel id
	// (see handleHotelRedirect); set per response, never cached.
	RedirectSig string `json:"redirectSig,omitempty"`
	Provider    string `json:"provider"`
}

type hotelsResult struct {
	Hotels []hotel `json:"hotels"`
}

type hotelsClient struct {
	apiKey     string
	httpClient *http.Client
	cache      *cache.TTLCache[string, hotelsResult]
	// sigKey signs the website links this server hands out. Random per boot:
	// a link signed before a restart just falls back to the Booking.com search.
	sigKey []byte
}

func newHotelsClient(apiKey string) *hotelsClient {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err) // no entropy: refuse to start rather than sign with a guessable key
	}
	return &hotelsClient{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: geoapifyTimeout},
		cache:      cache.New[string, hotelsResult](geoapifyHotelsTTL),
		sigKey:     key,
	}
}

// sign returns the redirect signature for (hotel id, website).
func (c *hotelsClient) sign(id, website string) string {
	mac := hmac.New(sha256.New, c.sigKey)
	mac.Write([]byte(id + "|" + website))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

func (c *hotelsClient) available() bool { return c != nil && c.apiKey != "" }

// searchHotels lists hotels within geoapifyRadiusM of (lat, lng). city is
// only the cache key - Geoapify itself is queried by coordinates, not name.
func (c *hotelsClient) searchHotels(ctx context.Context, city string, lat, lng float64) (hotelsResult, error) {
	key := strings.ToLower(strings.TrimSpace(city))
	return c.cache.GetOrLoad(key, func() (hotelsResult, error) {
		return c.fetchHotels(ctx, lat, lng)
	})
}

func (c *hotelsClient) fetchHotels(ctx context.Context, lat, lng float64) (hotelsResult, error) {
	q := url.Values{
		"categories": {"accommodation.hotel"},
		"filter":     {fmt.Sprintf("circle:%f,%f,%d", lng, lat, geoapifyRadiusM)},
		"limit":      {fmt.Sprintf("%d", geoapifyMaxResults)},
		"apiKey":     {c.apiKey},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, geoapifyBaseURL+"?"+q.Encode(), nil)
	if err != nil {
		return hotelsResult{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return hotelsResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return hotelsResult{}, fmt.Errorf("geoapify places http %d", resp.StatusCode)
	}

	var body struct {
		Features []struct {
			Properties struct {
				PlaceID    string  `json:"place_id"`
				Name       string  `json:"name"`
				Formatted  string  `json:"formatted"`
				Lat        float64 `json:"lat"`
				Lon        float64 `json:"lon"`
				Website    string  `json:"website"`
				Datasource struct {
					Raw struct {
						Website string `json:"website"`
					} `json:"raw"`
				} `json:"datasource"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return hotelsResult{}, err
	}

	hotels := make([]hotel, 0, len(body.Features))
	for _, feat := range body.Features {
		p := feat.Properties
		if p.Name == "" {
			continue
		}
		website := p.Website
		if website == "" {
			website = p.Datasource.Raw.Website
		}
		hotels = append(hotels, hotel{
			HotelID:  p.PlaceID,
			Name:     p.Name,
			Address:  p.Formatted,
			Lat:      p.Lat,
			Lng:      p.Lon,
			Website:  website,
			Provider: "geoapify",
		})
	}
	return hotelsResult{Hotels: hotels}, nil
}

// handleHotelRedirect sends a visitor to the best link a hotel card has:
// its own website when Geoapify found one, else a Booking.com search for
// its name. Both are passed straight through from the card that was
// clicked (see HotelCard) - there's no per-hotel "resolve to a specific
// booking page" API call to make here, unlike the old StayAPI integration.
//
// The hotel's own website is only followed when the request carries the
// signature this server put on that exact (hotel id, website) pair in
// handleCityHotels. Without it the "website" parameter would be an open
// redirect on our domain (usable for phishing links); an unsigned or
// tampered request falls back to the fixed Booking.com search.
func (s *Server) handleHotelRedirect(w http.ResponseWriter, r *http.Request) {
	if website := r.URL.Query().Get("website"); website != "" && s.hotels != nil {
		u, err := url.Parse(website)
		want := s.hotels.sign(chi.URLParam(r, "hotelID"), website)
		if err == nil && u.Scheme == "https" && u.Host != "" &&
			hmac.Equal([]byte(r.URL.Query().Get("sig")), []byte(want)) {
			http.Redirect(w, r, website, http.StatusFound)
			return
		}
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		writeError(w, http.StatusBadRequest, "missing hotel name or a valid https website")
		return
	}
	real := "https://www.booking.com/searchresults.html?ss=" + url.QueryEscape(name)
	http.Redirect(w, r, real, http.StatusFound)
}

// handleCityHotels returns a real hotel roster for a city (no live pricing -
// Geoapify is a places index, not a booking site). 503 until
// GEOAPIFY_API_KEY is configured.
func (s *Server) handleCityHotels(w http.ResponseWriter, r *http.Request) {
	if !s.hotels.available() {
		writeError(w, http.StatusServiceUnavailable, "hotel data integration not configured")
		return
	}

	city := strings.TrimSpace(chi.URLParam(r, "city"))
	if city == "" {
		writeError(w, http.StatusBadRequest, "missing city")
		return
	}

	dest, err := s.viator.ResolveDestination(r.Context(), city)
	if err != nil {
		writeError(w, http.StatusNotFound, "no hotels found for this city")
		return
	}

	hotels, err := s.hotels.searchHotels(r.Context(), city, dest.Center.Latitude, dest.Center.Longitude)
	if err != nil {
		writeError(w, http.StatusBadGateway, "could not load hotels")
		return
	}
	// Copy before signing: hotels comes from a cache shared across requests.
	out := hotelsResult{Hotels: make([]hotel, len(hotels.Hotels))}
	for i, h := range hotels.Hotels {
		if h.Website != "" {
			h.RedirectSig = s.hotels.sign(h.HotelID, h.Website)
		}
		out.Hotels[i] = h
	}
	writeJSON(w, http.StatusOK, out)
}
