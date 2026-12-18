CREATE TABLE platform.jobs (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    payload JSONB NOT NULL,
    dedup_key TEXT NOT NULL,
    payload_hash TEXT NOT NULL CHECK (length(payload_hash) = 64),
    state TEXT NOT NULL CHECK (state IN ('PENDING', 'RUNNING', 'RETRY', 'SUCCEEDED', 'FAILED')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts INTEGER NOT NULL CHECK (max_attempts BETWEEN 1 AND 100),
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    lease_owner TEXT,
    lease_expires_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX jobs_claim_idx ON platform.jobs (available_at, created_at)
    WHERE state IN ('PENDING', 'RETRY');
CREATE INDEX jobs_lease_idx ON platform.jobs (lease_expires_at)
    WHERE state = 'RUNNING';

CREATE TABLE platform.outbox_events (
    id TEXT PRIMARY KEY,
    job_id TEXT NOT NULL UNIQUE REFERENCES platform.jobs(id),
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('PENDING', 'PUBLISHED', 'FAILED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE TABLE platform.inbox_receipts (
    consumer TEXT NOT NULL,
    event_id TEXT NOT NULL,
    payload_hash TEXT NOT NULL CHECK (length(payload_hash) = 64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, event_id)
);

CREATE TABLE platform.operational_alerts (
    id TEXT PRIMARY KEY,
    alert_type TEXT NOT NULL CHECK (alert_type IN ('JOB_TERMINAL_FAILURE', 'QUEUE_LAG')),
    severity TEXT NOT NULL CHECK (severity IN ('WARNING', 'CRITICAL')),
    dedup_key TEXT NOT NULL,
    details JSONB NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('OPEN', 'RESOLVED')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX operational_alerts_open_dedup_idx
    ON platform.operational_alerts (dedup_key)
    WHERE state = 'OPEN';
