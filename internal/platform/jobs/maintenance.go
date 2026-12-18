package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (w *Worker) Maintenance(ctx context.Context) ([]Alert, error) {
	alerts, err := w.expireLeases(ctx)
	if err != nil {
		return nil, err
	}
	lagAlert, err := w.checkQueueLag(ctx)
	if err != nil {
		return nil, err
	}
	if lagAlert.ID != "" {
		alerts = append(alerts, lagAlert)
	}
	return alerts, nil
}

func (w *Worker) expireLeases(ctx context.Context) ([]Alert, error) {
	tx, err := w.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin lease expiration: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	rows, err := tx.Query(ctx, `
		SELECT id, attempts, max_attempts FROM platform.jobs
		WHERE state = 'RUNNING' AND lease_expires_at <= now()
		ORDER BY lease_expires_at, created_at
		FOR UPDATE SKIP LOCKED
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("select expired leases: %w", err)
	}
	type expiredJob struct {
		id          string
		attempts    int
		maxAttempts int
	}
	var expired []expiredJob
	for rows.Next() {
		var job expiredJob
		if err := rows.Scan(&job.id, &job.attempts, &job.maxAttempts); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan expired lease: %w", err)
		}
		expired = append(expired, job)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate expired leases: %w", err)
	}

	var alerts []Alert
	for _, job := range expired {
		if job.attempts >= job.maxAttempts {
			if _, err := tx.Exec(ctx, `
				UPDATE platform.jobs SET state = 'FAILED', lease_owner = NULL, lease_expires_at = NULL,
					last_error = 'LEASE_ATTEMPTS_EXHAUSTED', updated_at = now(), completed_at = now()
				WHERE id = $1 AND state = 'RUNNING'
			`, job.id); err != nil {
				return nil, fmt.Errorf("fail exhausted lease: %w", err)
			}
			if _, err := tx.Exec(ctx, "UPDATE platform.outbox_events SET state = 'FAILED' WHERE job_id = $1", job.id); err != nil {
				return nil, fmt.Errorf("fail outbox for exhausted lease: %w", err)
			}
			details, err := json.Marshal(map[string]string{"job_id": job.id, "safe_error": "LEASE_ATTEMPTS_EXHAUSTED"})
			if err != nil {
				return nil, fmt.Errorf("encode lease alert: %w", err)
			}
			alert, err := createAlertTx(ctx, tx, "JOB_TERMINAL_FAILURE", "CRITICAL", "JOB_TERMINAL_FAILURE:"+job.id, details)
			if err != nil {
				return nil, fmt.Errorf("create exhausted lease alert: %w", err)
			}
			if alert.ID != "" {
				alerts = append(alerts, alert)
			}
		} else {
			if _, err := tx.Exec(ctx, `
				UPDATE platform.jobs SET state = 'PENDING', available_at = now(), lease_owner = NULL,
					lease_expires_at = NULL, last_error = 'LEASE_EXPIRED', updated_at = now()
				WHERE id = $1 AND state = 'RUNNING'
			`, job.id); err != nil {
				return nil, fmt.Errorf("release expired lease: %w", err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit lease expiration: %w", err)
	}
	return alerts, nil
}

func (w *Worker) checkQueueLag(ctx context.Context) (Alert, error) {
	tx, err := w.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Alert{}, fmt.Errorf("begin queue lag check: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	var seconds *float64
	if err := tx.QueryRow(ctx, `
		SELECT EXTRACT(EPOCH FROM (now() - min(available_at))) FROM platform.jobs
		WHERE state IN ('PENDING', 'RETRY') AND available_at <= now()
	`).Scan(&seconds); err != nil {
		return Alert{}, fmt.Errorf("measure queue lag: %w", err)
	}
	var alert Alert
	if seconds != nil && *seconds >= w.config.QueueLagThreshold.Seconds() {
		details, err := json.Marshal(map[string]float64{"oldest_ready_seconds": *seconds})
		if err != nil {
			return Alert{}, fmt.Errorf("encode queue lag alert: %w", err)
		}
		alert, err = createAlertTx(ctx, tx, "QUEUE_LAG", "WARNING", "QUEUE_LAG", details)
		if err != nil {
			return Alert{}, fmt.Errorf("create queue lag alert: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE platform.operational_alerts SET state = 'RESOLVED', resolved_at = now()
			WHERE alert_type = 'QUEUE_LAG' AND state = 'OPEN'
		`); err != nil {
			return Alert{}, fmt.Errorf("resolve queue lag alert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Alert{}, fmt.Errorf("commit queue lag check: %w", err)
	}
	return alert, nil
}
