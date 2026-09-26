package database

import (
	"fmt"
	"os"
	"testing"

	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestPruneSandboxTours(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://travel:travel@localhost:5432/travel_agency?sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skip("no test database available")
	}
	tx := db.Begin()
	defer tx.Rollback()

	// Work on temp copies of the tables the prune touches. They shadow the real
	// ones for this transaction only, so real rows (a dev database already holds
	// sandbox tours) are never candidates and no locks are taken on tables that
	// another package's test may be migrating at the same time.
	for _, table := range []string{"tours", "clients", "wishlist_items", "bookings", "trip_history"} {
		if err := tx.Exec(fmt.Sprintf("CREATE TEMP TABLE %s (LIKE public.%s INCLUDING ALL) ON COMMIT DROP", table, table)).Error; err != nil {
			t.Skipf("cannot shadow %s (schema missing?): %v", table, err)
		}
	}

	const sandbox = "https://shop.live.rc.viator.com/tours/x?pid=P1"
	const live = "https://www.viator.com/tours/x?pid=P1"
	mk := func(slug, url string) models.Tour {
		tour := models.Tour{Slug: slug, DurationDays: 1, PriceCents: 100, BookingURL: url}
		if err := tx.Create(&tour).Error; err != nil {
			t.Skipf("cannot create tour (schema missing?): %v", err)
		}
		return tour
	}
	seenSandbox := mk("prune-test-seen-sandbox", sandbox)     // re-synced this run: keep
	unseenSandbox := mk("prune-test-unseen-sandbox", sandbox) // leftover test data: delete
	referenced := mk("prune-test-referenced", sandbox)        // a legacy booking points at it: keep
	unseenLive := mk("prune-test-unseen-live", live)          // real product, just not in this run: keep

	client := models.Client{FullName: "Prune Test", Email: "prune-test@example.com", PasswordHash: "x", Travelers: 2}
	if err := tx.Create(&client).Error; err != nil {
		t.Skipf("cannot create client: %v", err)
	}
	if err := tx.Create(&models.WishlistItem{ClientID: client.ID, TourID: unseenSandbox.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Create(&models.Booking{ClientID: client.ID, TourID: referenced.ID, Travelers: 1, StartDate: "2026-12-01", Status: "cancelled"}).Error; err != nil {
		t.Fatal(err)
	}

	seen := map[string]bool{seenSandbox.Slug: true}
	if err := pruneSandboxTours(tx, seen); err != nil {
		t.Fatal(err)
	}
	var n int64
	tx.Model(&models.Tour{}).Where("slug = ?", unseenSandbox.Slug).Count(&n)
	if n != 1 {
		t.Fatal("pruned although the live sync produced too few tours (guard failed)")
	}

	for i := 0; i < minLiveTours; i++ {
		seen[fmt.Sprintf("prune-test-live-%d", i)] = true
	}
	if err := pruneSandboxTours(tx, seen); err != nil {
		t.Fatal(err)
	}
	count := func(slug string) int64 {
		var c int64
		tx.Model(&models.Tour{}).Where("slug = ?", slug).Count(&c)
		return c
	}
	if count(unseenSandbox.Slug) != 0 {
		t.Error("leftover sandbox tour was not pruned")
	}
	for _, keep := range []models.Tour{seenSandbox, referenced, unseenLive} {
		if count(keep.Slug) != 1 {
			t.Errorf("%s was pruned but must be kept", keep.Slug)
		}
	}
	var w int64
	tx.Model(&models.WishlistItem{}).Where("tour_id = ?", unseenSandbox.ID).Count(&w)
	if w != 0 {
		t.Error("wishlist entry of a pruned tour was left behind")
	}
}
