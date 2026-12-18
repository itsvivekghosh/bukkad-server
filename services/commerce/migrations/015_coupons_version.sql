-- Add version column to coupons for optimistic locking (10K TPS optimization)
-- Run AFTER 013_commission_tiers_columns.sql

ALTER TABLE coupons 
    ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;

-- Index for optimistic locking CAS operations
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_coupons_version
    ON coupons (id, version);

COMMENT ON COLUMN coupons.version IS 'Optimistic lock version for CAS updates (incremented on each usage)';