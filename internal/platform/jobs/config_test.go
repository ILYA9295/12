package jobs

import (
	"encoding/json"
	"testing"
	"time"
)

func TestConfigFromEnv(t *testing.T) {
	t.Parallel()

	values := map[string]string{
		"WORKER_ID":                "worker-test",
		"JOB_POLL_INTERVAL":        "10ms",
		"JOB_MAINTENANCE_INTERVAL": "20ms",
		"JOB_LEASE_DURATION":       "30ms",
		"JOB_QUEUE_LAG_THRESHOLD":  "40ms",
		"JOB_RETRY_BASE_DELAY":     "50ms",
		"JOB_RETRY_MAX_DELAY":      "60ms",
	}
	config, err := ConfigFromEnv(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("ConfigFromEnv returned an error: %v", err)
	}
	if config.WorkerID != "worker-test" || config.PollInterval != 10*time.Millisecond || config.RetryMaxDelay != 60*time.Millisecond {
		t.Fatalf("unexpected config: %+v", config)
	}
}

func TestConfigFromEnvRejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	_, err := ConfigFromEnv(func(key string) string {
		if key == "JOB_LEASE_DURATION" {
			return "invalid"
		}
		return ""
	})
	if err == nil {
		t.Fatal("ConfigFromEnv accepted an invalid duration")
	}
}

func TestValidateJob(t *testing.T) {
	t.Parallel()

	valid := Job{ID: "job-1", Kind: "test", Payload: json.RawMessage(`{"reference":"test"}`)}
	if err := validateJob(valid); err != nil {
		t.Fatalf("validateJob rejected a valid job: %v", err)
	}
	invalid := valid
	invalid.Payload = json.RawMessage(`invalid`)
	if err := validateJob(invalid); err == nil {
		t.Fatal("validateJob accepted invalid JSON")
	}
}

func TestRetryDelay(t *testing.T) {
	t.Parallel()

	worker := Worker{config: Config{RetryBaseDelay: time.Millisecond, RetryMaxDelay: 5 * time.Millisecond}}
	want := []time.Duration{time.Millisecond, 2 * time.Millisecond, 4 * time.Millisecond, 5 * time.Millisecond}
	for index, expected := range want {
		if actual := worker.retryDelay(index + 1); actual != expected {
			t.Fatalf("attempt %d delay = %v, want %v", index+1, actual, expected)
		}
	}
}
