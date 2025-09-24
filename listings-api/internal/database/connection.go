package database

import (
	"fmt"

	"github.com/pedrost/steam-market/listings-api/internal/config"
)

func NewConnection(cfg *config.DatabaseConfig) (Database, error) {
	db, err := NewPostgresDB(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres connection: %w", err)
	}

	return db, nil
}
