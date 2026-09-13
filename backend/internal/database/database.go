// Package database opens the Postgres connection and runs migrations + seed.
package database

import (
	"github.com/technovizor/travel-agency/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open connects to Postgres using the given DSN / URL.
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Warn),
		DisableForeignKeyConstraintWhenMigrating: false,
	})
}

// Migrate applies the GORM schema for every model.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(models.AllModels()...); err != nil {
		return err
	}
	if err := dropDeprecatedColumns(db); err != nil {
		return err
	}
	return addBookingUniqueIndex(db)
}

// addBookingUniqueIndex stops a double-click or retried submit from creating
// duplicate bookings for the same client/tour/date. Partial indexes aren't
// expressible via GORM struct tags, so this runs explicitly; cancelled
// bookings are excluded so a client can still rebook after cancelling.
func addBookingUniqueIndex(db *gorm.DB) error {
	return db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS ux_bookings_client_tour_date
		ON bookings (client_id, tour_id, start_date)
		WHERE status <> 'cancelled'`).Error
}

// dropDeprecatedColumns removes columns no longer read by any handler or the
// frontend: the read-fallback string columns from the i18n migration (title,
// country, groupType, ...) that used to duplicate the "en" translations
// JSONB, and clients.email_verified/verification_token from the never-built
// email-verification feature (set on register, never checked anywhere -
// there was no verify endpoint or email send to check against). AutoMigrate
// only adds columns, never drops them, so this runs explicitly; DROP COLUMN
// IF EXISTS makes it a no-op after the first boot post-migration.
func dropDeprecatedColumns(db *gorm.DB) error {
	stmts := []string{
		`ALTER TABLE tours DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS country, DROP COLUMN IF EXISTS group_type`,
		`ALTER TABLE experiences DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS location, DROP COLUMN IF EXISTS price_label`,
		`ALTER TABLE journal_posts DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS published_on, DROP COLUMN IF EXISTS excerpt`,
		`ALTER TABLE clients DROP COLUMN IF EXISTS email_verified, DROP COLUMN IF EXISTS verification_token`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}
