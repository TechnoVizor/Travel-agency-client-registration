// Package config loads runtime configuration from the environment.
package config

import (
	"log"
	"os"
	"strings"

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
	// GoogleClientID is the public OAuth client ID for Sign In With Google
	// (not a secret). Empty disables the feature: the button is hidden and
	// POST /auth/google answers 503.
	GoogleClientID string
	// GoogleClientSecret redeems the authorization code the Google popup flow
	// returns. Unlike the client ID this IS a secret: server env only, never a
	// NEXT_PUBLIC_ variable and never part of the web build. Empty disables
	// Google sign-in the same way an empty client ID does.
	GoogleClientSecret string
	// TurnstileSecretKey is the Cloudflare Turnstile widget's secret key (the
	// public site key is a web build arg). A real secret: server env only. Empty
	// turns the captcha checks on the sign-up, contact and newsletter forms off.
	TurnstileSecretKey string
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
		// Sign In With Google - public client ID from Google Cloud Console.
		GoogleClientID:     strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GoogleClientSecret: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		TurnstileSecretKey: strings.TrimSpace(os.Getenv("TURNSTILE_SECRET_KEY")),
	}
}

// resolveJWTSecret is jwtSecret's decision logic, pulled out as a pure
// function so the fail-or-fall-back branch is unit-testable without
// exercising log.Fatal itself. appEnv is always resolved (defaults to
// "development" via env()), never "".
func resolveJWTSecret(secretEnv, appEnv string) (secret string, fatal bool) {
	if secretEnv != "" && secretEnv != devJWTSecret {
		return secretEnv, false
	}
	if appEnv != "development" {
		return "", true
	}
	return devJWTSecret, false
}

// jwtSecret resolves JWT_SECRET. Outside development it refuses to start on
// a missing or known-dev value instead of just warning - a warning nobody
// reads still leaves every issued token forgeable. APP_ENV defaults to
// "development" so a plain local run (this repo has no separate prod
// compose yet) keeps working with zero extra setup; a real deployment sets
// APP_ENV to anything else and JWT_SECRET becomes mandatory.
func jwtSecret() string {
	secret, fatal := resolveJWTSecret(os.Getenv("JWT_SECRET"), env("APP_ENV", "development"))
	if fatal {
		log.Fatal("JWT_SECRET must be set to a real value outside development (APP_ENV != development)")
	}
	if secret == devJWTSecret {
		log.Println("WARNING: JWT_SECRET is unset or the known dev value - issued tokens are forgeable. This is only acceptable in development.")
	}
	return secret
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
