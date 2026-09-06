package database

import (
	"os"

	"github.com/technovizor/travel-agency/internal/auth"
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
		{Slug: "bali-beach-retreat", Title: "Bali beach retreat", Country: "Indonesia", DurationDays: 7, GroupType: "Small group", PriceCents: 124000, Rating: 4.92, Featured: true, PhotoURL: img("photo-1507525428034-b723cf961d3e")},
		{Slug: "kyoto-temple-trail", Title: "Kyoto temple trail", Country: "Japan", DurationDays: 6, GroupType: "Private guide", PriceCents: 168000, Rating: 4.87, Featured: true, PhotoURL: img("photo-1493976040374-85c8e12f0c0e")},
		{Slug: "swiss-alps-trek", Title: "Swiss Alps trek", Country: "Switzerland", DurationDays: 5, GroupType: "Active", PriceCents: 195000, Rating: 4.79, Featured: false, PhotoURL: img("photo-1530122037265-a5f1f91d3b99")},
		{Slug: "marrakech-medina", Title: "Marrakech medina", Country: "Morocco", DurationDays: 4, GroupType: "Small group", PriceCents: 86000, Rating: 4.83, Featured: false, PhotoURL: img("photo-1489493887464-892be6d1daae")},
		{Slug: "santorini-caldera", Title: "Santorini caldera", Country: "Greece", DurationDays: 6, GroupType: "Couples", PriceCents: 142000, Rating: 4.95, Featured: true, PhotoURL: img("photo-1533105079780-92b9be482077")},
		{Slug: "lisbon-coastal-drive", Title: "Lisbon coastal drive", Country: "Portugal", DurationDays: 5, GroupType: "Self-drive", PriceCents: 99000, Rating: 4.71, Featured: false, PhotoURL: img("photo-1513622470522-26c3c8a854bc")},
		{Slug: "prague-old-town-walk", Title: "Prague old town walk", Country: "Czechia", DurationDays: 4, GroupType: "Small group", PriceCents: 78000, Rating: 4.81, Featured: false, PhotoURL: img("photo-1541849546-216549ae216d")},
		{Slug: "cape-town-safari", Title: "Cape Town safari", Country: "South Africa", DurationDays: 8, GroupType: "Guided", PriceCents: 268000, Rating: 4.9, Featured: true, PhotoURL: img("photo-1516426122078-c23e76319801")},
		{Slug: "new-york-city-lights", Title: "New York city lights", Country: "United States", DurationDays: 5, GroupType: "Self-guided", PriceCents: 158000, Rating: 4.68, Featured: false, PhotoURL: img("photo-1496442226666-8d4d0e62e6e9")},
		{Slug: "sydney-harbour-cruise", Title: "Sydney harbour cruise", Country: "Australia", DurationDays: 6, GroupType: "Couples", PriceCents: 189000, Rating: 4.86, Featured: false, PhotoURL: img("photo-1506973035872-a4ec16b8e8d9")},
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&tours).Error; err != nil {
		return err
	}

	if err := seedTourContent(db); err != nil {
		return err
	}

	experiences := []models.Experience{
		{Slug: "sunset-dhow-cruise", Title: "Sunset dhow cruise", Location: "Zanzibar", PriceLabel: "$68 person", IsNew: true, PhotoURL: img("photo-1500375592092-40eb2168fd21")},
		{Slug: "pasta-making-class", Title: "Pasta making class", Location: "Bologna", PriceLabel: "$54 person", IsNew: true, PhotoURL: img("photo-1473093295043-cdd812d0e601")},
		{Slug: "sahara-stargazing-camp", Title: "Sahara stargazing camp", Location: "Merzouga", PriceLabel: "$120 person", IsNew: false, PhotoURL: img("photo-1509316785289-025f5b846b35")},
		{Slug: "fjord-kayak-tour", Title: "Fjord kayak tour", Location: "Bergen", PriceLabel: "$95 person", IsNew: false, PhotoURL: img("photo-1544551763-46a013bb70d5")},
	}
	if err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(&experiences).Error; err != nil {
		return err
	}

	journal := []models.JournalPost{
		{Slug: "best-time-to-visit-the-greek-islands", Title: "Best time to visit the Greek islands", PublishedOn: "Aug 12, 2026", Excerpt: "Shoulder-season crowds are thinner and the light is better for photos.", PhotoURL: img("photo-1519046904884-53103b34b206")},
		{Slug: "packing-light-for-a-two-week-trip", Title: "Packing light for a two-week trip", PublishedOn: "Jul 28, 2026", Excerpt: "One carry-on, three outfits you can mix, and a packable rain shell.", PhotoURL: img("photo-1553531384-cc64ac80f931")},
		{Slug: "inside-our-kyoto-small-group-trail", Title: "Inside our Kyoto small-group trail", PublishedOn: "Jul 9, 2026", Excerpt: "Why we cap this trip at eight travelers and start before sunrise.", PhotoURL: img("photo-1528164344705-47542687000d")},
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
// tour row (keyed by slug), and seeds the review pool once. Runs on every
// boot so the seed stays the source of truth for catalog content in dev.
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
			// keep the deprecated columns filled until the frontend stops reading them
			"title":      c.title,
			"country":    c.country,
			"group_type": c.groupType,
		}
		if err := db.Model(&models.Tour{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return err
		}
	}

	var reviewCount int64
	if err := db.Model(&models.Review{}).Count(&reviewCount).Error; err != nil {
		return err
	}
	if reviewCount == 0 {
		for _, r := range rows {
			batch := reviewsForTour(r.ID)
			if err := db.Create(&batch).Error; err != nil {
				return err
			}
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
