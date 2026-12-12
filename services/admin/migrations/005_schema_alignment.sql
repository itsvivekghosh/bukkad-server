-- Align consolidated-baseline tables with Go repository column expectations.

-- fraud_events: Go queries select order_id, reason, amount.
ALTER TABLE fraud_events ADD COLUMN IF NOT EXISTS order_id BIGINT;
ALTER TABLE fraud_events ADD COLUMN IF NOT EXISTS reason TEXT NOT NULL DEFAULT '';
ALTER TABLE fraud_events ADD COLUMN IF NOT EXISTS amount DOUBLE PRECISION NOT NULL DEFAULT 0;
UPDATE fraud_events SET reason = COALESCE(details, '') WHERE reason = '' AND details IS NOT NULL;

-- feature_flags: Go queries select key, name, description, rules, rollout_pct, updated_at, created_by.
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS key TEXT;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS rules TEXT NOT NULL DEFAULT '{}';
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS rollout_pct INT NOT NULL DEFAULT 100;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS created_by UUID;
UPDATE feature_flags SET key = flag_name WHERE key IS NULL;
UPDATE feature_flags SET name = flag_name WHERE name = '';

-- analytics_export_tasks: Go queries use type/filter_json/file_path/file_size/record_count/error_message/started_at/completed_at.
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS type TEXT NOT NULL DEFAULT '';
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS filter_json TEXT NOT NULL DEFAULT '{}';
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS file_path TEXT NOT NULL DEFAULT '';
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS file_size BIGINT NOT NULL DEFAULT 0;
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS record_count INT NOT NULL DEFAULT 0;
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS error_message TEXT NOT NULL DEFAULT '';
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ;
ALTER TABLE analytics_export_tasks ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;
UPDATE analytics_export_tasks SET type = export_type WHERE type = '';
UPDATE analytics_export_tasks SET file_path = file_url WHERE file_path = '' AND file_url IS NOT NULL;
UPDATE analytics_export_tasks SET filter_json = filters WHERE (filter_json = '{}' OR filter_json IS NULL) AND filters IS NOT NULL;
