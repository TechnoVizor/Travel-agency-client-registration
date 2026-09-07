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
	return widenReviewRating(db)
}

// widenReviewRating converts reviews.rating from its original integer column
// to numeric(2,1) so half-star ratings (4.5) can be stored. AutoMigrate's
// column type-diffing is version-sensitive, so this makes the change
// deterministic; the guard turns it into a no-op once converted.
func widenReviewRating(db *gorm.DB) error {
	const stmt = `
DO $$
BEGIN
  IF (
    SELECT data_type FROM information_schema.columns
    WHERE table_name = 'reviews' AND column_name = 'rating'
  ) IS DISTINCT FROM 'numeric' THEN
    ALTER TABLE reviews
      ALTER COLUMN rating TYPE numeric(2,1) USING rating::numeric(2,1);
  END IF;
END $$;`
	return db.Exec(stmt).Error
}

// dropDeprecatedColumns removes the read-fallback string columns that used
// to duplicate the "en" translations JSONB (title, country, groupType, ...)
// now that every handler and the frontend read exclusively through
// Translations. AutoMigrate only adds columns, never drops them, so this
// runs explicitly; DROP COLUMN IF EXISTS makes it a no-op after the first
// boot post-migration.
func dropDeprecatedColumns(db *gorm.DB) error {
	stmts := []string{
		`ALTER TABLE tours DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS country, DROP COLUMN IF EXISTS group_type`,
		`ALTER TABLE experiences DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS location, DROP COLUMN IF EXISTS price_label`,
		`ALTER TABLE journal_posts DROP COLUMN IF EXISTS title, DROP COLUMN IF EXISTS published_on, DROP COLUMN IF EXISTS excerpt`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	return nil
}
