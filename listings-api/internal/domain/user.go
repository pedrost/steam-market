package domain

import (
	"errors"
	"regexp"
	"strings"
)

type User struct {
	ID       string
	Username string
	Email    string
	Password string
	SteamID  string
}

const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
	MinUsernameLength = 3
	MaxUsernameLength = 30
)

var (
	ErrInvalidUserID    = errors.New("invalid user ID")
	ErrInvalidUsername  = errors.New("username must be between 3-30 characters")
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrInvalidPassword  = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong  = errors.New("password exceeds maximum length")
	ErrUsernameEmpty    = errors.New("username cannot be empty")
	ErrEmailEmpty       = errors.New("email cannot be empty")
	ErrUserNotFound     = errors.New("user not found")
	ErrPasswordMismatch = errors.New("password does not match")

	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

func (u *User) Validate() error {
	if u.ID == "" {
		return ErrInvalidUserID
	}
	if err := u.ValidateUsername(); err != nil {
		return err
	}
	if err := u.ValidateEmail(); err != nil {
		return err
	}
	return nil
}

func (u *User) ValidateUsername() error {
	username := strings.TrimSpace(u.Username)
	if username == "" {
		return ErrUsernameEmpty
	}
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return ErrInvalidUsername
	}
	return nil
}

func (u *User) ValidateEmail() error {
	email := strings.TrimSpace(u.Email)
	if email == "" {
		return ErrEmailEmpty
	}
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return ErrInvalidPassword
	}
	if len(password) > MaxPasswordLength {
		return ErrPasswordTooLong
	}
	return nil
}

func (u *User) LinkSteamAccount(steamID string) error {
	if strings.TrimSpace(steamID) == "" {
		return errors.New("steam ID cannot be empty")
	}
	u.SteamID = steamID
	return nil
}

func (u *User) UnlinkSteamAccount() {
	u.SteamID = ""
}

func (u *User) HasSteamAccount() bool {
	return u.SteamID != ""
}
