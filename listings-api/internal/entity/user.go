package entity

import (
	"time"

	"github.com/google/uuid"
	"github.com/pedrost/steam-market/listings-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// UserModel represents the persistence + transport model
type UserModel struct {
	ID        string    `json:"id" db:"id"`
	Username  string    `json:"username" db:"username"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	SteamID   string    `json:"steam_id,omitempty" db:"steam_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ---- Factory ----

func NewUserModel(username, email, plainPassword string) (*UserModel, error) {
	if err := domain.ValidatePassword(plainPassword); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(plainPassword)
	if err != nil {
		return nil, err
	}

	return &UserModel{
		ID:        uuid.New().String(),
		Username:  username,
		Email:     email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// ---- Infra-specific methods ----

func (u *UserModel) ComparePassword(plainPassword string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plainPassword))
	if err != nil {
		return domain.ErrPasswordMismatch
	}
	return nil
}

func (u *UserModel) UpdatePassword(newPassword string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return err
	}
	hashedPassword, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	u.Password = hashedPassword
	u.UpdatedAt = time.Now()
	return nil
}

func (u *UserModel) UpdateProfile(username, email string) {
	if username != "" {
		u.Username = username
	}
	if email != "" {
		u.Email = email
	}
	u.UpdatedAt = time.Now()
}

func (u *UserModel) ToDomain() *domain.User {
	return &domain.User{
		ID:       u.ID,
		Username: u.Username,
		Email:    u.Email,
		Password: u.Password,
		SteamID:  u.SteamID,
	}
}
func (u *UserModel) FromDomain(d *domain.User) *UserModel {
	return &UserModel{
		ID:       d.ID,
		Username: d.Username,
		Email:    d.Email,
		Password: d.Password,
		SteamID:  d.SteamID,
	}
}

func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}
