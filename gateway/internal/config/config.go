package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPPort   string
	LedgerAddr string
	AuthAddr   string
	JWTSecret  []byte
}

func Load() (Config, error) {
	httpPort, err := requiredEnv("HTTP_PORT")
	if err != nil {
		return Config{}, err
	}
	ledgerAddr, err := requiredEnv("LEDGER_ADDR")
	if err != nil {
		return Config{}, err
	}
	authAddr, err := requiredEnv("AUTH_ADDR")
	if err != nil {
		return Config{}, err
	}
	jwtSecret, err := requiredEnv("JWT_SECRET")
	if err != nil {
		return Config{}, err
	}
	return Config{HTTPPort: httpPort, LedgerAddr: ledgerAddr, AuthAddr: authAddr, JWTSecret: []byte(jwtSecret)}, nil
}

func requiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s is required", key)
	}
	return value, nil
}
