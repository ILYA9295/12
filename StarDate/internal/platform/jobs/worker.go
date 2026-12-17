package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler interface {
	Handle(context.Context, pgx.Tx, Job) error
}

type HandlerFunc func(context.Context, pgx.Tx, Job) error

func (f HandlerFunc) Handle(ctx context.Context, tx pgx.Tx, job Job) error {
	return f(ctx, tx, job)
}

type Config struct {
	WorkerID            string
	PollInterval        time.Duration
	MaintenanceInterval time.Duration
	LeaseDuration       time.Duration
	QueueLagThreshold   time.Duration
	RetryBaseDelay      time.Duration
	RetryMaxDelay       time.Duration
}

type Worker struct {
	pool     *pgxpool.Pool
	logger   *slog.Logger
	config   Config
	handlers map[string]Handler
}

var (
	errLeaseLost    = errors.New("job lease is no longer valid")
	safeCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)
)

func DefaultConfig() Config {
	return Config{
		PollInterval:        100 * time.Millisecond,
		MaintenanceInterval: 5 * time.Second,
		LeaseDuration:       30 * time.Second,
		QueueLagThreshold:   30 * time.Second,
		RetryBaseDelay:      time.Second,
		RetryMaxDelay:       30 * time.Second,
	}
}

func NewWorker(pool *pgxpool.Pool, logger *slog.Logger, config Config) (*Worker, error) {
	if pool == nil {
		return nil, fmt.Errorf("database pool is required")
	}
	if logger == nil {
		logger = slog.Default()
	}
	defaults := DefaultConfig()
	if config.PollInterval == 0 {
		config.PollInterval = defaults.PollInterval
	}
	if config.MaintenanceInterval == 0 {
		config.MaintenanceInterval = defaults.MaintenanceInterval
	}
	if config.LeaseDuration == 0 {
		config.LeaseDuration = defaults.LeaseDuration
	}
	if config.QueueLagThreshold == 0 {
		config.QueueLagThreshold = defaults.QueueLagThreshold
	}
	if config.RetryBaseDelay == 0 {
		config.RetryBaseDelay = defaults.RetryBaseDelay
	}
	if config.RetryMaxDelay == 0 {
		config.RetryMaxDelay = defaults.RetryMaxDelay
	}
	if config.PollInterval < 0 || config.MaintenanceInterval < 0 || config.LeaseDuration < 0 ||
		config.QueueLagThreshold < 0 || config.RetryBaseDelay < 0 || config.RetryMaxDelay < 0 {
		return nil, fmt.Errorf("worker durations must be positive")
	}
	if config.WorkerID == "" {
		workerID, err := newID()
		if err != nil {
			return nil, err
		}
		config.WorkerID = workerID
	}
	if !identifierPattern.MatchString(config.WorkerID) {
		return nil, fmt.Errorf("worker ID is invalid")
	}
	return &Worker{pool: pool, logger: logger, config: config, handlers: make(map[string]Handler)}, nil
}

func (w *Worker) Register(kind string, handler Handler) error {
	if !identifierPattern.MatchString(kind) || handler == nil {
		return fmt.Errorf("job kind and handler are required")
	}
	if _, exists := w.handlers[kind]; exists {
		return fmt.Errorf("handler for job kind %s is already registered", kind)
	}
	w.handlers[kind] = handler
	return nil
}

func (w *Worker) Run(ctx context.Context) error {
	poll := time.NewTimer(w.config.PollInterval)
	defer poll.Stop()
	maintenance := time.NewTicker(w.config.MaintenanceInterval)
	defer maintenance.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-poll.C:
			processed, err := w.RunOnce(ctx)
			if err != nil && ctx.Err() == nil && !errors.Is(err, errLeaseLost) {
				w.logger.ErrorContext(ctx, "job processing failed", "safe_error", "JOB_PROCESSING_ERROR")
			}
			if processed {
				poll.Reset(time.Nanosecond)
			} else {
				poll.Reset(w.config.PollInterval)
			}
		case <-maintenance.C:
			alerts, err := w.Maintenance(ctx)
			if err != nil && ctx.Err() == nil {
				w.logger.ErrorContext(ctx, "job maintenance failed", "safe_error", "JOB_MAINTENANCE_ERROR")
			}
			for _, alert := range alerts {
				w.logger.WarnContext(ctx, "operational alert created", "alert_type", alert.Type, "dedup_key", alert.DedupKey)
			}
		}
	}
}

func (w *Worker) RunOnce(ctx context.Context) (bool, error) {
	job, ok, err := w.claim(ctx)
	if err != nil || !ok {
		return ok, err
	}
	return true, w.process(ctx, job)
}

func (w *Worker) claim(ctx context.Context) (Job, bool, error) {
	tx, err := w.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Job{}, false, fmt.Errorf("begin job claim: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	var job Job
	err = tx.QueryRow(ctx, `
		WITH candidate AS (
			SELECT id FROM platform.jobs
			WHERE (
				(state IN ('PENDING', 'RETRY') AND available_at <= now())
				OR (state = 'RUNNING' AND lease_expires_at <= now())
			)
			AND attempts < max_attempts
			ORDER BY available_at, created_at
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE platform.jobs AS target
		SET state = 'RUNNING', attempts = target.attempts + 1,
			lease_owner = $1, lease_expires_at = now() + ($2::double precision * interval '1 second'),
			updated_at = now()
		FROM candidate
		WHERE target.id = candidate.id
		RETURNING target.id, target.kind, target.payload, target.dedup_key,
			target.payload_hash, target.attempts, target.max_attempts
	`, w.config.WorkerID, w.config.LeaseDuration.Seconds()).Scan(
		&job.ID, &job.Kind, &job.Payload, &job.DedupKey, &job.PayloadHash, &job.Attempts, &job.MaxAttempts,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, fmt.Errorf("claim durable job: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Job{}, false, fmt.Errorf("commit job claim: %w", err)
	}
	return job, true, nil
}

func (w *Worker) process(ctx context.Context, job Job) error {
	handler, exists := w.handlers[job.Kind]
	if !exists {
		return w.fail(ctx, job, "HANDLER_NOT_FOUND", true)
	}
	tx, err := w.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin job processing: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	var leaseValid bool
	err = tx.QueryRow(ctx, `
		SELECT state = 'RUNNING' AND lease_owner = $2 AND lease_expires_at > now()
		FROM platform.jobs WHERE id = $1 FOR UPDATE
	`, job.ID, w.config.WorkerID).Scan(&leaseValid)
	if errors.Is(err, pgx.ErrNoRows) {
		return errLeaseLost
	}
	if err != nil {
		return fmt.Errorf("validate job lease: %w", err)
	}
	if !leaseValid {
		return errLeaseLost
	}

	var receiptCreated bool
	err = tx.QueryRow(ctx, `
		INSERT INTO platform.inbox_receipts (consumer, event_id, payload_hash)
		VALUES ($1, $2, $3)
		ON CONFLICT (consumer, event_id) DO NOTHING
		RETURNING true
	`, job.Kind, job.DedupKey, job.PayloadHash).Scan(&receiptCreated)
	if errors.Is(err, pgx.ErrNoRows) {
		var existingHash string
		if err := tx.QueryRow(ctx, "SELECT payload_hash FROM platform.inbox_receipts WHERE consumer = $1 AND event_id = $2", job.Kind, job.DedupKey).Scan(&existingHash); err != nil {
			return fmt.Errorf("read inbox receipt: %w", err)
		}
		if existingHash != job.PayloadHash {
			if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
				return err
			}
			return w.fail(ctx, job, "DEDUP_PAYLOAD_MISMATCH", true)
		}
	} else if err != nil {
		return fmt.Errorf("create inbox receipt: %w", err)
	} else {
		if err := handler.Handle(ctx, tx, job); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if rollbackErr := tx.Rollback(context.Background()); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
				return fmt.Errorf("rollback failed job: %w", rollbackErr)
			}
			code, permanent := failureCode(err)
			return w.fail(ctx, job, code, permanent)
		}
	}

	result, err := tx.Exec(ctx, `
		UPDATE platform.jobs SET state = 'SUCCEEDED', lease_owner = NULL,
			lease_expires_at = NULL, updated_at = now(), completed_at = now()
		WHERE id = $1 AND state = 'RUNNING' AND lease_owner = $2
	`, job.ID, w.config.WorkerID)
	if err != nil {
		return fmt.Errorf("mark job succeeded: %w", err)
	}
	if result.RowsAffected() != 1 {
		return errLeaseLost
	}
	if _, err := tx.Exec(ctx, "UPDATE platform.outbox_events SET state = 'PUBLISHED', published_at = now() WHERE job_id = $1", job.ID); err != nil {
		return fmt.Errorf("publish outbox event: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit job processing: %w", err)
	}
	return nil
}

func (w *Worker) fail(ctx context.Context, job Job, code string, permanent bool) error {
	delay := w.retryDelay(job.Attempts)
	tx, err := w.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin job failure update: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	var state string
	err = tx.QueryRow(ctx, `
		UPDATE platform.jobs SET
			state = CASE WHEN $2::boolean OR attempts >= max_attempts THEN 'FAILED' ELSE 'RETRY' END,
			available_at = CASE WHEN $2::boolean OR attempts >= max_attempts THEN available_at
				ELSE now() + ($3::double precision * interval '1 second') END,
			lease_owner = NULL, lease_expires_at = NULL, last_error = $4, updated_at = now(),
			completed_at = CASE WHEN $2::boolean OR attempts >= max_attempts THEN now() ELSE NULL END
		WHERE id = $1 AND state = 'RUNNING' AND lease_owner = $5
		RETURNING state
	`, job.ID, permanent, delay.Seconds(), code, w.config.WorkerID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("mark job failed: %w", err)
	}
	if state == "FAILED" {
		if _, err := tx.Exec(ctx, "UPDATE platform.outbox_events SET state = 'FAILED' WHERE job_id = $1", job.ID); err != nil {
			return fmt.Errorf("fail outbox event: %w", err)
		}
		details, err := json.Marshal(map[string]string{"job_id": job.ID, "kind": job.Kind, "safe_error": code})
		if err != nil {
			return fmt.Errorf("encode terminal job alert: %w", err)
		}
		if _, err := createAlertTx(ctx, tx, "JOB_TERMINAL_FAILURE", "CRITICAL", "JOB_TERMINAL_FAILURE:"+job.ID, details); err != nil {
			return fmt.Errorf("create terminal job alert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit job failure update: %w", err)
	}
	return nil
}

func (w *Worker) retryDelay(attempts int) time.Duration {
	delay := w.config.RetryBaseDelay
	for index := 1; index < attempts && delay < w.config.RetryMaxDelay; index++ {
		if delay > w.config.RetryMaxDelay/2 {
			return w.config.RetryMaxDelay
		}
		delay *= 2
	}
	if delay > w.config.RetryMaxDelay {
		return w.config.RetryMaxDelay
	}
	return delay
}

type permanentError struct{ code string }

func (e permanentError) Error() string { return e.code }

func Permanent(code string) error {
	if !safeCodePattern.MatchString(code) {
		code = "PERMANENT_FAILURE"
	}
	return permanentError{code: code}
}

func failureCode(err error) (string, bool) {
	var permanent permanentError
	if errors.As(err, &permanent) {
		return permanent.code, true
	}
	return "HANDLER_FAILED", false
}

func createAlertTx(ctx context.Context, tx pgx.Tx, alertType, severity, dedupKey string, details json.RawMessage) (Alert, error) {
	id, err := newID()
	if err != nil {
		return Alert{}, err
	}
	var alert Alert
	err = tx.QueryRow(ctx, `
		INSERT INTO platform.operational_alerts (id, alert_type, severity, dedup_key, details, state)
		VALUES ($1, $2, $3, $4, $5, 'OPEN')
		ON CONFLICT (dedup_key) WHERE state = 'OPEN' DO NOTHING
		RETURNING id, alert_type, severity, dedup_key, details
	`, id, alertType, severity, dedupKey, details).Scan(&alert.ID, &alert.Type, &alert.Severity, &alert.DedupKey, &alert.Details)
	if errors.Is(err, pgx.ErrNoRows) {
		return Alert{}, nil
	}
	if err != nil {
		return Alert{}, err
	}
	return alert, nil
}
