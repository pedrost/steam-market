package service

import (
	"context"

	"github.com/pedrost/steam-market/listings-api/internal/entity"
)

type ListingService interface {
	CreateListing(ctx context.Context, req *entity.CreateListingRequest, userID string) (*entity.Listing, error)
	GetListing(ctx context.Context, id string) (*entity.Listing, error)
	UpdateListing(
		ctx context.Context,
		id string,
		req *entity.UpdateListingRequest,
		userID string,
	) (*entity.Listing, error)
	DeleteListing(ctx context.Context, id string, userID string) error

	GetListings(ctx context.Context, limit, offset int) ([]*entity.Listing, int64, error)
	GetListingsByItem(ctx context.Context, itemID int, marketHashName string) ([]*entity.Listing, error)
	SearchListings(ctx context.Context, query string, limit, offset int) ([]*entity.Listing, int64, error)
	GetTrendingListings(ctx context.Context, limit int) ([]*entity.Listing, error)

	GetUserListings(ctx context.Context, userID string, limit, offset int) ([]*entity.Listing, error)
	MarkListingAsSold(ctx context.Context, id string, userID string) error
}
