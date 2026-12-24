package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 72
)

var ErrValidation = errors.New("validation failed")

var ErrUserExists = errors.New("user already exists")

var ErrInvalidCredentials = errors.New("invalid username or password")

type User struct {
	ID           int64
	Username     string
	PasswordHash string
}

type Credentials struct {
	Username string
	Password string
}

func (c Credentials) Validate() error {
	if strings.TrimSpace(c.Username) == "" {
		return fmt.Errorf("%w: username must not be empty", ErrValidation)
	}
	if len(c.Password) < minPasswordLength || len(c.Password) > maxPasswordLength {
		return fmt.Errorf("%w: password must be %d to %d bytes long", ErrValidation, minPasswordLength, maxPasswordLength)
	}
	return nil
}

type UserRepository interface {
	Create(ctx context.Context, username string, passwordHash string) (User, error)
	FindByUsername(ctx context.Context, username string) (User, bool, error)
}
