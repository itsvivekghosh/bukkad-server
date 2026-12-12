-- 009_owner_busy_settlements_columns.sql
-- Columns the Go catalog repositories require but legacy (Java-era)
-- databases lack:
--   restaurants.owner_id / busy_mode / busy_until  (owner dashboard + busy mode)
--   restaurant_settlements.settlement_run_id / restaurant_uuid
ALTER TABLE IF EXISTS restaurants ADD COLUMN IF NOT EXISTS owner_id UUID;
ALTER TABLE IF EXISTS restaurants ADD COLUMN IF NOT EXISTS busy_mode BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE IF EXISTS restaurants ADD COLUMN IF NOT EXISTS busy_until TIMESTAMPTZ;

ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS settlement_run_id BIGINT;
ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS restaurant_uuid UUID;
