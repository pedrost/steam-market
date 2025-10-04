package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/pedrost/steam-market/listings-api/internal/domain"
)

type ListingModel struct {
	ID             string    `json:"id" db:"id"`
	ItemID         int       `json:"app_id" db:"app_id"`
	MarketHashName string    `json:"market_hash_name" db:"market_hash_name"`
	UserID         string    `json:"user_id" db:"user_id"`
	Price          float64   `json:"price" db:"price"`
	Currency       string    `json:"currency" db:"currency"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

func NewListingModel(itemID int, marketHashName, userID string, price float64, currency string) (*ListingModel, error) {
	listing := &ListingModel{
		ID:             uuid.New().String(),
		ItemID:         itemID,
		MarketHashName: marketHashName,
		UserID:         userID,
		Price:          price,
		Currency:       currency,
		Status:         domain.ListingStatusActive,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := listing.ToDomain().Validate(); err != nil {
		return nil, err
	}
	return listing, nil
}

// ---- Mapping ----

func (l *ListingModel) ToDomain() *domain.Listing {
	return &domain.Listing{
		ID:             l.ID,
		ItemID:         l.ItemID,
		MarketHashName: l.MarketHashName,
		UserID:         l.UserID,
		Price:          l.Price,
		Currency:       l.Currency,
		Status:         l.Status,
	}
}
