// Command api runs the Travel Agency REST API.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/config"
	"github.com/technovizor/travel-agency/internal/currency"
	"github.com/technovizor/travel-agency/internal/database"
	"github.com/technovizor/travel-agency/internal/httpapi"
	"github.com/technovizor/travel-agency/internal/viator"
)

func main() {
	seedOnly := flag.Bool("seed-only", false, "run migrations + seed, then exit")
	flag.Parse()

	cfg := config.Load()

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		log.Fatalf("seed: %v", err)
	}
	viatorClient := viator.NewClient(cfg.ViatorAPIKey, cfg.ViatorBaseURL)

	if *seedOnly {
		if err := database.SyncViatorTours(db, viatorClient); err != nil {
			log.Fatalf("viator tour sync: %v", err)
		}
		if err := currency.Refresh(context.Background(), db); err != nil {
			log.Fatalf("exchange-rate refresh: %v", err)
		}
		log.Println("database ready")
		return
	}

	log.Println("database ready")
	// Runs in the background rather than blocking startup: with dozens of
	// cities configured, a cold-start sync can take minutes (rate-limited
	// calls to Viator), which is far longer than the health check's
	// patience. A boot that's already synced skips the network entirely and
	// finishes in well under a second either way.
	go func() {
		if err := database.SyncViatorTours(db, viatorClient); err != nil {
			log.Printf("viator tour sync: %v", err)
		}
	}()
	// Exchange rates: one quick ECB fetch, non-fatal. A failed fetch leaves
	// the last-known table in place (empty only on a first boot with no net).
	go func() {
		if err := currency.Refresh(context.Background(), db); err != nil {
			log.Printf("exchange-rate refresh: %v", err)
		}
	}()

	srv := httpapi.NewServer(db, auth.NewIssuer(cfg.JWTSecret), httpapi.ExternalAPIs{
		ViatorAPIKey:   cfg.ViatorAPIKey,
		ViatorBaseURL:  cfg.ViatorBaseURL,
		GeoapifyAPIKey: cfg.GeoapifyAPIKey,
		SiteURL:        cfg.WebOrigin,
	})
	handler := srv.Router(cfg.WebOrigin)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("API listening on :%s", cfg.Port)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
