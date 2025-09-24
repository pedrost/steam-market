// steam-market/listings-api/internal/repository/listing_repository.go
package repository

import (
	"context"

	"github.com/pedrost/steam-market/listings-api/internal/entity"
)

type ListingRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, listing *entity.Listing) error
	GetByID(ctx context.Context, id string) (*entity.Listing, error)
	Update(ctx context.Context, listing *entity.Listing) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, limit, offset int) ([]*entity.Listing, error)
	GetByItemID(ctx context.Context, appID int, marketHashName string) ([]*entity.Listing, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entity.Listing, error)
	GetTrending(ctx context.Context, limit int) ([]*entity.Listing, error)

	// Business operations
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*entity.Listing, error)
	GetByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*entity.Listing, error)

	// Aggregate operations
	Count(ctx context.Context) (int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
}
