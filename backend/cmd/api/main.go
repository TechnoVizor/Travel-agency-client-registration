// Command api runs the Travel Agency REST API.
package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/config"
	"github.com/technovizor/travel-agency/internal/currency"
	"github.com/technovizor/travel-agency/internal/database"
	"github.com/technovizor/travel-agency/internal/httpapi"
	"github.com/technovizor/travel-agency/internal/viator"
)

// safeGo runs fn in its own goroutine with a recover, so a panic in a
// background job can't take the whole process down with it. Both jobs below
// depend on external, untrusted responses (Viator, the ECB feed) - a
// malformed one should log and move on, not kill the HTTP server serving
// live traffic alongside them.
func safeGo(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("panic in %s: %v\n%s", name, r, debug.Stack())
			}
		}()
		fn()
	}()
}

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
	safeGo("viator-sync", func() {
		if err := database.SyncViatorTours(db, viatorClient); err != nil {
			log.Printf("viator tour sync: %v", err)
		}
	})
	// Then once a day: a tour is only re-fetched when it is older than a week
	// (see viatorRefreshAfter), so the daily pass is usually free.
	safeGo("viator-refresh-loop", func() {
		for range time.Tick(24 * time.Hour) {
			if err := database.SyncViatorTours(db, viatorClient); err != nil {
				log.Printf("viator tour sync: %v", err)
			}
		}
	})
	// Exchange rates: one quick ECB fetch, non-fatal. A failed fetch leaves
	// the last-known table in place (empty only on a first boot with no net).
	safeGo("exchange-rate-refresh", func() {
		if err := currency.Refresh(context.Background(), db); err != nil {
			log.Printf("exchange-rate refresh: %v", err)
		}
	})

	srv := httpapi.NewServer(db, auth.NewIssuer(cfg.JWTSecret), httpapi.ExternalAPIs{
		ViatorAPIKey:       cfg.ViatorAPIKey,
		ViatorBaseURL:      cfg.ViatorBaseURL,
		GeoapifyAPIKey:     cfg.GeoapifyAPIKey,
		GoogleClientID:     cfg.GoogleClientID,
		GoogleClientSecret: cfg.GoogleClientSecret,
		TurnstileSecretKey: cfg.TurnstileSecretKey,
		SiteURL:            cfg.WebOrigin,
	})
	handler := srv.Router(cfg.WebOrigin)

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("API listening on :%s", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// Wait for the deploy/compose to ask us to stop, then drain in-flight
	// requests (e.g. an in-progress avatar upload) instead of cutting
	// them off mid-response.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}
