package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"auth/internal/app"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, logger); err != nil {
		logger.Error("auth stopped", "error", err.Error())
		os.Exit(1)
	}
}
