// internal/database/database.go
package database

import (
	"context"
	"database/sql"
)

// Database interface that all database implementations must satisfy
type Database interface {
	DB() *sql.DB
	Connect() error
	Close() error
	Ping(ctx context.Context) error
}
