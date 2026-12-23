package app

import (
	"fmt"
	"os"
	"strconv"

	"ledger/internal/cache"
)

const (
	defaultGRPCPort  = "50051"
	defaultRedisAddr = "localhost:6379"
	defaultRedisDB   = "0"
)

type Config struct {
	DatabaseURL string
	GRPCPort    string
	Redis       cache.Config
}

func LoadConfig() (Config, error) {
	databaseURL, ok := os.LookupEnv("DATABASE_URL")
	if !ok || databaseURL == "" {
		return Config{}, fmt.Errorf("environment variable DATABASE_URL is required")
	}

	rawRedisDB := envOrDefault("REDIS_DB", defaultRedisDB)
	redisDB, err := strconv.Atoi(rawRedisDB)
	if err != nil {
		return Config{}, fmt.Errorf("environment variable REDIS_DB must be an integer, got %q: %w", rawRedisDB, err)
	}

	return Config{
		DatabaseURL: databaseURL,
		GRPCPort:    envOrDefault("GRPC_PORT", defaultGRPCPort),
		Redis: cache.Config{
			Addr:     envOrDefault("REDIS_ADDR", defaultRedisAddr),
			DB:       redisDB,
			Password: os.Getenv("REDIS_PASSWORD"),
		},
	}, nil
}

func envOrDefault(key string, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return defaultValue
}
