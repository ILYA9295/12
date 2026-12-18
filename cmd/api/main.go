package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stardate.app/backend/internal/platform/config"
	"stardate.app/backend/internal/platform/database"
	"stardate.app/backend/internal/platform/health"
	"stardate.app/backend/internal/platform/httpapi"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped with error", "error", err)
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

	handler := httpapi.Chain(
		health.NewHandler(time.Now, pool),
		httpapi.Headers,
		httpapi.Logging(logger),
		httpapi.Recovery(logger),
		httpapi.BodyLimit(cfg.MaxBodyBytes),
	)

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	shutdownDone := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownDone <- server.Shutdown(shutdownCtx)
	}()

	logger.Info("api started", "environment", cfg.Environment, "address", cfg.HTTPAddress, "database_max_connections", pool.Config().MaxConns)
	err = server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	if err := <-shutdownDone; err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	logger.Info("api stopped")
	return nil
}
