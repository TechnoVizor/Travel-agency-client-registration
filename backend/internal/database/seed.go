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
	// Tour rows themselves come from SyncViatorTours (cmd/api/main.go, after
	// this runs) - real Viator products, not hand-typed fixtures.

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
