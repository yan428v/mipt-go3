package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"

	authv1 "auth/auth/v1"
	"auth/internal/grpcserver"
	"auth/internal/repository/pg"
	"auth/internal/service"
)

func Run(ctx context.Context, logger *slog.Logger) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	db, err := sql.Open("pgx", config.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open postgres: %w", err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}
	logger.Info("connected to postgres")

	authService := service.New(pg.NewUserRepository(db), config.JWTSecret, config.TokenTTL)

	listener, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		return fmt.Errorf("listen on port %s: %w", config.GRPCPort, err)
	}
	grpcServer := grpc.NewServer()
	authv1.RegisterAuthServiceServer(grpcServer, grpcserver.New(authService, logger))

	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
	}()

	logger.Info("auth gRPC server listening", "port", config.GRPCPort)
	if err := grpcServer.Serve(listener); err != nil {
		return fmt.Errorf("serve gRPC: %w", err)
	}
	return nil
}
