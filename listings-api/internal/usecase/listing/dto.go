package listing

import (
	"github.com/pedrost/steam-market/listings-api/internal/domain"
	"github.com/pedrost/steam-market/listings-api/internal/http"
)

// ListingsResponse paginated response for listings
// @Description Paginated list of listings
type ListingsResponse struct {
	Data       []domain.Listing       `json:"data"`
	Pagination http.PaginatedResponse `json:"pagination"`
} // @name ListingsResponse

// CreateListingRequest request body for creating listings.
// @Description Request payload for creating a new listing.
type CreateListingRequest struct {
	ItemID         int     `json:"app_id" validate:"required,min=1"`
	MarketHashName string  `json:"market_hash_name" validate:"required,min=1"`
	Price          float64 `json:"price" validate:"required,min=0.01"`
	Currency       string  `json:"currency" validate:"required,len=3"`
} // @name CreateListingRequest

// UpdateListingRequest request body for updating listings.
// @Description Request payload for updating an existing listing.
type UpdateListingRequest struct {
	Price  *float64 `json:"price,omitempty" validate:"omitempty,min=0.01"`
	Status *string  `json:"status,omitempty" validate:"omitempty,oneof=active cancelled"`
} // @name UpdateListingRequest
