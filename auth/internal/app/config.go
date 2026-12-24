package app

import (
	"fmt"
	"os"
	"time"
)

const defaultGRPCPort = "50051"

type Config struct {
	DatabaseURL string
	GRPCPort    string
	JWTSecret   []byte
	TokenTTL    time.Duration
}

func LoadConfig() (Config, error) {
	databaseURL, err := requiredEnv("DATABASE_URL")
	if err != nil {
		return Config{}, err
	}
	jwtSecret, err := requiredEnv("JWT_SECRET")
	if err != nil {
		return Config{}, err
	}
	rawTokenTTL, err := requiredEnv("JWT_TTL")
	if err != nil {
		return Config{}, err
	}
	tokenTTL, err := time.ParseDuration(rawTokenTTL)
	if err != nil {
		return Config{}, fmt.Errorf("environment variable JWT_TTL must be a duration like 24h, got %q: %w", rawTokenTTL, err)
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = defaultGRPCPort
	}

	return Config{DatabaseURL: databaseURL, GRPCPort: grpcPort, JWTSecret: []byte(jwtSecret), TokenTTL: tokenTTL}, nil
}

func requiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s is required", key)
	}
	return value, nil
}
