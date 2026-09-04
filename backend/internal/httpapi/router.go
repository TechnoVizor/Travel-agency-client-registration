// Package httpapi wires the REST API routes onto a chi router.
package httpapi

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/technovizor/travel-agency/internal/auth"
	"gorm.io/gorm"
)

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	db     *gorm.DB
	tokens *auth.Issuer
}

// NewServer builds a Server.
func NewServer(db *gorm.DB, tokens *auth.Issuer) *Server {
	return &Server{db: db, tokens: tokens}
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

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", s.handleRegister)
			r.Post("/login", s.handleLogin)
			r.With(s.requireAuth).Get("/me", s.handleMe)
		})

		r.Get("/tours", s.handleListTours)
		r.Get("/tours/{slug}", s.handleGetTour)
		r.Get("/experiences", s.handleListExperiences)
		r.Get("/journal", s.handleListJournal)

		r.Post("/inquiries", s.handleCreateInquiry)
	})

	return r
}
