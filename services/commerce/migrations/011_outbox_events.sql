-- 011_outbox_events.sql
-- Legacy commerce outbox table queried by internal/outbox OutboxProcessor
-- and written transactionally by order/payment repositories. It existed in
-- early DBs but is created by no migration, so fresh DBs fail every order
-- create with SQLSTATE 42P01 (relation "outbox_events" does not exist).
CREATE TABLE IF NOT EXISTS outbox_events (
    id BIGSERIAL PRIMARY KEY,
    event_type TEXT NOT NULL,
    aggregate_type TEXT NOT NULL DEFAULT '',
    aggregate_id BIGINT NOT NULL DEFAULT 0,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'PENDING',
    retry_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    processing_started_at TIMESTAMPTZ,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_outbox_events_pending
    ON outbox_events(created_at) WHERE status = 'PENDING';
