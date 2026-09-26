package adminpanel

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"

	"github.com/technovizor/travel-agency/internal/auth"
	"gorm.io/gorm"
)

// RotateDefaultAdminPassword replaces GoAdmin's stock login (admin / admin,
// seeded by migrations/0001_goadmin_postgres.sql so a fresh clone works) with a
// random password. On a reachable environment that login is an open door to
// every client's personal data, so this runs on every start and is only
// switched off for throwaway dev boxes with ALLOW_DEFAULT_ADMIN_PASSWORD=1.
// The new password is printed once to the container log.
func RotateDefaultAdminPassword(db *gorm.DB) {
	if os.Getenv("ALLOW_DEFAULT_ADMIN_PASSWORD") == "1" {
		return
	}
	var hash string
	if err := db.Raw("SELECT password FROM goadmin_users WHERE username = 'admin' ORDER BY id LIMIT 1").Scan(&hash).Error; err != nil || hash == "" {
		return
	}
	if !auth.CheckPassword(hash, "admin") {
		return
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		log.Printf("admin password rotation skipped, no entropy: %v", err)
		return
	}
	password := hex.EncodeToString(raw)
	newHash, err := auth.HashPassword(password)
	if err != nil {
		log.Printf("admin password rotation failed: %v", err)
		return
	}
	res := db.Exec("UPDATE goadmin_users SET password = ? WHERE username = 'admin' AND password = ?", newHash, hash)
	if res.Error != nil || res.RowsAffected == 0 {
		log.Printf("admin password rotation failed: %v", res.Error)
		return
	}
	log.Printf("SECURITY: the admin panel still had the default password. Replaced it. New password for user 'admin' (printed once, store it now): %s", password)
}
