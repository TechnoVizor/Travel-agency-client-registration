package adminpanel

import (
	"os"
	"testing"

	"github.com/technovizor/travel-agency/internal/auth"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// The stock GoAdmin hash must be recognised as "admin", otherwise the rotation
// above silently never fires.
func TestStockGoAdminHashIsAdmin(t *testing.T) {
	const stock = "$2a$10$YYuTYVKbDlj6OyIGDIDVZuiq7cIqHa6JfH2fRvb0AIlYCKd8OypM."
	if !auth.CheckPassword(stock, "admin") {
		t.Fatal("seeded admin hash no longer matches the password admin; update the check or the migration")
	}
}

func TestRotateDefaultAdminPassword(t *testing.T) {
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
	const stock = "$2a$10$YYuTYVKbDlj6OyIGDIDVZuiq7cIqHa6JfH2fRvb0AIlYCKd8OypM."
	if err := tx.Exec("UPDATE goadmin_users SET password = ? WHERE username = 'admin'", stock).Error; err != nil {
		t.Skip("goadmin_users not available")
	}

	t.Setenv("ALLOW_DEFAULT_ADMIN_PASSWORD", "1")
	RotateDefaultAdminPassword(tx)
	var got string
	tx.Raw("SELECT password FROM goadmin_users WHERE username = 'admin'").Scan(&got)
	if got != stock {
		t.Fatal("rotation ran although ALLOW_DEFAULT_ADMIN_PASSWORD=1")
	}

	t.Setenv("ALLOW_DEFAULT_ADMIN_PASSWORD", "0")
	RotateDefaultAdminPassword(tx)
	tx.Raw("SELECT password FROM goadmin_users WHERE username = 'admin'").Scan(&got)
	if got == stock || auth.CheckPassword(got, "admin") {
		t.Fatal("default admin password was not rotated")
	}

	// A password that is no longer the default must be left alone.
	before := got
	RotateDefaultAdminPassword(tx)
	tx.Raw("SELECT password FROM goadmin_users WHERE username = 'admin'").Scan(&got)
	if got != before {
		t.Fatal("a non-default admin password was changed")
	}
}
