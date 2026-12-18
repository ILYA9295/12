package database

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

func ParseConfig(getenv func(string) string) (*pgxpool.Config, error) {
	if getenv == nil {
		return nil, fmt.Errorf("environment reader is required")
	}
	dsn := strings.TrimSpace(getenv("DATABASE_URL"))
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL is invalid")
	}
	if cfg.ConnConfig.Database == "" {
		return nil, fmt.Errorf("DATABASE_URL must contain a database name")
	}

	maxConns, err := int32Env(getenv, "DATABASE_MAX_CONNS", 10, 1)
	if err != nil {
		return nil, err
	}
	minConns, err := int32Env(getenv, "DATABASE_MIN_CONNS", 0, 0)
	if err != nil {
		return nil, err
	}
	if minConns > maxConns {
		return nil, fmt.Errorf("DATABASE_MIN_CONNS must not exceed DATABASE_MAX_CONNS")
	}
	lifetime, err := durationEnv(getenv, "DATABASE_MAX_CONN_LIFETIME", 30*time.Minute)
	if err != nil {
		return nil, err
	}
	idleTime, err := durationEnv(getenv, "DATABASE_MAX_CONN_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = maxConns
	cfg.MinConns = minConns
	cfg.MaxConnLifetime = lifetime
	cfg.MaxConnIdleTime = idleTime
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second
	cfg.ConnConfig.RuntimeParams["application_name"] = "stardate"
	return cfg, nil
}

func Open(ctx context.Context, cfg *pgxpool.Config) (*Pool, error) {
	if cfg == nil {
		return nil, fmt.Errorf("database configuration is required")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return &Pool{Pool: pool}, nil
}

func OpenFromEnv(ctx context.Context, getenv func(string) string) (*Pool, error) {
	cfg, err := ParseConfig(getenv)
	if err != nil {
		return nil, err
	}
	return Open(ctx, cfg)
}

func (p *Pool) PingContext(ctx context.Context) error {
	return p.Ping(ctx)
}

func int32Env(getenv func(string) string, key string, fallback, minimum int32) (int32, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || int32(value) < minimum || int32(value) > 100 {
		return 0, fmt.Errorf("%s must be between %d and 100", key, minimum)
	}
	return int32(value), nil
}

func durationEnv(getenv func(string) string, key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", key)
	}
	return value, nil
}
