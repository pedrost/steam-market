package repository

import (
	"context"

	"github.com/pedrost/steam-market/listings-api/internal/database"
	"github.com/pedrost/steam-market/listings-api/internal/entity"
)

type ListingRepository interface {
	Create(ctx context.Context, listing *entity.ListingModel) error
	GetByID(ctx context.Context, id string) (*entity.ListingModel, error)
	Update(ctx context.Context, listing *entity.ListingModel) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*entity.ListingModel, error)
	GetByItemID(ctx context.Context, itemID int, marketHashName string) ([]*entity.ListingModel, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entity.ListingModel, error)
	GetTrending(ctx context.Context, limit int) ([]*entity.ListingModel, error)
	GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*entity.ListingModel, error)
	GetByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*entity.ListingModel, error)
	Count(ctx context.Context) (int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
}

func NewListingRepository(db database.Database) ListingRepository {
	database := db.DB()
	return NewSQLListingRepository(database)
}
