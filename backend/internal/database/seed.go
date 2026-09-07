package database

import (
	"os"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/langdetect"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func img(id string) string {
	return "https://images.unsplash.com/" + id + "?auto=format&fit=crop&w=800&q=60"
}

// Seed idempotently loads the catalogue shown on the Farhaven site plus one
// demo client. Safe to call on every boot.
func Seed(db *gorm.DB) error {
	tours := []models.Tour{
		{Slug: "bali-beach-retreat", DurationDays: 7, PriceCents: 124000, Rating: 4.92, Featured: true, PhotoURL: img("photo-1507525428034-b723cf961d3e")},
		{Slug: "kyoto-temple-trail", DurationDays: 6, PriceCents: 168000, Rating: 4.87, Featured: true, PhotoURL: img("photo-1493976040374-85c8e12f0c0e")},
		{Slug: "swiss-alps-trek", DurationDays: 5, PriceCents: 195000, Rating: 4.79, Featured: false, PhotoURL: img("photo-1530122037265-a5f1f91d3b99")},
		{Slug: "marrakech-medina", DurationDays: 4, PriceCents: 86000, Rating: 4.83, Featured: false, PhotoURL: img("photo-1489493887464-892be6d1daae")},
		{Slug: "santorini-caldera", DurationDays: 6, PriceCents: 142000, Rating: 4.95, Featured: true, PhotoURL: img("photo-1533105079780-92b9be482077")},
		{Slug: "lisbon-coastal-drive", DurationDays: 5, PriceCents: 99000, Rating: 4.71, Featured: false, PhotoURL: img("photo-1513622470522-26c3c8a854bc")},
		{Slug: "prague-old-town-walk", DurationDays: 4, PriceCents: 78000, Rating: 4.81, Featured: false, PhotoURL: img("photo-1541849546-216549ae216d")},
		{Slug: "cape-town-safari", DurationDays: 8, PriceCents: 268000, Rating: 4.9, Featured: true, PhotoURL: img("photo-1516426122078-c23e76319801")},
		{Slug: "new-york-city-lights", DurationDays: 5, PriceCents: 158000, Rating: 4.68, Featured: false, PhotoURL: img("photo-1496442226666-8d4d0e62e6e9")},
		{Slug: "sydney-harbour-cruise", DurationDays: 6, PriceCents: 189000, Rating: 4.86, Featured: false, PhotoURL: img("photo-1506973035872-a4ec16b8e8d9")},
		{Slug: "lisbon-tram-and-tiles", DurationDays: 3, PriceCents: 54000, Rating: 4.74, Featured: false, PhotoURL: img("photo-1585208798174-6cedd86e019a")},
		{Slug: "kyoto-autumn-gardens", DurationDays: 4, PriceCents: 132000, Rating: 4.9, Featured: false, PhotoURL: img("photo-1478436127897-769e1b3f0f36")},
		{Slug: "cape-town-winelands", DurationDays: 4, PriceCents: 118000, Rating: 4.85, Featured: false, PhotoURL: img("photo-1516594915697-87eb3b1c14ea")},
		{Slug: "reykjavik-ring-road", DurationDays: 8, PriceCents: 224000, Rating: 4.88, Featured: true, PhotoURL: img("photo-1504829857797-ddff29c27927")},
		{Slug: "reykjavik-golden-circle", DurationDays: 4, PriceCents: 96000, Rating: 4.77, Featured: false, PhotoURL: img("photo-1483347756197-71ef80e95f73")},
		{Slug: "bali-ubud-highlands", DurationDays: 5, PriceCents: 88000, Rating: 4.83, Featured: false, PhotoURL: img("photo-1604999333679-b86d54738315")},
		{Slug: "marrakech-desert-nights", DurationDays: 5, PriceCents: 112000, Rating: 4.86, Featured: false, PhotoURL: img("photo-1682686581362-796145f0e123")},
		{Slug: "hanoi-old-quarter-food", DurationDays: 4, PriceCents: 62000, Rating: 4.8, Featured: false, PhotoURL: img("photo-1718942900361-d01a1ee8d077")},
		{Slug: "hanoi-to-halong-bay", DurationDays: 3, PriceCents: 71000, Rating: 4.84, Featured: false, PhotoURL: img("photo-1528127269322-539801943592")},
		{Slug: "cusco-sacred-valley", DurationDays: 7, PriceCents: 176000, Rating: 4.91, Featured: true, PhotoURL: img("photo-1526392060635-9d6019884377")},
		{Slug: "cusco-inca-trail", DurationDays: 5, PriceCents: 149000, Rating: 4.89, Featured: false, PhotoURL: img("photo-1587595431973-160d0d94add1")},
		{Slug: "queenstown-alpine-week", DurationDays: 6, PriceCents: 198000, Rating: 4.82, Featured: false, PhotoURL: img("photo-1507699622108-4be3abd695ad")},
		{Slug: "queenstown-lake-wanaka", DurationDays: 4, PriceCents: 121000, Rating: 4.78, Featured: false, PhotoURL: img("photo-1590394360184-26846f8ae95e")},
		{Slug: "havana-classic-cars", DurationDays: 5, PriceCents: 104000, Rating: 4.7, Featured: false, PhotoURL: img("photo-1500759285222-a95626b934cb")},
		{Slug: "havana-vinales-valley", DurationDays: 4, PriceCents: 92000, Rating: 4.75, Featured: false, PhotoURL: img("photo-1621458036159-7291e0932296")},
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&tours).Error; err != nil {
		return err
	}

	if err := seedTourContent(db); err != nil {
		return err
	}

	experiences := []models.Experience{
		{Slug: "sunset-dhow-cruise", IsNew: true, PhotoURL: img("photo-1500375592092-40eb2168fd21")},
		{Slug: "pasta-making-class", IsNew: true, PhotoURL: img("photo-1473093295043-cdd812d0e601")},
		{Slug: "sahara-stargazing-camp", IsNew: false, PhotoURL: img("photo-1509316785289-025f5b846b35")},
		{Slug: "fjord-kayak-tour", IsNew: false, PhotoURL: img("photo-1544551763-46a013bb70d5")},
		{Slug: "night-market-food-crawl", IsNew: true, PhotoURL: img("photo-1504674900247-0877df9cc836")},
		{Slug: "alpine-via-ferrata-climb", IsNew: false, PhotoURL: img("photo-1522163182402-834f871fd851")},
		{Slug: "coastal-cliff-paragliding", IsNew: true, PhotoURL: img("photo-1779223853243-d70d2bc67112")},
		{Slug: "vineyard-sunset-tasting", IsNew: false, PhotoURL: img("photo-1506377247377-2a5b3b417ebb")},
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&experiences).Error; err != nil {
		return err
	}

	if err := seedExperienceContent(db); err != nil {
		return err
	}

	journal := []models.JournalPost{
		{Slug: "best-time-to-visit-the-greek-islands", PhotoURL: img("photo-1519046904884-53103b34b206")},
		{Slug: "packing-light-for-a-two-week-trip", PhotoURL: img("photo-1553531384-cc64ac80f931")},
		{Slug: "inside-our-kyoto-small-group-trail", PhotoURL: img("photo-1528164344705-47542687000d")},
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&journal).Error; err != nil {
		return err
	}

	if err := seedJournalContent(db); err != nil {
		return err
	}

	if err := seedContentBlocks(db); err != nil {
		return err
	}

	return seedDemoClient(db)
}

// seedTourContent merges localised text, gallery and coordinates onto every
// tour row (keyed by slug), and backfills the persona review pool for any
// tour that has no reviews yet. Runs on every boot so the seed stays the
// source of truth for catalog content in dev.
func seedTourContent(db *gorm.DB) error {
	var rows []models.Tour
	if err := db.Find(&rows).Error; err != nil {
		return err
	}
	base := make(map[string]models.Tour, len(rows))
	for _, r := range rows {
		base[r.Slug] = r
	}

	for _, c := range tourContent(base) {
		row, ok := base[c.slug]
		if !ok {
			continue
		}
		updates := map[string]any{
			"translations": c.translations(),
			"gallery":      jsonArr(c.gallery),
			"lat":          f(c.lat),
			"lng":          f(c.lng),
			"category":     c.category,
		}
		if err := db.Model(&models.Tour{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return err
		}
	}

	// Backfill the persona review pool for any tour that has none. Checked
	// per tour, not globally, so tours added to the catalogue after the
	// first boot (which already has reviews) still get seeded.
	for _, r := range rows {
		var n int64
		if err := db.Model(&models.Review{}).Where("tour_id = ?", r.ID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		batch := reviewsForTour(r.ID)
		if err := db.Create(&batch).Error; err != nil {
			return err
		}
	}

	// Fill in Review.Lang for any row that predates the column (persona
	// reviews and anything written before language detection was added).
	// Detect from the text; fall back to "en" when inconclusive, since the
	// pool is English.
	var undetected []models.Review
	if err := db.Where("lang IS NULL OR lang = ''").Find(&undetected).Error; err != nil {
		return err
	}
	for _, rv := range undetected {
		code := langdetect.Code(rv.Text)
		if code == "" {
			code = "en"
		}
		if err := db.Model(&models.Review{}).Where("id = ?", rv.ID).Update("lang", code).Error; err != nil {
			return err
		}
	}
	return nil
}

// seedDemoClient inserts the Jamie Rivera demo login, but only when
// SEED_DEMO_CLIENT=1. Leave it unset in production so no known-password
// account exists.
func seedDemoClient(db *gorm.DB) error {
	if os.Getenv("SEED_DEMO_CLIENT") != "1" {
		return nil
	}

	var count int64
	if err := db.Model(&models.Client{}).Where("email = ?", "jamie@example.com").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := auth.HashPassword("traveler123")
	if err != nil {
		return err
	}
	demo := models.Client{
		FullName:      "Jamie Rivera",
		Email:         "jamie@example.com",
		PasswordHash:  hash,
		Travelers:     2,
		EmailVerified: true,
		Preferences: []models.Preference{
			{Key: "beach"},
			{Key: "culture"},
		},
	}
	return db.Create(&demo).Error
}
