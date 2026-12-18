package jobs

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func Enqueue(ctx context.Context, pool *pgxpool.Pool, job Job, event *OutboxEvent) (returnErr error) {
	if pool == nil {
		return fmt.Errorf("database pool is required")
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin enqueue transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(context.Background()); err != nil && err != pgx.ErrTxClosed {
				returnErr = errors.Join(returnErr, fmt.Errorf("rollback enqueue: %w", err))
			}
		}
	}()
	if err := EnqueueTx(ctx, tx, job, event); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit enqueue transaction: %w", err)
	}
	committed = true
	return nil
}

func EnqueueTx(ctx context.Context, tx pgx.Tx, job Job, event *OutboxEvent) error {
	if tx == nil {
		return fmt.Errorf("transaction is required")
	}
	if err := validateJob(job); err != nil {
		return err
	}
	maxAttempts := job.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = 5
	}
	dedupKey := job.DedupKey
	if dedupKey == "" {
		dedupKey = job.ID
	}
	hash := sha256.Sum256(job.Payload)
	payloadHash := hex.EncodeToString(hash[:])
	if _, err := tx.Exec(ctx, `
		INSERT INTO platform.jobs (
			id, kind, payload, dedup_key, payload_hash, state, max_attempts, available_at
		) VALUES ($1, $2, $3, $4, $5, 'PENDING', $6, COALESCE($7::timestamptz, now()))
	`, job.ID, job.Kind, job.Payload, dedupKey, payloadHash, maxAttempts, job.AvailableAt); err != nil {
		return fmt.Errorf("insert durable job: %w", err)
	}
	if event != nil {
		if err := validateEvent(*event); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO platform.outbox_events (id, job_id, event_type, payload, state)
			VALUES ($1, $2, $3, $4, 'PENDING')
		`, event.ID, job.ID, event.Type, event.Payload); err != nil {
			return fmt.Errorf("insert outbox event: %w", err)
		}
	}
	return nil
}

func validateJob(job Job) error {
	if !identifierPattern.MatchString(job.ID) || !identifierPattern.MatchString(job.Kind) {
		return fmt.Errorf("job ID and kind are invalid")
	}
	if job.DedupKey != "" && !identifierPattern.MatchString(job.DedupKey) {
		return fmt.Errorf("job dedup key is invalid")
	}
	if len(job.Payload) == 0 || len(job.Payload) > 65536 || !json.Valid(job.Payload) {
		return fmt.Errorf("job payload must be valid JSON up to 65536 bytes")
	}
	if job.MaxAttempts < 0 || job.MaxAttempts > 100 {
		return fmt.Errorf("job max attempts must be between 1 and 100")
	}
	return nil
}

func validateEvent(event OutboxEvent) error {
	if !identifierPattern.MatchString(event.ID) || !identifierPattern.MatchString(event.Type) {
		return fmt.Errorf("outbox event ID and type are invalid")
	}
	if len(event.Payload) == 0 || len(event.Payload) > 65536 || !json.Valid(event.Payload) {
		return fmt.Errorf("outbox payload must be valid JSON up to 65536 bytes")
	}
	return nil
}

func newID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate identifier: %w", err)
	}
	return hex.EncodeToString(value[:]), nil
}
