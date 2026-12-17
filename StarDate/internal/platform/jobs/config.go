package jobs

import (
	"fmt"
	"strings"
	"time"
)

func ConfigFromEnv(getenv func(string) string) (Config, error) {
	if getenv == nil {
		return Config{}, fmt.Errorf("environment reader is required")
	}
	config := DefaultConfig()
	config.WorkerID = strings.TrimSpace(getenv("WORKER_ID"))
	fields := []struct {
		name        string
		destination *time.Duration
	}{
		{name: "JOB_POLL_INTERVAL", destination: &config.PollInterval},
		{name: "JOB_MAINTENANCE_INTERVAL", destination: &config.MaintenanceInterval},
		{name: "JOB_LEASE_DURATION", destination: &config.LeaseDuration},
		{name: "JOB_QUEUE_LAG_THRESHOLD", destination: &config.QueueLagThreshold},
		{name: "JOB_RETRY_BASE_DELAY", destination: &config.RetryBaseDelay},
		{name: "JOB_RETRY_MAX_DELAY", destination: &config.RetryMaxDelay},
	}
	for _, field := range fields {
		raw := strings.TrimSpace(getenv(field.name))
		if raw == "" {
			continue
		}
		value, err := time.ParseDuration(raw)
		if err != nil || value <= 0 {
			return Config{}, fmt.Errorf("%s must be a positive duration", field.name)
		}
		*field.destination = value
	}
	return config, nil
}
