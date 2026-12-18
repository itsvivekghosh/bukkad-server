-- Zone surge pricing rules (used by delivery service surge CRUD).
CREATE TABLE IF NOT EXISTS zone_surge_rules (
    id BIGSERIAL PRIMARY KEY,
    zone_id BIGINT NOT NULL,
    day_of_week INT,
    start_time TEXT NOT NULL DEFAULT '00:00',
    end_time TEXT NOT NULL DEFAULT '23:59',
    multiplier DOUBLE PRECISION NOT NULL DEFAULT 1.0,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_zone_surge_rules_zone_active
    ON zone_surge_rules (zone_id, active);
