package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pedrost/steam-market/listings-api/internal/entity"
)

type SQLListingRepository struct {
	db *sql.DB
}

func NewSQLListingRepository(db *sql.DB) ListingRepository {
	return &SQLListingRepository{db: db}
}

func (r *SQLListingRepository) Create(ctx context.Context, listing *entity.ListingModel) error {
	query := `
		INSERT INTO listings (id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	now := time.Now()
	listing.CreatedAt = now
	listing.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, query,
		listing.ID,
		listing.ItemID,
		listing.MarketHashName,
		listing.UserID,
		listing.Price,
		listing.Currency,
		listing.Status,
		listing.CreatedAt,
		listing.UpdatedAt,
	)
	if err != nil {
		if pqErr, ok := err.(*pgconn.PgError); ok {
			switch pqErr.Code {
			case "23505":
				return ErrListingAlreadyExists
			case "23503":
				return ErrInvalidUserID
			}
		}

		return fmt.Errorf("failed to create listing: %w", err)
	}

	return nil
}

func (r *SQLListingRepository) GetByID(ctx context.Context, id string) (*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE id = $1 AND deleted_at IS NULL`

	var listing entity.ListingModel
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&listing.ID,
		&listing.ItemID,
		&listing.MarketHashName,
		&listing.UserID,
		&listing.Price,
		&listing.Currency,
		&listing.Status,
		&listing.CreatedAt,
		&listing.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrListingNotFound
		}
		return nil, fmt.Errorf("failed to get listing: %w", err)
	}

	return &listing, nil
}

func (r *SQLListingRepository) Update(ctx context.Context, listing *entity.ListingModel) error {
	query := `
		UPDATE listings 
		SET price = $2, currency = $3, status = $4, updated_at = $5
		WHERE id = $1 AND deleted_at IS NULL`

	listing.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		listing.ID,
		listing.Price,
		listing.Currency,
		listing.Status,
		listing.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update listing: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrListingNotFound
	}

	return nil
}

func (r *SQLListingRepository) Delete(ctx context.Context, id string) error {
	query := `
		UPDATE listings 
		SET deleted_at = $2, updated_at = $2
		WHERE id = $1 AND deleted_at IS NULL`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, now)
	if err != nil {
		return fmt.Errorf("failed to delete listing: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrListingNotFound
	}

	return nil
}

func (r *SQLListingRepository) List(ctx context.Context, limit, offset int) ([]*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list listings: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate rows: %w", err)
	}

	return listings, nil
}

func (r *SQLListingRepository) GetByItemID(ctx context.Context, ItemID int, marketHashName string) ([]*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE item_id = $1 AND market_hash_name = $2 AND deleted_at IS NULL AND status = 'active'
		ORDER BY price ASC`

	rows, err := r.db.QueryContext(ctx, query, ItemID, marketHashName)
	if err != nil {
		return nil, fmt.Errorf("failed to get listings by item: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	return listings, nil
}

func (r *SQLListingRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entity.ListingModel, error) {
	sqlQuery := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE market_hash_name ILIKE $1 
		AND deleted_at IS NULL AND status = 'active'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	searchTerm := "%" + query + "%"
	rows, err := r.db.QueryContext(ctx, sqlQuery, searchTerm, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search listings: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	return listings, nil
}

func (r *SQLListingRepository) GetTrending(ctx context.Context, limit int) ([]*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings
		WHERE deleted_at IS NULL AND status = 'active'
		AND created_at > NOW() - INTERVAL '24 hours'
		ORDER BY created_at DESC
		LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get trending listings: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	return listings, nil
}

func (r *SQLListingRepository) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get user listings: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	return listings, nil
}

func (r *SQLListingRepository) GetByPriceRange(ctx context.Context, minPrice, maxPrice float64, limit, offset int) ([]*entity.ListingModel, error) {
	query := `
		SELECT id, item_id, market_hash_name, user_id, price, currency, status, created_at, updated_at
		FROM listings 
		WHERE price BETWEEN $1 AND $2 AND deleted_at IS NULL AND status = 'active'
		ORDER BY price ASC
		LIMIT $3 OFFSET $4`

	rows, err := r.db.QueryContext(ctx, query, minPrice, maxPrice, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get listings by price range: %w", err)
	}
	defer rows.Close()

	var listings []*entity.ListingModel
	for rows.Next() {
		var listing entity.ListingModel
		err := rows.Scan(
			&listing.ID,
			&listing.ItemID,
			&listing.MarketHashName,
			&listing.UserID,
			&listing.Price,
			&listing.Currency,
			&listing.Status,
			&listing.CreatedAt,
			&listing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan listing: %w", err)
		}
		listings = append(listings, &listing)
	}

	return listings, nil
}

func (r *SQLListingRepository) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM listings WHERE deleted_at IS NULL`

	var count int64
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count listings: %w", err)
	}

	return count, nil
}

func (r *SQLListingRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	query := `SELECT COUNT(*) FROM listings WHERE status = $1 AND deleted_at IS NULL`

	var count int64
	err := r.db.QueryRowContext(ctx, query, status).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count listings by status: %w", err)
	}

	return count, nil
}
