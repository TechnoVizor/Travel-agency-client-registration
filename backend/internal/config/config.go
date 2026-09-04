// Package config loads runtime configuration from the environment.
package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config is the resolved runtime configuration.
type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	AdminPort   string
	WebOrigin   string
}

// Load reads a local .env file if present, then resolves config from the
// environment with sensible development defaults.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		DatabaseURL: env("DATABASE_URL", "postgres://travel:travel@localhost:5432/travel_agency?sslmode=disable"),
		JWTSecret:   env("JWT_SECRET", "dev-secret-change-me"),
		Port:        env("PORT", "8080"),
		AdminPort:   env("ADMIN_PORT", "9033"),
		WebOrigin:   env("WEB_ORIGIN", "http://localhost:3000"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
