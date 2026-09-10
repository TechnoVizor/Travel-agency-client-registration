// Package config loads runtime configuration from the environment.
package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// devJWTSecret is the fallback used when JWT_SECRET is unset. It is a known
// constant, so tokens signed with it are forgeable - only acceptable locally.
const devJWTSecret = "dev-secret-change-me"

// Config is the resolved runtime configuration.
type Config struct {
	DatabaseURL    string
	JWTSecret      string
	Port           string
	AdminPort      string
	WebOrigin      string
	ViatorAPIKey   string
	ViatorBaseURL  string
	GeoapifyAPIKey string
}

// Load reads a local .env file if present, then resolves config from the
// environment with sensible development defaults.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		DatabaseURL: env("DATABASE_URL", "postgres://travel:travel@localhost:5432/travel_agency?sslmode=disable"),
		JWTSecret:   jwtSecret(),
		Port:        env("PORT", "8080"),
		AdminPort:   env("ADMIN_PORT", "9033"),
		WebOrigin:   env("WEB_ORIGIN", "http://localhost:3000"),
		// Sandbox by default - point VIATOR_BASE_URL at
		// https://api.viator.com/partner for production.
		ViatorAPIKey:  os.Getenv("VIATOR_API_KEY"),
		ViatorBaseURL: env("VIATOR_BASE_URL", "https://api.sandbox.viator.com/partner"),
		// Geoapify Places (hotels) - geoapify.com, free-tier key.
		GeoapifyAPIKey: os.Getenv("GEOAPIFY_API_KEY"),
	}
}

// jwtSecret resolves JWT_SECRET and shouts if it is missing or still the known
// dev value, since either leaves issued tokens trivially forgeable.
func jwtSecret() string {
	v := os.Getenv("JWT_SECRET")
	if v == "" || v == devJWTSecret {
		log.Println("WARNING: JWT_SECRET is unset or the known dev value - issued tokens are forgeable. Set a strong JWT_SECRET for any non-local deployment.")
		return devJWTSecret
	}
	return v
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
