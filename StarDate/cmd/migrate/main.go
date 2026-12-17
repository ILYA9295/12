package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"stardate.app/backend/internal/platform/config"
	"stardate.app/backend/internal/platform/database"
	migrations "stardate.app/backend/migrations/postgres"
)

func main() {
	if err := run(); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadFromEnv(os.Getenv)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	pool, err := database.OpenFromEnv(ctx, os.Getenv)
	if err != nil {
		return err
	}
	defer pool.Close()
	applied, err := database.Migrate(ctx, pool.Pool, migrations.FS)
	if err != nil {
		return err
	}
	logger.Info("migrations completed", "applied_count", len(applied))
	return nil
}
