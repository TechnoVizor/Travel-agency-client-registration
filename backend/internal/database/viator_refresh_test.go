package database

import (
	"testing"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
)

func TestNeedsRefresh(t *testing.T) {
	now := time.Now()
	fresh := models.Tour{UpdatedAt: now.Add(-time.Hour), BookingURL: "https://www.viator.com/tours/x"}
	stale := models.Tour{UpdatedAt: now.Add(-viatorRefreshAfter - time.Hour), BookingURL: "https://www.viator.com/tours/x"}
	sandbox := models.Tour{UpdatedAt: now.Add(-time.Hour), BookingURL: "https://shop.live.rc.viator.com/tours/x?pid=P1"}

	cases := []struct {
		name string
		tour models.Tour
		live bool
		want bool
	}{
		{"fresh live tour is left alone", fresh, true, false},
		{"stale tour is fetched again", stale, false, true},
		{"fresh sandbox tour stays while still on the sandbox API", sandbox, false, false},
		{"sandbox tour is replaced once the live API is configured", sandbox, true, true},
	}
	for _, c := range cases {
		if got := needsRefresh(c.tour, c.live, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
