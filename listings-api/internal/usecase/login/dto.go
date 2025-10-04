package login

import "errors"

// LoginRequest represents login credentials.
// @Description User login credentials.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email" example:"user@example.com"`
	Password string `json:"password" validate:"required,min=8" example:"password123"`
} // @name LoginRequest

// LoginResponse represents successful login response.
// @Description JWT token and user information returned on successful login.
type LoginResponse struct {
	Token     string       `json:"token" example:"eyJhbGciOiJIUzI1NiIs..."`
	TokenType string       `json:"token_type" example:"Bearer"`
	ExpiresIn int64        `json:"expires_in" example:"3600"`
	User      UserLoginDTO `json:"user"`
} // @name LoginResponse

// UserLoginDTO represents user information.
type UserLoginDTO struct {
	ID       string `json:"id" example:"123e4567-e89b-12d3-a456-426614174000"`
	Email    string `json:"email" example:"user@example.com"`
	Username string `json:"username,omitempty" example:"JohnDoe"`
} // @name UserLoginDTO

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrWeakPassword       = errors.New("password must be at least 8 characters")
	ErrInvalidEmail       = errors.New("invalid email format")
)
