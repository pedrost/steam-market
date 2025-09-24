// steam-market/listings-api/internal/service/errors.go
package service

import "errors"

var (
	ErrListingNotFound      = errors.New("listing not found")
	ErrListingAlreadyExists = errors.New("listing already exists")
	ErrListingAlreadySold   = errors.New("listing already sold")
	ErrUnauthorized         = errors.New("unauthorized access")
	ErrInvalidRequest       = errors.New("invalid request")

	ErrInvalidListingID      = errors.New("invalid listing ID")
	ErrInvalidItemID         = errors.New("invalid app ID")
	ErrInvalidMarketHashName = errors.New("invalid market hash name")
	ErrInvalidUserID         = errors.New("invalid user ID")
	ErrInvalidPrice          = errors.New("invalid price")
	ErrInvalidCurrency       = errors.New("invalid currency")
	ErrInvalidStatus         = errors.New("invalid status")
	ErrInvalidSearchQuery    = errors.New("invalid search query")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrListingNotFound)
}

func IsUnauthorized(err error) bool {
	return errors.Is(err, ErrUnauthorized)
}

func IsValidationError(err error) bool {
	return errors.Is(err, ErrInvalidListingID) ||
		errors.Is(err, ErrInvalidItemID) ||
		errors.Is(err, ErrInvalidMarketHashName) ||
		errors.Is(err, ErrInvalidUserID) ||
		errors.Is(err, ErrInvalidPrice) ||
		errors.Is(err, ErrInvalidCurrency) ||
		errors.Is(err, ErrInvalidStatus) ||
		errors.Is(err, ErrInvalidSearchQuery)
}
