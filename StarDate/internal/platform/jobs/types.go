package jobs

import (
	"encoding/json"
	"time"
)

type Job struct {
	ID          string
	Kind        string
	Payload     json.RawMessage
	DedupKey    string
	PayloadHash string
	Attempts    int
	MaxAttempts int
	AvailableAt *time.Time
}

type OutboxEvent struct {
	ID      string
	Type    string
	Payload json.RawMessage
}

type Alert struct {
	ID       string
	Type     string
	Severity string
	DedupKey string
	Details  json.RawMessage
}
