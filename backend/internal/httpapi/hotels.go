package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"syscall"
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
// to have one). HotelCard already renders those fields as optional, so this
// degrades to a plainer card rather than breaking.
const (
	geoapifyTimeout    = 10 * time.Second
	geoapifyBaseURL    = "https://api.geoapify.com/v2/places"
	geoapifyHotelsTTL  = 6 * time.Hour
	geoapifyRadiusM    = 20000
	geoapifyMaxResults = 12

	// ogImageTimeout bounds one hotel-site fetch; ogImageMaxBytes caps how
	// much of the page is read - og:image lives in <head>, so the tag is
	// always within the first chunk of a normal page.
	ogImageTimeout  = 4 * time.Second
	ogImageMaxBytes = 200 * 1024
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
	PhotoURL    string  `json:"photoUrl,omitempty"`
	// Website, when Geoapify has one, is the hotel's own page - a better
	// redirect target than a generic Booking.com name search. Round-tripped
	// through the client (see HotelCard), not resolved server-side per
	// click - there's no per-hotel lookup call to make here.
	Website  string `json:"website,omitempty"`
	Provider string `json:"provider"`
}

type hotelsResult struct {
	Hotels []hotel `json:"hotels"`
}

type hotelsClient struct {
	apiKey     string
	httpClient *http.Client
	cache      *cache.TTLCache[string, hotelsResult]
}

func newHotelsClient(apiKey string) *hotelsClient {
	return &hotelsClient{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: geoapifyTimeout},
		cache:      cache.New[string, hotelsResult](geoapifyHotelsTTL),
	}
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
	// Geoapify has no photo of its own (OpenStreetMap, its data source,
	// mostly doesn't carry one - confirmed live via /place-details). A
	// hotel's own site almost always has a real, specific photo of that
	// hotel behind an og:image tag, so fetch it for whichever hotels have a
	// website - concurrently, since these are independent third-party
	// fetches that would otherwise add up sequentially.
	var wg sync.WaitGroup
	for i := range hotels {
		if hotels[i].Website == "" {
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), ogImageTimeout)
			defer cancel()
			hotels[i].PhotoURL = fetchOGImage(ctx, hotels[i].Website)
		}(i)
	}
	wg.Wait()

	return hotelsResult{Hotels: hotels}, nil
}

var (
	metaTagRe = regexp.MustCompile(`(?i)<meta\s+[^>]*>`)
	ogImageRe = regexp.MustCompile(`(?i)property\s*=\s*["'](?:og:image|og:image:secure_url)["']`)
	contentRe = regexp.MustCompile(`(?i)content\s*=\s*["']([^"']*)["']`)
)

// blockPrivateDial is an http.Transport dial hook that refuses to connect to
// a loopback, private, link-local, or unspecified address. It runs on the
// already-resolved IP, not the hostname, so it also closes DNS rebinding (a
// name that resolves to a public IP on lookup and a private one on dial) -
// and because it's the dialer, it re-runs on every hop of a redirect chain
// too, not just the first request.
func blockPrivateDial(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		host = address
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("refusing to dial non-IP address %q", address)
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("refusing to dial private/local address %s", ip)
	}
	return nil
}

// ogImageClient is used only by fetchOGImage. Its target comes from a
// hotel's "website" tag in Geoapify/OSM data - free text anyone can edit in
// OpenStreetMap, so it's untrusted input, not a curated list. Without a
// guard, that field is an SSRF vector: an edited
// website=http://169.254.169.254/... (or a same-site page that redirects
// there) would make this server fetch cloud metadata, localhost services, or
// anything else reachable from inside its network.
var ogImageClient = &http.Client{
	Transport: &http.Transport{
		DialContext: (&net.Dialer{Control: blockPrivateDial}).DialContext,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return fmt.Errorf("refusing non-https redirect to %s", req.URL)
		}
		if len(via) >= 3 {
			return fmt.Errorf("too many redirects")
		}
		return nil
	},
}

// fetchOGImage fetches pageURL and pulls its <meta property="og:image">
// content, or "" if the page is unreachable, non-https, or has none. No HTML
// parser dependency for one tag - a plain regex over <meta> tags is enough,
// and avoids pulling in a full parser for something this narrow.
func fetchOGImage(ctx context.Context, pageURL string) string {
	if u, err := url.Parse(pageURL); err != nil || u.Scheme != "https" {
		// https-only rejects bare domains, plain http, and scheme tricks
		// (javascript:, file:, gopher:) in one check.
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; FarhavenBot/1.0; +https://farhaven.example)")
	resp, err := ogImageClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, ogImageMaxBytes))
	if err != nil {
		return ""
	}
	for _, tag := range metaTagRe.FindAllString(string(body), -1) {
		if !ogImageRe.MatchString(tag) {
			continue
		}
		m := contentRe.FindStringSubmatch(tag)
		if len(m) != 2 || m[1] == "" {
			continue
		}
		// A handful of sites give a root-relative path instead of an
		// absolute URL - resolve it against the page's own URL.
		if abs, err := resp.Request.URL.Parse(m[1]); err == nil {
			return abs.String()
		}
		return m[1]
	}
	return ""
}

// handleHotelRedirect sends a visitor to the best link a hotel card has:
// its own website when Geoapify found one, else a Booking.com search for
// its name. Both are passed straight through from the card that was
// clicked (see HotelCard) - there's no per-hotel "resolve to a specific
// booking page" API call to make here, unlike the old StayAPI integration.
//
// #21 audit: "website" is caller-supplied and unauthenticated, so this is
// an open-redirect surface by construction - restricting it to https
// closes the javascript:/data:/plain-http tricks (matches ogImageClient's
// own https-only rule in fetchOGImage), but a caller can still point it at
// any https URL. Accepted: a well-behaved client only ever sends a website
// this same server just returned from handleCityHotels, and a redirect
// target that merely embarrasses rather than compromises (unlike the
// og-image fetch this endpoint doesn't make, this one never touches
// internal state or reads the response back).
func (s *Server) handleHotelRedirect(w http.ResponseWriter, r *http.Request) {
	if website := r.URL.Query().Get("website"); website != "" {
		if u, err := url.Parse(website); err == nil && u.Scheme == "https" {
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
	writeJSON(w, http.StatusOK, hotels)
}
