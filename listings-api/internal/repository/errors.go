package repository

import "errors"

var (
	ErrListingNotFound      = errors.New("listing not found")
	ErrListingAlreadyExists = errors.New("listing already exists")
	ErrInvalidUserID        = errors.New("invalid user ID")
	ErrInvalidInput         = errors.New("invalid input")
	ErrDatabaseConnection   = errors.New("database connection failed")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrListingNotFound)
}

func IsAlreadyExists(err error) bool {
	return errors.Is(err, ErrListingAlreadyExists)
}

func IsInvalidInput(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}
