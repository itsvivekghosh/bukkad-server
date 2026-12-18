-- 005_dlq_columns.sql
-- Columns the Go DLQ repository inserts/updates but legacy dlq_entries lacks:
-- operations failed with SQLSTATE 42703 (last_error / resolution_notes).
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS resolution_notes TEXT NOT NULL DEFAULT '';
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMPTZ;
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS resolved_by TEXT;
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS error_code TEXT;
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS headers JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS original_queue TEXT;
ALTER TABLE IF EXISTS dlq_entries ADD COLUMN IF NOT EXISTS original_message TEXT;
