package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stardate.app/backend/internal/platform/database"
	migrations "stardate.app/backend/migrations/postgres"
)

func TestDurableJobRetryAndOutbox(t *testing.T) {
	pool, ctx := setupJobTest(t)
	worker := newTestWorker(t, pool, "retry-worker")
	calls := 0
	mustRegister(t, worker, "retry", HandlerFunc(func(ctx context.Context, tx pgx.Tx, job Job) error {
		calls++
		if calls == 1 {
			return errors.New("private-message")
		}
		_, err := tx.Exec(ctx, "INSERT INTO platform.test_effects (job_id) VALUES ($1)", job.ID)
		return err
	}))
	enqueueTestJob(t, ctx, pool, testJob("retry-1", "retry"), &OutboxEvent{ID: "event-retry-1", Type: "test.event", Payload: json.RawMessage(`{"reference":"retry-1"}`)})

	processed, err := worker.RunOnce(ctx)
	if err != nil || !processed {
		t.Fatalf("first RunOnce = %v/%v", processed, err)
	}
	assertJobState(t, ctx, pool, "retry-1", "RETRY", 1)
	var lastError string
	if err := pool.QueryRow(ctx, "SELECT last_error FROM platform.jobs WHERE id = 'retry-1'").Scan(&lastError); err != nil {
		t.Fatal(err)
	}
	if lastError != "HANDLER_FAILED" || strings.Contains(lastError, "private-message") {
		t.Fatalf("unsafe last error = %q", lastError)
	}
	time.Sleep(5 * time.Millisecond)
	processed, err = worker.RunOnce(ctx)
	if err != nil || !processed {
		t.Fatalf("second RunOnce = %v/%v", processed, err)
	}
	assertJobState(t, ctx, pool, "retry-1", "SUCCEEDED", 2)
	assertCount(t, ctx, pool, "platform.test_effects", 1)
	assertCount(t, ctx, pool, "platform.inbox_receipts", 1)
	assertOutboxState(t, ctx, pool, "event-retry-1", "PUBLISHED")
	processed, err = worker.RunOnce(ctx)
	if err != nil || processed {
		t.Fatalf("empty RunOnce = %v/%v", processed, err)
	}
	assertCount(t, ctx, pool, "platform.test_effects", 1)
}

func TestDurableJobConcurrentWorkers(t *testing.T) {
	pool, ctx := setupJobTest(t)
	first := newTestWorker(t, pool, "worker-a")
	second := newTestWorker(t, pool, "worker-b")
	var effects atomic.Int32
	handler := HandlerFunc(func(ctx context.Context, tx pgx.Tx, job Job) error {
		effects.Add(1)
		_, err := tx.Exec(ctx, "INSERT INTO platform.test_effects (job_id) VALUES ($1)", job.ID)
		return err
	})
	mustRegister(t, first, "concurrent", handler)
	mustRegister(t, second, "concurrent", handler)
	enqueueTestJob(t, ctx, pool, testJob("concurrent-1", "concurrent"), nil)

	var wait sync.WaitGroup
	wait.Add(2)
	errorsChannel := make(chan error, 2)
	for _, worker := range []*Worker{first, second} {
		go func(worker *Worker) {
			defer wait.Done()
			_, err := worker.RunOnce(ctx)
			errorsChannel <- err
		}(worker)
	}
	wait.Wait()
	close(errorsChannel)
	for err := range errorsChannel {
		if err != nil {
			t.Fatalf("concurrent RunOnce: %v", err)
		}
	}
	if effects.Load() != 1 {
		t.Fatalf("handler effects = %d, want 1", effects.Load())
	}
	assertCount(t, ctx, pool, "platform.test_effects", 1)
	assertCount(t, ctx, pool, "platform.inbox_receipts", 1)
}

func TestDurableJobLeaseRecovery(t *testing.T) {
	pool, ctx := setupJobTest(t)
	enqueueTestJob(t, ctx, pool, testJob("crash-1", "crash"), nil)
	if _, err := pool.Exec(ctx, `
		UPDATE platform.jobs SET state = 'RUNNING', attempts = 1,
			lease_owner = 'crashed-worker', lease_expires_at = now() - interval '1 second'
		WHERE id = 'crash-1'
	`); err != nil {
		t.Fatal(err)
	}
	worker := newTestWorker(t, pool, "recovery-worker")
	mustRegister(t, worker, "crash", HandlerFunc(func(ctx context.Context, tx pgx.Tx, job Job) error {
		_, err := tx.Exec(ctx, "INSERT INTO platform.test_effects (job_id) VALUES ($1)", job.ID)
		return err
	}))
	if _, err := worker.Maintenance(ctx); err != nil {
		t.Fatalf("maintenance: %v", err)
	}
	assertJobState(t, ctx, pool, "crash-1", "PENDING", 1)
	processed, err := worker.RunOnce(ctx)
	if err != nil || !processed {
		t.Fatalf("recovery RunOnce = %v/%v", processed, err)
	}
	assertJobState(t, ctx, pool, "crash-1", "SUCCEEDED", 2)
	assertCount(t, ctx, pool, "platform.test_effects", 1)
}

func TestDurableJobDedupAcrossJobs(t *testing.T) {
	pool, ctx := setupJobTest(t)
	worker := newTestWorker(t, pool, "dedup-worker")
	var effects atomic.Int32
	mustRegister(t, worker, "dedup", HandlerFunc(func(ctx context.Context, tx pgx.Tx, job Job) error {
		effects.Add(1)
		_, err := tx.Exec(ctx, "INSERT INTO platform.test_effects (job_id) VALUES ($1)", job.ID)
		return err
	}))
	first := testJob("dedup-1", "dedup")
	first.DedupKey = "shared-event"
	second := testJob("dedup-2", "dedup")
	second.DedupKey = "shared-event"
	second.Payload = first.Payload
	enqueueTestJob(t, ctx, pool, first, nil)
	enqueueTestJob(t, ctx, pool, second, nil)
	for range 2 {
		processed, err := worker.RunOnce(ctx)
		if err != nil || !processed {
			t.Fatalf("dedup RunOnce = %v/%v", processed, err)
		}
	}
	if effects.Load() != 1 {
		t.Fatalf("handler calls = %d, want 1", effects.Load())
	}
	assertCount(t, ctx, pool, "platform.inbox_receipts", 1)
	assertJobState(t, ctx, pool, "dedup-2", "SUCCEEDED", 1)
}

func TestDurableJobTerminalFailureAndQueueLag(t *testing.T) {
	pool, ctx := setupJobTest(t)
	worker := newTestWorker(t, pool, "failure-worker")
	mustRegister(t, worker, "failure", HandlerFunc(func(context.Context, pgx.Tx, Job) error {
		return errors.New("private-message")
	}))
	job := testJob("failure-1", "failure")
	job.MaxAttempts = 1
	enqueueTestJob(t, ctx, pool, job, &OutboxEvent{ID: "event-failure-1", Type: "test.event", Payload: json.RawMessage(`{"reference":"failure-1"}`)})
	processed, err := worker.RunOnce(ctx)
	if err != nil || !processed {
		t.Fatalf("failure RunOnce = %v/%v", processed, err)
	}
	assertJobState(t, ctx, pool, "failure-1", "FAILED", 1)
	assertOutboxState(t, ctx, pool, "event-failure-1", "FAILED")
	assertCount(t, ctx, pool, "platform.operational_alerts", 1)
	var alertDetails string
	if err := pool.QueryRow(ctx, "SELECT details::text FROM platform.operational_alerts WHERE dedup_key = 'JOB_TERMINAL_FAILURE:failure-1'").Scan(&alertDetails); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(alertDetails, "private-message") || !strings.Contains(alertDetails, "HANDLER_FAILED") {
		t.Fatalf("unsafe alert details = %s", alertDetails)
	}

	lagJob := testJob("lag-1", "lag")
	past := time.Now().Add(-time.Hour)
	lagJob.AvailableAt = &past
	enqueueTestJob(t, ctx, pool, lagJob, nil)
	if _, err := pool.Exec(ctx, "UPDATE platform.jobs SET available_at = $1 WHERE id = 'lag-1'", past); err != nil {
		t.Fatal(err)
	}
	lagWorker := newTestWorker(t, pool, "lag-worker")
	lagWorker.config.QueueLagThreshold = time.Millisecond
	alerts, err := lagWorker.Maintenance(ctx)
	if err != nil {
		t.Fatalf("queue lag maintenance: %v", err)
	}
	if len(alerts) != 1 || alerts[0].Type != "QUEUE_LAG" {
		t.Fatalf("queue lag alerts = %+v", alerts)
	}
	alerts, err = lagWorker.Maintenance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 0 {
		t.Fatalf("duplicate queue lag alerts = %+v", alerts)
	}
	assertCount(t, ctx, pool, "platform.operational_alerts", 2)
}

func TestDurableJobUnknownHandler(t *testing.T) {
	pool, ctx := setupJobTest(t)
	worker := newTestWorker(t, pool, "unknown-worker")
	job := testJob("unknown-1", "unknown")
	enqueueTestJob(t, ctx, pool, job, nil)
	processed, err := worker.RunOnce(ctx)
	if err != nil || !processed {
		t.Fatalf("unknown handler RunOnce = %v/%v", processed, err)
	}
	assertJobState(t, ctx, pool, "unknown-1", "FAILED", 1)
	assertCount(t, ctx, pool, "platform.operational_alerts", 1)
}

func TestEnqueueOutboxAtomicity(t *testing.T) {
	pool, ctx := setupJobTest(t)
	enqueueTestJob(t, ctx, pool, testJob("atomic-1", "atomic"), &OutboxEvent{ID: "shared-outbox", Type: "test.event", Payload: json.RawMessage(`{"reference":"atomic-1"}`)})
	err := Enqueue(ctx, pool, testJob("atomic-2", "atomic"), &OutboxEvent{ID: "shared-outbox", Type: "test.event", Payload: json.RawMessage(`{"reference":"atomic-2"}`)})
	if err == nil {
		t.Fatal("Enqueue accepted a duplicate outbox event")
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM platform.jobs WHERE id = 'atomic-2'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("job insert survived the outbox transaction rollback")
	}
}

func setupJobTest(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	if os.Getenv("STARDATE_TEST_DATABASE_URL") == "" {
		t.Skip("STARDATE_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	pool, err := database.OpenFromEnv(ctx, func(key string) string {
		if key == "DATABASE_URL" {
			return os.Getenv("STARDATE_TEST_DATABASE_URL")
		}
		return ""
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA IF EXISTS platform CASCADE"); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if _, err := database.Migrate(ctx, pool.Pool, migrations.FS); err != nil {
		t.Fatalf("migrate schema: %v", err)
	}
	if _, err := pool.Exec(ctx, "CREATE TABLE platform.test_effects (job_id TEXT PRIMARY KEY)"); err != nil {
		t.Fatalf("create effects table: %v", err)
	}
	return pool.Pool, ctx
}

func newTestWorker(t *testing.T, pool *pgxpool.Pool, id string) *Worker {
	t.Helper()
	worker, err := NewWorker(pool, nil, Config{
		WorkerID: id, PollInterval: time.Millisecond, MaintenanceInterval: 10 * time.Millisecond,
		LeaseDuration: time.Second, QueueLagThreshold: time.Hour,
		RetryBaseDelay: time.Millisecond, RetryMaxDelay: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("new worker: %v", err)
	}
	return worker
}

func testJob(id, kind string) Job {
	return Job{ID: id, Kind: kind, Payload: json.RawMessage(fmt.Sprintf(`{"reference":%q}`, id)), MaxAttempts: 3}
}

func enqueueTestJob(t *testing.T, ctx context.Context, pool *pgxpool.Pool, job Job, event *OutboxEvent) {
	t.Helper()
	if err := Enqueue(ctx, pool, job, event); err != nil {
		t.Fatalf("enqueue job: %v", err)
	}
}

func mustRegister(t *testing.T, worker *Worker, kind string, handler Handler) {
	t.Helper()
	if err := worker.Register(kind, handler); err != nil {
		t.Fatalf("register handler: %v", err)
	}
}

func assertJobState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id, state string, attempts int) {
	t.Helper()
	var actualState string
	var actualAttempts int
	if err := pool.QueryRow(ctx, "SELECT state, attempts FROM platform.jobs WHERE id = $1", id).Scan(&actualState, &actualAttempts); err != nil {
		t.Fatal(err)
	}
	if actualState != state || actualAttempts != attempts {
		t.Fatalf("job %s = %s/%d, want %s/%d", id, actualState, actualAttempts, state, attempts)
	}
}

func assertOutboxState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, id, state string) {
	t.Helper()
	var actual string
	if err := pool.QueryRow(ctx, "SELECT state FROM platform.outbox_events WHERE id = $1", id).Scan(&actual); err != nil {
		t.Fatal(err)
	}
	if actual != state {
		t.Fatalf("outbox %s = %s, want %s", id, actual, state)
	}
}

func assertCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, table string, expected int) {
	t.Helper()
	if !identifierPattern.MatchString(table) {
		t.Fatalf("invalid table %q", table)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != expected {
		t.Fatalf("%s count = %d, want %d", table, count, expected)
	}
}
