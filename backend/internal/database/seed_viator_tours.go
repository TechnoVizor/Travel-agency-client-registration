package database

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/technovizor/travel-agency/internal/models"
	"github.com/technovizor/travel-agency/internal/viator"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// viatorCitySeed is one destination the catalog sync pulls real tours from.
// city/country are our own editorial metadata (Viator has no reliable
// "country" field on a product); tourCount is how many of that city's
// top-rated products (by /products/search sorted on TRAVELER_RATING) become
// Tour rows. defaultCategory is the fallback when categorize() can't match a
// keyword in the product's own title/description - see categorize() below.
type viatorCitySeed struct {
	city            string
	country         string
	defaultCategory string
	tourCount       int
}

var viatorCityList = []viatorCitySeed{
	{"Lisbon", "Portugal", "city", 6},
	{"Kyoto", "Japan", "culture", 6},
	{"Cape Town", "South Africa", "safari", 6},
	{"Reykjavik", "Iceland", "mountain", 6},
	{"Bali", "Indonesia", "beach", 6},
	{"Marrakech", "Morocco", "culture", 6},
	{"Hanoi", "Vietnam", "culture", 6},
	{"Cusco", "Peru", "mountain", 6},
	{"Queenstown", "New Zealand", "mountain", 6},
	{"Prague", "Czechia", "city", 6},
	{"Paris", "France", "culture", 6},
	{"Rome", "Italy", "culture", 6},
	{"Barcelona", "Spain", "city", 6},
	{"London", "United Kingdom", "city", 6},
	{"New York City", "United States", "city", 6},
	{"Bangkok", "Thailand", "culture", 6},
	{"Dubai", "United Arab Emirates", "city", 6},
	{"Istanbul", "Turkey", "culture", 6},
	{"Berlin", "Germany", "city", 6},
	{"Rio de Janeiro", "Brazil", "beach", 6},
	{"Cairo", "Egypt", "culture", 6},
	{"Amsterdam", "Netherlands", "city", 6},
	{"Singapore", "Singapore", "city", 6},
	{"Athens", "Greece", "culture", 6},
}

// categoryKeywords maps a category to words that, found in a product's own
// title or description, override its city's defaultCategory - real Viator
// copy gives each product enough signal to do better than "every tour in
// this city gets the same tag". Checked in order; first match wins.
var categoryKeywords = []struct {
	category string
	keywords []string
}{
	{"safari", []string{"safari", "wildlife", "game drive", "penguin", "desert safari", "dune"}},
	{"beach", []string{"beach", "snorkel", "scuba", "diving", "catamaran", "sail", "surf", "island hopping"}},
	{"mountain", []string{"hike", "hiking", "trek", "mountain", "glacier", "volcano", "summit", "via ferrata"}},
	{"wellness", []string{"spa", "wellness", "yoga", "hot spring", "onsen", "massage", "retreat"}},
	{"culture", []string{"temple", "museum", "palace", "heritage", "cathedral", "tea ceremony", "cooking class", "old town", "unesco", "history", "market tour"}},
}

func categorize(defaultCategory, title, description string) string {
	text := strings.ToLower(title + " " + description)
	for _, ck := range categoryKeywords {
		for _, kw := range ck.keywords {
			if strings.Contains(text, kw) {
				return ck.category
			}
		}
	}
	return defaultCategory
}

// slugify turns a Viator title into a URL-safe stub. Not guaranteed unique
// on its own (two products can share a title pattern) - callers append the
// product code, which is.
func slugify(s string) string {
	var b strings.Builder
	prevDash := true // true suppresses a leading dash
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		case !prevDash:
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func tourSlug(title, productCode string) string {
	stub := slugify(title)
	if len(stub) > 50 {
		stub = strings.TrimRight(stub[:50], "-")
	}
	return stub + "-" + strings.ToLower(productCode)
}

// syncBetweenCallsDelay paces sequential Viator calls against its sandbox
// rate limit (a 429 showed up after two rapid calls while building this
// integration).
const syncBetweenCallsDelay = 500 * time.Millisecond

// featuredCount is how many of the synced tours (the ones with the most
// reviews, sitewide) get Featured=true for the home page - independent of
// how many cities/tours are configured above, so the home page stays a
// curated handful no matter how big the catalog grows.
const featuredCount = 8

// viatorRefreshAfter is how stale a synced tour may get before the sync fetches
// it again. Viator asks partners to refresh product content at least monthly;
// a week keeps prices and ratings honest without hammering the API (a tour that
// is still fresh costs no call at all).
const viatorRefreshAfter = 7 * 24 * time.Hour

// sandboxURLMarker appears in booking links the sandbox API returns
// (shop.live.rc.viator.com, Viator's release-candidate shop).
const sandboxURLMarker = "rc.viator.com"

func isSandboxURL(u string) bool { return strings.Contains(u, sandboxURLMarker) }

// needsRefresh reports whether an already-synced tour must be fetched again:
// it is older than viatorRefreshAfter, or the client is now on the live API
// and the row still carries a sandbox booking link.
func needsRefresh(existing models.Tour, live bool, now time.Time) bool {
	if now.Sub(existing.UpdatedAt) > viatorRefreshAfter {
		return true
	}
	return live && isSandboxURL(existing.BookingURL)
}

// SyncViatorTours populates the tour catalog from real Viator products:
// for each configured city, its top tourCount products by traveller rating.
// Idempotent and cheap: a tour already synced (matched by slug, which embeds
// the immutable Viator product code) is skipped while it is fresher than
// viatorRefreshAfter, so most runs make no network calls at all, and it is
// fetched again (upsert) once it goes stale. A product that fails to sync (rate
// limit, hiccup) is logged and left for the next run to retry - it never blocks
// startup or the rest of the catalog. After a successful run against the LIVE
// API, leftover sandbox tours are pruned (see pruneSandboxTours).
func SyncViatorTours(db *gorm.DB, client *viator.Client) error {
	if !client.Available() {
		log.Println("viator sync: VIATOR_API_KEY not set, skipping (tours already in the DB are left as-is)")
		return nil
	}

	seen := map[string]bool{}
	for _, seed := range viatorCityList {
		if err := syncCity(db, client, seed, seen); err != nil {
			log.Printf("viator sync: %s: %v - will retry next run", seed.city, err)
		}
	}
	if client.IsProduction() {
		if err := pruneSandboxTours(db, seen); err != nil {
			log.Printf("viator sync: prune sandbox tours: %v", err)
		}
	}
	return refreshFeatured(db)
}

// minLiveTours guards the prune: a live sync that produced only a handful of
// tours (API outage, bad key) must not delete the catalog it failed to replace.
const minLiveTours = 60

// pruneSandboxTours deletes tours that still carry a sandbox booking link and
// were not re-synced from the live API in this run, so test data never sits
// next to real products. Tours a legacy booking or trip-history row points at
// are kept, and saved wishlist entries for the pruned tours are removed first
// (they reference the tour by id).
func pruneSandboxTours(db *gorm.DB, seen map[string]bool) error {
	if len(seen) < minLiveTours {
		log.Printf("viator sync: only %d live tours synced, keeping sandbox rows", len(seen))
		return nil
	}
	slugs := make([]string, 0, len(seen))
	for s := range seen {
		slugs = append(slugs, s)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Model(&models.Tour{}).
			Where("booking_url LIKE ? AND slug NOT IN ?", "%"+sandboxURLMarker+"%", slugs).
			Where("id NOT IN (SELECT tour_id FROM bookings) AND id NOT IN (SELECT tour_id FROM trip_history)").
			Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		if err := tx.Where("tour_id IN ?", ids).Delete(&models.WishlistItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id IN ?", ids).Delete(&models.Tour{}).Error; err != nil {
			return err
		}
		log.Printf("viator sync: pruned %d sandbox tours", len(ids))
		return nil
	})
}

func syncCity(db *gorm.DB, client *viator.Client, seed viatorCitySeed, seen map[string]bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dest, err := client.ResolveDestination(ctx, seed.city)
	if err != nil {
		return err
	}
	time.Sleep(syncBetweenCallsDelay)

	// Over-fetch and slice in Go rather than asking Viator for exactly
	// tourCount: a small requested count (e.g. 6) has come back short
	// (4 results) on a destination that returns a full page at count=15 -
	// a sandbox quirk, confirmed live, not a real inventory shortage.
	top, err := client.TopRatedExperiences(ctx, dest, max(seed.tourCount*2, 15))
	if err != nil {
		return fmt.Errorf("top experiences: %w", err)
	}
	if len(top) > seed.tourCount {
		top = top[:seed.tourCount]
	}

	for _, exp := range top {
		slug := tourSlug(exp.Title, exp.ProductCode)
		var existing models.Tour
		err := db.Where("slug = ?", slug).First(&existing).Error
		if err == nil && len(existing.Translations) > 2 && !needsRefresh(existing, client.IsProduction(), time.Now()) { // "{}" is 2 bytes
			seen[slug] = true
			continue // synced recently enough
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		time.Sleep(syncBetweenCallsDelay)
		if err := syncOneTour(db, client, seed, exp, slug, dest); err != nil {
			log.Printf("viator sync: %s (%s): %v - will retry next run", slug, exp.ProductCode, err)
			continue
		}
		seen[slug] = true
	}
	return nil
}

func syncOneTour(db *gorm.DB, client *viator.Client, seed viatorCitySeed, exp viator.Experience, slug string, dest viator.Destination) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	detail, err := client.ProductDetail(ctx, exp.ProductCode)
	if err != nil {
		return err
	}

	durationDays := exp.DurationMin / (60 * 24)
	if durationDays < 1 {
		durationDays = 1
	}

	itinerary := make([]stop, len(detail.Itinerary))
	for i, item := range detail.Itinerary {
		itinerary[i] = stop{Title: item.Title, Text: item.Text}
	}

	tour := models.Tour{
		Slug:         slug,
		DurationDays: durationDays,
		PriceCents:   exp.PriceCents,
		Rating:       exp.Rating,
		ReviewCount:  exp.ReviewCount,
		PhotoURL:     firstOrEmpty(detail.Gallery),
		Gallery:      jsonArr(detail.Gallery),
		Lat:          f(dest.Center.Latitude),
		Lng:          f(dest.Center.Longitude),
		Category:     categorize(seed.defaultCategory, exp.Title, detail.Description),
		BookingURL:   exp.BookingURL,
		Translations: en(map[string]any{
			"title": exp.Title,
			// city is our own editorial pick (same one used to resolve the
			// Viator destination above) - unlike tour.country, real Viator
			// titles rarely lead with the city name, so the frontend needs
			// this as ground truth for the Wikipedia/hotels lookups rather
			// than parsing it back out of the title.
			"city":    seed.city,
			"country": seed.country,
			// groupType has no reliable Viator equivalent (no small-group-
			// vs-private field on either search or detail) - "Guided" is an
			// honest, non-specific placeholder rather than a guess.
			"groupType": "Guided",
			"summary":   detail.Description,
			"included":  detail.Included,
			"excluded":  detail.Excluded,
			"itinerary": itinerary,
			// highlights/whatToBring/faqs: Viator has no clean data for any
			// of these, so they're empty (not fabricated) - the frontend
			// hides their sections when empty. meetingPoint is omitted
			// entirely (nil, not even an empty object) for the same reason.
			"highlights":  []string{},
			"whatToBring": []string{},
			"faqs":        []string{},
		}),
	}

	return db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"duration_days", "price_cents", "rating", "review_count", "photo_url",
			"gallery", "lat", "lng", "category", "booking_url", "translations", "updated_at",
		}),
	}).Create(&tour).Error
}

// refreshFeatured recomputes which tours are Featured=true (the home page's
// picks) from the current catalog's review counts, rather than baking the
// choice into the sync loop - so it stays a fixed-size handful regardless
// of how many cities/tours are configured, and adjusts automatically as
// the catalog grows.
func refreshFeatured(db *gorm.DB) error {
	// UpdateColumn, not Update: flipping the flag must not bump updated_at, which
	// needsRefresh reads as "content last fetched from Viator".
	if err := db.Model(&models.Tour{}).Where("featured = ?", true).UpdateColumn("featured", false).Error; err != nil {
		return err
	}
	var topIDs []uint
	if err := db.Model(&models.Tour{}).
		Order("review_count DESC, rating DESC").
		Limit(featuredCount).
		Pluck("id", &topIDs).Error; err != nil {
		return err
	}
	if len(topIDs) == 0 {
		return nil
	}
	return db.Model(&models.Tour{}).Where("id IN ?", topIDs).UpdateColumn("featured", true).Error
}

func firstOrEmpty(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}
