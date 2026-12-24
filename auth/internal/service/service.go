package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"auth/internal/domain"
)

type Service struct {
	users     domain.UserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

func New(users domain.UserRepository, jwtSecret []byte, tokenTTL time.Duration) *Service {
	return &Service{users: users, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

func (s *Service) Register(ctx context.Context, credentials domain.Credentials) (domain.User, error) {
	if err := credentials.Validate(); err != nil {
		return domain.User{}, err
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(credentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.users.Create(ctx, credentials.Username, string(passwordHash))
}

func (s *Service) Login(ctx context.Context, credentials domain.Credentials) (string, error) {
	user, found, err := s.users.FindByUsername(ctx, credentials.Username)
	if err != nil {
		return "", err
	}
	if !found {
		return "", domain.ErrInvalidCredentials
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(credentials.Password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return "", domain.ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("compare password hash user_id=%d: %w", user.ID, err)
	}
	return s.issueToken(user)
}

func (s *Service) issueToken(user domain.User) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(user.ID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign token user_id=%d: %w", user.ID, err)
	}
	return token, nil
}
