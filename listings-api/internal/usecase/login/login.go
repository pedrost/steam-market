package login

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pedrost/steam-market/listings-api/internal/domain"
	"github.com/pedrost/steam-market/listings-api/internal/infra/crypto"
	"github.com/pedrost/steam-market/listings-api/internal/repository"
)

type LoginUsecase interface {
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
}

type loginUsecase struct {
	userRepo       repository.UserRepository
	jwtSecret      string
	jwtExpiry      time.Duration
	passwordHasher crypto.PasswordHasher
}

func NewLoginUsecase(userRepo repository.UserRepository, jwtSecret string, jwtExpiry time.Duration, passwordHasher crypto.PasswordHasher) LoginUsecase {
	return &loginUsecase{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

func (u *loginUsecase) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	return user.ToDomain(), nil
}

func (u *loginUsecase) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get user by email
	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	userDomain := user.ToDomain()

	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Verify password
	if !u.passwordHasher.Compare(user.Password, req.Password) {
		return nil, ErrInvalidCredentials
	}

	// Generate JWT token
	token, expiresIn, err := u.generateToken(userDomain)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: expiresIn,
		User: UserLoginDTO{
			ID:       userDomain.ID,
			Email:    userDomain.Email,
			Username: userDomain.Username,
		},
	}, nil
}

func (u *loginUsecase) generateToken(user *domain.User) (string, int64, error) {
	expiresAt := time.Now().Add(u.jwtExpiry)

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     expiresAt.Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return "", 0, err
	}

	return tokenString, int64(u.jwtExpiry.Seconds()), nil
}
