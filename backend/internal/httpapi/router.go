// Package httpapi wires the REST API routes onto a chi router.
package httpapi

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/turnstile"
	"github.com/technovizor/travel-agency/internal/viator"
	"gorm.io/gorm"
)

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	db     *gorm.DB
	tokens *auth.Issuer
	viator *viator.Client
	hotels *hotelsClient
	google *auth.GoogleVerifier // nil when GOOGLE_CLIENT_ID is unset
	// googleCode is nil unless both GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET
	// are set; without it POST /auth/google answers 503.
	googleCode *auth.GoogleCodeExchanger
	// turnstile is nil when TURNSTILE_SECRET_KEY is unset: no captcha checks.
	turnstile *turnstile.Verifier
	siteURL   string // public site origin, for QR/canonical links
}

// ExternalAPIs collects the credentials for third-party integrations. Any
// field may be left empty - the handlers backed by that integration respond
// 503 until it's configured, rather than failing the whole server.
type ExternalAPIs struct {
	ViatorAPIKey   string
	ViatorBaseURL  string
	GeoapifyAPIKey string
	GoogleClientID string
	// GoogleClientSecret is a real secret (see config.Config).
	GoogleClientSecret string
	// TurnstileSecretKey is the Cloudflare Turnstile widget's secret key, a real
	// secret (see config.Config). Empty turns the captcha checks off.
	TurnstileSecretKey string
	SiteURL            string
}

// NewServer builds a Server.
func NewServer(db *gorm.DB, tokens *auth.Issuer, ext ExternalAPIs) *Server {
	var google *auth.GoogleVerifier
	var googleCode *auth.GoogleCodeExchanger
	if ext.GoogleClientID != "" {
		google = auth.NewGoogleVerifier(ext.GoogleClientID, auth.GoogleJWKSURL)
		if ext.GoogleClientSecret != "" {
			googleCode = auth.NewGoogleCodeExchanger(ext.GoogleClientID, ext.GoogleClientSecret, auth.GoogleTokenURL)
		} else {
			log.Println("GOOGLE_CLIENT_ID is set but GOOGLE_CLIENT_SECRET is not: Google sign-in stays disabled (POST /auth/google answers 503)")
		}
	}
	var ts *turnstile.Verifier
	if ext.TurnstileSecretKey != "" {
		ts = turnstile.New(ext.TurnstileSecretKey, turnstile.VerifyURL)
	} else {
		log.Println("TURNSTILE_SECRET_KEY is not set: captcha checks on the public forms are disabled")
	}
	return &Server{
		db:         db,
		tokens:     tokens,
		viator:     viator.NewClient(ext.ViatorAPIKey, ext.ViatorBaseURL),
		hotels:     newHotelsClient(ext.GeoapifyAPIKey),
		google:     google,
		googleCode: googleCode,
		turnstile:  ts,
		siteURL:    strings.TrimRight(ext.SiteURL, "/"),
	}
}

// Router returns the fully wired HTTP handler.
func (s *Server) Router(webOrigin string) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{webOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/api/v1/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Serves avatars uploaded via POST /api/v1/me/avatar. Lives at the root,
	// matching the admin service's own /uploads/ convention.
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.With(rateLimitMiddleware(registerIPLimiter, authAttemptCooldown)).Post("/register", s.handleRegister)
			r.With(rateLimitMiddleware(loginIPLimiter, authAttemptCooldown)).Post("/login", s.handleLogin)
			r.With(rateLimitMiddleware(googleIPLimiter, googleAttemptCooldown)).Post("/google", s.handleGoogleLogin)
			r.With(s.requireAuth).Get("/me", s.handleMe)
		})

		r.Route("/me", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Post("/avatar", s.handleUploadAvatar)
			r.Delete("/avatar", s.handleResetAvatar)
			r.Put("/password", s.handleChangePassword)
			r.Post("/logout-all", s.handleLogoutAll)
			r.Get("/wishlist", s.handleListWishlist)
			r.Post("/wishlist/{tourID}", s.handleAddWishlistItem)
			r.Delete("/wishlist/{tourID}", s.handleRemoveWishlistItem)
			r.Get("/trips", s.handleListTrips)
			r.Post("/bookings", s.handleCreateBooking)
			r.Get("/bookings", s.handleListBookings)
			r.Post("/bookings/{bookingID}/cancel", s.handleCancelBooking)
		})

		r.Get("/tours", s.handleListTours)
		r.Get("/tours/{slug}", s.handleGetTour)
		r.Get("/tours/{slug}/postcard.pdf", s.handleTourPostcard)
		r.Get("/experiences", s.handleListExperiences)
		r.Get("/journal", s.handleListJournal)
		r.Get("/cities/{city}/summary", s.handleCitySummary)
		r.Get("/cities/{city}/experiences", s.handleCityExperiences)
		r.Get("/cities/{city}/hotels", s.handleCityHotels)
		r.Get("/hotels/{hotelID}/redirect", s.handleHotelRedirect)

		r.Get("/i18n/locales", s.handleLocales)
		r.Get("/messages/{locale}", s.handleMessages)
		r.Get("/exchange-rates", s.handleExchangeRates)

		r.Post("/inquiries", s.handleCreateInquiry)
		r.Post("/newsletter", s.handleCreateNewsletterSubscriber)
	})

	return r
}
