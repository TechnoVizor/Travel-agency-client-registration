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
	return db.AutoMigrate(models.AllModels()...)
}
