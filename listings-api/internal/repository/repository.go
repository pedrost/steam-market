// steam-market/listings-api/internal/repository/repository.go
package repository

import (
	"github.com/pedrost/steam-market/listings-api/internal/database"
)

// NewListingRepository creates a new listing repository based on the database type
func NewListingRepository(db database.Database) ListingRepository {
	// Get the underlying SQL database connection
	sqlDB := db.DB()

	// Create PostgreSQL implementation
	return NewPostgresListingRepository(sqlDB)
}
