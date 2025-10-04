// repository/user_repository.go
package repository

import (
	"context"

	"github.com/pedrost/steam-market/listings-api/internal/database"
	"github.com/pedrost/steam-market/listings-api/internal/entity"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.UserModel) error
	GetByEmail(ctx context.Context, email string) (*entity.UserModel, error)
	GetByID(ctx context.Context, id string) (*entity.UserModel, error)
	Update(ctx context.Context, user *entity.UserModel) error
	Delete(ctx context.Context, id string) error
}

type userRepository struct {
	database database.Database
}

func NewUserRepository(db database.Database) UserRepository {
	return &userRepository{
		database: db,
	}
}

func (ur *userRepository) Create(ctx context.Context, user *entity.UserModel) error {
	query := `
		INSERT INTO users (id, username, email, password, steam_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := ur.database.DB().ExecContext(
		ctx,
		query,
		user.ID, user.Username, user.Email, user.Password,
		user.SteamID, user.CreatedAt, user.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (ur *userRepository) GetByEmail(ctx context.Context, email string) (*entity.UserModel, error) {
	query := `
		SELECT id, username, email, password, steam_id, created_at, updated_at
		FROM users WHERE email=$1
	`

	row := ur.database.DB().QueryRowContext(ctx, query, email)

	var user entity.UserModel
	err := row.Scan(
		&user.ID, &user.Username, &user.Email, &user.Password,
		&user.SteamID, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (ur *userRepository) GetByID(ctx context.Context, id string) (*entity.UserModel, error) {
	query := `
		SELECT id, username, email, password, steam_id, created_at, updated_at
		FROM users WHERE id=$1
	`

	row := ur.database.DB().QueryRowContext(ctx, query, id)

	var user entity.UserModel
	err := row.Scan(
		&user.ID, &user.Username, &user.Email, &user.Password,
		&user.SteamID, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (ur *userRepository) Update(ctx context.Context, user *entity.UserModel) error {
	query := `
		UPDATE users 
		SET username=$1, email=$2, password=$3, steam_id=$4, updated_at=$5
		WHERE id=$6
	`

	_, err := ur.database.DB().ExecContext(
		ctx,
		query,
		user.Username, user.Email, user.Password,
		user.SteamID, user.UpdatedAt, user.ID,
	)

	return err
}

func (ur *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id=$1`
	_, err := ur.database.DB().ExecContext(ctx, query, id)
	return err
}
