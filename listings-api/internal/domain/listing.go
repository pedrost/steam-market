package domain

import (
	"errors"
	"strings"
)

type Listing struct {
	ID             string
	ItemID         int
	MarketHashName string
	UserID         string
	Price          float64
	Currency       string
	Status         string
}

const (
	ListingStatusActive    = "active"
	ListingStatusSold      = "sold"
	ListingStatusCancelled = "cancelled"
)

var (
	ErrInvalidListingID             = errors.New("invalid listing ID")
	ErrInvalidListingItemID         = errors.New("invalid app ID")
	ErrInvalidListingMarketHashName = errors.New("market hash name cannot be empty")
	ErrInvalidListingPrice          = errors.New("price must be greater than 0")
	ErrInvalidListingCurrency       = errors.New("invalid currency")
	ErrInvalidListingStatus         = errors.New("invalid listing status")
	ErrInvalidListingUserID         = errors.New("invalid listing user ID")
)

func (l *Listing) Validate() error {
	if l.ID == "" {
		return ErrInvalidListingID
	}
	if l.ItemID <= 0 {
		return ErrInvalidListingItemID
	}
	if strings.TrimSpace(l.MarketHashName) == "" {
		return ErrInvalidListingMarketHashName
	}
	if l.UserID == "" {
		return ErrInvalidListingUserID
	}
	if l.Price <= 0 {
		return ErrInvalidListingPrice
	}
	if l.Currency == "" {
		return ErrInvalidListingCurrency
	}
	if !l.isValidStatus() {
		return ErrInvalidListingStatus
	}
	return nil
}

func (l *Listing) isValidStatus() bool {
	switch l.Status {
	case ListingStatusActive, ListingStatusSold, ListingStatusCancelled:
		return true
	default:
		return false
	}
}

func (l *Listing) UpdatePrice(newPrice float64) error {
	if newPrice <= 0 {
		return ErrInvalidListingPrice
	}
	if l.Status != ListingStatusActive {
		return errors.New("can only update price for active listings")
	}
	l.Price = newPrice
	return nil
}

func (l *Listing) Cancel() error {
	if l.Status == ListingStatusSold {
		return errors.New("cannot cancel sold listing")
	}
	l.Status = ListingStatusCancelled
	return nil
}

func (l *Listing) MarkAsSold() error {
	if l.Status != ListingStatusActive {
		return errors.New("can only sell active listings")
	}
	l.Status = ListingStatusSold
	return nil
}
