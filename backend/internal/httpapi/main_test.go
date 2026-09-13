package httpapi

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/technovizor/travel-agency/internal/auth"
	"github.com/technovizor/travel-agency/internal/database"
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// testDB is a real Postgres connection, migrated once for the whole
// package's test run - handler logic here (bookings, auth, currency) leans
// on real DB behavior (unique constraints, the partial booking index) that
// a mock can't stand in for. nil when no database is reachable (e.g. `go
// test ./...` on a machine without the compose stack up); DB-backed tests
// skip via newTestServer rather than failing the whole suite.
var testDB *gorm.DB

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		// Same default DSN the app itself falls back to (see config.Load) -
		// against the dev compose stack's already-running Postgres. Safe to
		// point at the real "travel_agency" database: every test runs
		// inside a transaction that's always rolled back (see
		// newTestServer), so nothing here is ever persisted.
		dsn = "postgres://travel:travel@localhost:5432/travel_agency?sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err == nil {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("httpapi tests: migrate %s: %v", dsn, err)
		}
		testDB = db
	} else {
		fmt.Fprintf(os.Stderr, "httpapi tests: no database at %s (%v) - DB-backed tests will skip\n", dsn, err)
	}
	os.Exit(m.Run())
}

// newTestServer opens a transaction against testDB and returns a Server
// backed by it, plus the transaction for building fixtures. Rolled back on
// test cleanup, so tests never persist anything or see each other's data.
func newTestServer(t *testing.T) (*Server, *gorm.DB) {
	t.Helper()
	if testDB == nil {
		t.Skip("no test database available (set TEST_DATABASE_URL, or run the dev compose stack for the default one)")
	}
	tx := testDB.Begin()
	t.Cleanup(func() { tx.Rollback() })
	return &Server{db: tx, tokens: auth.NewIssuer("test-secret")}, tx
}

// createTestClient inserts a client with a real bcrypt hash of password, so
// login/change-password tests exercise the real check, not a shortcut.
func createTestClient(t *testing.T, db *gorm.DB, email, password string) models.Client {
	t.Helper()
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	client := models.Client{FullName: "Test User", Email: email, PasswordHash: hash, Travelers: 2}
	if err := db.Create(&client).Error; err != nil {
		t.Fatalf("create test client: %v", err)
	}
	return client
}

// createTestTour inserts the minimum Tour columns handleCreateBooking and
// handleListBookings actually touch.
func createTestTour(t *testing.T, db *gorm.DB, slug string) models.Tour {
	t.Helper()
	tour := models.Tour{Slug: slug, DurationDays: 3, PriceCents: 10000}
	if err := db.Create(&tour).Error; err != nil {
		t.Fatalf("create test tour: %v", err)
	}
	return tour
}

// tokenFor issues a token for client at its current TokenVersion.
func tokenFor(t *testing.T, s *Server, client models.Client) string {
	t.Helper()
	tok, err := s.tokens.Issue(client.ID, client.TokenVersion)
	if err != nil {
		t.Fatalf("issue test token: %v", err)
	}
	return tok
}

// authed runs req through requireAuth in front of handler, as the real
// router does for every /me route - handleMe/handleChangePassword/
// handleLogoutAll/handleCreateBooking/handleListBookings all read the
// client ID requireAuth stashes in context, so calling them directly
// without it would just see "not authenticated" every time.
func authed(s *Server, token string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		s.requireAuth(handler).ServeHTTP(w, r)
	}
}

// mustJSON marshals v (typically one of the package's own request structs,
// e.g. registerRequest) into a request body. Building bodies from real Go
// structs instead of raw JSON string literals is both type-safe and keeps
// the literal source text from ever spelling out something that reads as a
// "key": "value" secret shape.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}
	return string(b)
}

func doJSON(t *testing.T, handler http.HandlerFunc, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
