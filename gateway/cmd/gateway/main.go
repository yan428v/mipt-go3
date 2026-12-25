package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	authv1 "gateway/auth/v1"
	"gateway/internal/api"
	"gateway/internal/config"
	ledgerv1 "gateway/ledger/v1"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("gateway stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ledgerConn, err := grpc.NewClient(cfg.LedgerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create ledger gRPC client addr=%s: %w", cfg.LedgerAddr, err)
	}
	defer ledgerConn.Close()

	authConn, err := grpc.NewClient(cfg.AuthAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create auth gRPC client addr=%s: %w", cfg.AuthAddr, err)
	}
	defer authConn.Close()

	router := api.NewRouter(
		ledgerv1.NewLedgerServiceClient(ledgerConn),
		authv1.NewAuthServiceClient(authConn),
		cfg.JWTSecret,
		logger,
	)

	logger.Info("gateway HTTP server listening", "port", cfg.HTTPPort, "ledger_addr", cfg.LedgerAddr, "auth_addr", cfg.AuthAddr)
	if err := http.ListenAndServe(":"+cfg.HTTPPort, router); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
