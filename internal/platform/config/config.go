package config

import (
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
)

type Environment string

const (
	Development Environment = "DEV"
	Staging     Environment = "STAGING"
	Production  Environment = "PROD"
)

type Config struct {
	Environment  Environment
	HTTPAddress  string
	MaxBodyBytes int64
	LogLevel     slog.Level
}

func LoadFromEnv(getenv func(string) string) (Config, error) {
	if getenv == nil {
		return Config{}, fmt.Errorf("environment reader is required")
	}

	environment := Environment(strings.ToUpper(strings.TrimSpace(getenv("APP_ENV"))))
	switch environment {
	case Development, Staging, Production:
	default:
		return Config{}, fmt.Errorf("APP_ENV must be DEV, STAGING or PROD")
	}

	address := strings.TrimSpace(getenv("HTTP_ADDR"))
	if address == "" {
		address = ":8080"
	}
	if err := validateAddress(address); err != nil {
		return Config{}, err
	}

	maxBodyBytes := int64(1 << 20)
	if raw := strings.TrimSpace(getenv("HTTP_MAX_BODY_BYTES")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || value < 1 || value > 10<<20 {
			return Config{}, fmt.Errorf("HTTP_MAX_BODY_BYTES must be between 1 and 10485760")
		}
		maxBodyBytes = value
	}

	level := slog.LevelInfo
	switch strings.ToUpper(strings.TrimSpace(getenv("LOG_LEVEL"))) {
	case "", "INFO":
	case "DEBUG":
		level = slog.LevelDebug
	case "WARN":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	default:
		return Config{}, fmt.Errorf("LOG_LEVEL must be DEBUG, INFO, WARN or ERROR")
	}

	return Config{
		Environment:  environment,
		HTTPAddress:  address,
		MaxBodyBytes: maxBodyBytes,
		LogLevel:     level,
	}, nil
}

func validateAddress(address string) error {
	_, rawPort, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("HTTP_ADDR must contain host and port: %w", err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("HTTP_ADDR port must be between 1 and 65535")
	}
	return nil
}
