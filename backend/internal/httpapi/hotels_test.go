package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-chi/chi/v5"
)

func hotelRedirect(t *testing.T, s *Server, query url.Values) *httptest.ResponseRecorder {
	t.Helper()
	r := chi.NewRouter()
	r.Get("/hotels/{hotelID}/redirect", s.handleHotelRedirect)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/hotels/h1/redirect?"+query.Encode(), nil))
	return rec
}

func TestHotelRedirect_OnlyFollowsSignedWebsites(t *testing.T) {
	s := &Server{hotels: newHotelsClient("")}
	const site = "https://hotel.example/en"
	const booking = "https://www.booking.com/searchresults.html?ss=Grand+Hotel"

	cases := []struct {
		name  string
		query url.Values
		want  string
	}{
		{"valid signature follows the hotel site", url.Values{"name": {"Grand Hotel"}, "website": {site}, "sig": {s.hotels.sign("h1", site)}}, site},
		{"no signature falls back to Booking.com", url.Values{"name": {"Grand Hotel"}, "website": {"https://evil.example/phish"}}, booking},
		{"signature for another site is refused", url.Values{"name": {"Grand Hotel"}, "website": {"https://evil.example/phish"}, "sig": {s.hotels.sign("h1", site)}}, booking},
		{"signature for another hotel id is refused", url.Values{"name": {"Grand Hotel"}, "website": {site}, "sig": {s.hotels.sign("other", site)}}, booking},
		{"no website uses Booking.com", url.Values{"name": {"Grand Hotel"}}, booking},
	}
	for _, c := range cases {
		rec := hotelRedirect(t, s, c.query)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != c.want {
			t.Errorf("%s: got %d %q, want 302 %q", c.name, rec.Code, rec.Header().Get("Location"), c.want)
		}
	}
	if rec := hotelRedirect(t, s, url.Values{"website": {"https://evil.example"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("unsigned website with no name: got %d, want 400", rec.Code)
	}
}
