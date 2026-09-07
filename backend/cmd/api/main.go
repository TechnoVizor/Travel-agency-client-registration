// Command api runs the Travel Agency REST API.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/config"
	"github.com/technovizor/travel-agency/internal/database"
	"github.com/technovizor/travel-agency/internal/httpapi"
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
	log.Println("database ready")

	if *seedOnly {
		return
	}

	srv := httpapi.NewServer(db, auth.NewIssuer(cfg.JWTSecret), httpapi.ExternalAPIs{
		ViatorAPIKey:  cfg.ViatorAPIKey,
		ViatorBaseURL: cfg.ViatorBaseURL,
		StayAPIKey:    cfg.StayAPIKey,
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
