package entity

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Listing represents a Steam market listing.
// @Description Steam marketplace listing entity.
type Listing struct {
	ID             string    `json:"id" db:"id"`
	ItemID         int       `json:"app_id" db:"app_id"`
	MarketHashName string    `json:"market_hash_name" db:"market_hash_name"`
	UserID         string    `json:"user_id" db:"user_id"`
	Price          float64   `json:"price" db:"price"`
	Currency       string    `json:"currency" db:"currency"`
	Status         string    `json:"status" db:"status"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
} // @name Listing

const (
	StatusActive    = "active"
	StatusSold      = "sold"
	StatusCancelled = "cancelled"
)

var (
	ErrInvalidID             = errors.New("invalid listing ID")
	ErrInvalidItemID         = errors.New("invalid app ID")
	ErrInvalidMarketHashName = errors.New("market hash name cannot be empty")
	ErrInvalidUserID         = errors.New("invalid user ID")
	ErrInvalidPrice          = errors.New("price must be greater than 0")
	ErrInvalidCurrency       = errors.New("invalid currency")
	ErrInvalidStatus         = errors.New("invalid listing status")
)

func NewListing(itemID int, marketHashName, userID string, price float64, currency string) (*Listing, error) {
	listing := &Listing{
		ID:             uuid.New().String(),
		ItemID:         itemID,
		MarketHashName: marketHashName,
		UserID:         userID,
		Price:          price,
		Currency:       currency,
		Status:         StatusActive,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := listing.Validate(); err != nil {
		return nil, err
	}

	return listing, nil
}

func (l *Listing) Validate() error {
	if l.ID == "" {
		return ErrInvalidID
	}

	if l.ItemID <= 0 {
		return ErrInvalidItemID
	}

	if strings.TrimSpace(l.MarketHashName) == "" {
		return ErrInvalidMarketHashName
	}

	if l.UserID == "" {
		return ErrInvalidUserID
	}

	if l.Price <= 0 {
		return ErrInvalidPrice
	}

	if l.Currency == "" {
		return ErrInvalidCurrency
	}

	if !l.isValidStatus() {
		return ErrInvalidStatus
	}

	return nil
}

func (l *Listing) isValidStatus() bool {
	switch l.Status {
	case StatusActive, StatusSold, StatusCancelled:
		return true
	default:
		return false
	}
}

func (l *Listing) UpdatePrice(newPrice float64) error {
	if newPrice <= 0 {
		return ErrInvalidPrice
	}

	if l.Status != StatusActive {
		return errors.New("can only update price for active listings")
	}

	l.Price = newPrice
	l.UpdatedAt = time.Now()
	return nil
}

func (l *Listing) Cancel() error {
	if l.Status == StatusSold {
		return errors.New("cannot cancel sold listing")
	}

	l.Status = StatusCancelled
	l.UpdatedAt = time.Now()
	return nil
}

func (l *Listing) MarkAsSold() error {
	if l.Status != StatusActive {
		return errors.New("can only sell active listings")
	}

	l.Status = StatusSold
	l.UpdatedAt = time.Now()
	return nil
}
