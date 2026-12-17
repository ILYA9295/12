package database

import (
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"DATABASE_URL":                "postgres://user:password@db:5432/stardate",
		"DATABASE_MAX_CONNS":          "7",
		"DATABASE_MIN_CONNS":          "2",
		"DATABASE_MAX_CONN_LIFETIME":  "20m",
		"DATABASE_MAX_CONN_IDLE_TIME": "3m",
	}
	cfg, err := ParseConfig(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("ParseConfig returned an error: %v", err)
	}
	if cfg.MaxConns != 7 || cfg.MinConns != 2 {
		t.Fatalf("pool limits = %d/%d, want 7/2", cfg.MaxConns, cfg.MinConns)
	}
	if cfg.MaxConnLifetime != 20*time.Minute || cfg.MaxConnIdleTime != 3*time.Minute {
		t.Fatalf("pool durations = %v/%v", cfg.MaxConnLifetime, cfg.MaxConnIdleTime)
	}
}

func TestParseConfigRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []map[string]string{
		{},
		{"DATABASE_URL": "://invalid"},
		{"DATABASE_URL": "postgres://db/stardate", "DATABASE_MAX_CONNS": "0"},
		{"DATABASE_URL": "postgres://db/stardate", "DATABASE_MAX_CONNS": "101"},
		{"DATABASE_URL": "postgres://db/stardate", "DATABASE_MAX_CONNS": "2", "DATABASE_MIN_CONNS": "3"},
		{"DATABASE_URL": "postgres://db/stardate", "DATABASE_MAX_CONN_LIFETIME": "-1m"},
		{"DATABASE_URL": "postgres://db/stardate", "DATABASE_MAX_CONN_IDLE_TIME": "invalid"},
	}
	for index, values := range tests {
		if _, err := ParseConfig(func(key string) string { return values[key] }); err == nil {
			t.Fatalf("ParseConfig accepted invalid case %d", index)
		}
	}
}
