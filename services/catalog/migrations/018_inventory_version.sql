-- Add version column to inventory for optimistic locking (10K TPS optimization)
-- Run AFTER 017_menu_category_uuid_types.sql

ALTER TABLE inventory 
    ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;

-- Index for optimistic locking CAS operations
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_inventory_version
    ON inventory (menu_item_id, version);

-- Comment
COMMENT ON COLUMN inventory.version IS 'Optimistic lock version for CAS updates (incremented on each reserve/release)';