package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stardate.app/backend/internal/platform/config"
	"stardate.app/backend/internal/platform/database"
	"stardate.app/backend/internal/platform/jobs"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped with error", "error", err)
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
	startupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := database.OpenFromEnv(startupCtx, os.Getenv)
	cancel()
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	workerConfig, err := jobs.ConfigFromEnv(os.Getenv)
	if err != nil {
		return fmt.Errorf("load worker configuration: %w", err)
	}
	worker, err := jobs.NewWorker(pool.Pool, logger, workerConfig)
	if err != nil {
		return fmt.Errorf("create durable worker: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	logger.Info("worker started", "environment", cfg.Environment, "database_max_connections", pool.Config().MaxConns)
	if err := worker.Run(ctx); err != nil {
		return fmt.Errorf("run durable worker: %w", err)
	}
	logger.Info("worker stopped")
	return nil
}
