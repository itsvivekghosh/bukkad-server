-- Platform outbox table (UUID-keyed) used by platform/outbox SQLRepository.
-- Kept distinct from legacy per-service outbox_events tables (BIGINT
-- identities) so shared-database deployments do not collide.
CREATE TABLE IF NOT EXISTS platform_outbox_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id TEXT NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    payload TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    processed_at TIMESTAMPTZ,
    claimed_at TIMESTAMPTZ,
    claimed_by TEXT,
    published_at TIMESTAMPTZ,
    retry_count INT NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_platform_outbox_unprocessed ON platform_outbox_events(created_at) WHERE processed_at IS NULL;

ALTER TABLE platform_outbox_events ADD COLUMN IF NOT EXISTS claimed_at TIMESTAMPTZ;
ALTER TABLE platform_outbox_events ADD COLUMN IF NOT EXISTS claimed_by TEXT;
