package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"

	"ledger/internal/cache"
	"ledger/internal/grpcserver"
	"ledger/internal/repository/pg"
	"ledger/internal/service"
	ledgerv1 "ledger/ledger/v1"
)

const (
	maxOpenConns = 10
	maxIdleConns = 5
)

func Run(ctx context.Context, logger *slog.Logger) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	db, err := connectPostgres(ctx, config.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	logger.Info("connected to postgres")

	redisCache, err := cache.Connect(ctx, config.Redis)
	if err != nil {
		return err
	}
	defer redisCache.Close()
	logger.Info("connected to redis", "addr", config.Redis.Addr, "db", config.Redis.DB)

	ledgerService := service.New(pg.NewBudgetRepository(db), pg.NewExpenseRepository(db), redisCache, logger)

	listener, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		return fmt.Errorf("listen on port %s: %w", config.GRPCPort, err)
	}
	grpcServer := grpc.NewServer()
	ledgerv1.RegisterLedgerServiceServer(grpcServer, grpcserver.New(ledgerService, logger))

	go func() {
		<-ctx.Done()
		grpcServer.GracefulStop()
	}()

	logger.Info("ledger gRPC server listening", "port", config.GRPCPort)
	if err := grpcServer.Serve(listener); err != nil {
		return fmt.Errorf("serve gRPC: %w", err)
	}
	return nil
}

func connectPostgres(ctx context.Context, databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return db, nil
}
