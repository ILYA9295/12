package config

import (
	"log/slog"
	"testing"
)

func TestLoadFromEnv(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"APP_ENV":             "dev",
		"HTTP_ADDR":           "0.0.0.0:9090",
		"LOG_LEVEL":           "debug",
		"HTTP_MAX_BODY_BYTES": "2048",
	}
	cfg, err := LoadFromEnv(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("LoadFromEnv returned an error: %v", err)
	}
	if cfg.Environment != Development {
		t.Fatalf("Environment = %q, want %q", cfg.Environment, Development)
	}
	if cfg.HTTPAddress != "0.0.0.0:9090" {
		t.Fatalf("HTTPAddress = %q, want 0.0.0.0:9090", cfg.HTTPAddress)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("LogLevel = %v, want DEBUG", cfg.LogLevel)
	}
	if cfg.MaxBodyBytes != 2048 {
		t.Fatalf("MaxBodyBytes = %d, want 2048", cfg.MaxBodyBytes)
	}
}

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFromEnv(func(key string) string {
		if key == "APP_ENV" {
			return "PROD"
		}
		return ""
	})
	if err != nil {
		t.Fatalf("LoadFromEnv returned an error: %v", err)
	}
	if cfg.HTTPAddress != ":8080" || cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("defaults = %q/%v, want :8080/INFO", cfg.HTTPAddress, cfg.LogLevel)
	}
	if cfg.MaxBodyBytes != 1<<20 {
		t.Fatalf("MaxBodyBytes = %d, want 1 MiB", cfg.MaxBodyBytes)
	}
}

func TestLoadFromEnvRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values map[string]string
	}{
		{name: "nil reader", values: nil},
		{name: "environment", values: map[string]string{"APP_ENV": "test"}},
		{name: "missing port", values: map[string]string{"APP_ENV": "DEV", "HTTP_ADDR": "localhost"}},
		{name: "invalid port", values: map[string]string{"APP_ENV": "DEV", "HTTP_ADDR": ":zero"}},
		{name: "log level", values: map[string]string{"APP_ENV": "DEV", "LOG_LEVEL": "trace"}},
		{name: "body limit", values: map[string]string{"APP_ENV": "DEV", "HTTP_MAX_BODY_BYTES": "0"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if test.values == nil {
				if _, err := LoadFromEnv(nil); err == nil {
					t.Fatal("LoadFromEnv accepted a nil reader")
				}
				return
			}
			_, err := LoadFromEnv(func(key string) string { return test.values[key] })
			if err == nil {
				t.Fatal("LoadFromEnv accepted invalid values")
			}
		})
	}
}
