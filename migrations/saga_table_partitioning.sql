-- Saga Table Partitioning Migration
-- Partitions saga_instances table by hash(saga_id) for 10K TPS scalability
-- Run this migration after creating the base saga_instances table

-- ============================================================================
-- STEP 1: Create partitioned table structure
-- ============================================================================

-- Create the parent partitioned table
CREATE TABLE IF NOT EXISTS saga_instances_partitioned (
    LIKE saga_instances INCLUDING ALL
) PARTITION BY HASH (saga_id);

-- ============================================================================
-- STEP 2: Create 16 hash partitions (optimal for 10K TPS)
-- 16 partitions provides good distribution for 10K TPS with even load
-- ============================================================================

DO $$
DECLARE
    i integer;
    partition_name text;
BEGIN
    FOR i IN 0..15 LOOP
        partition_name := 'saga_instances_p' || i;
        EXECUTE format(
            'CREATE TABLE IF NOT EXISTS %I PARTITION OF saga_instances_partitioned FOR VALUES WITH (MODULUS 16, REMAINDER %s)',
            partition_name, i
        );
    END LOOP;
END $$;

-- ============================================================================
-- STEP 3: Create indexes on each partition (will be created automatically
--         when we attach partitions, but we verify)
-- ============================================================================

-- Indexes on parent table are automatically propagated to partitions
-- But we need to ensure the primary key and other indexes exist
-- on the parent table before partitioning

-- ============================================================================
-- STEP 4: Swap tables (requires brief lock)
-- ============================================================================

-- Rename original table
ALTER TABLE IF EXISTS saga_instances RENAME TO saga_instances_old;

-- Rename partitioned table to original name
ALTER TABLE IF EXISTS saga_instances_partitioned RENAME TO saga_instances;

-- ============================================================================
-- STEP 5: Migrate data from old table to partitioned table
-- ============================================================================

-- Insert data from old table to new partitioned table
-- This will automatically route rows to correct partitions based on hash(saga_id)
INSERT INTO saga_instances 
SELECT * FROM saga_instances_old
ON CONFLICT (id) DO NOTHING;

-- ============================================================================
-- STEP 6: Verify data migration
-- ============================================================================

-- Check row counts match
DO $$
DECLARE
    old_count bigint;
    new_count bigint;
BEGIN
    SELECT COUNT(*) INTO old_count FROM saga_instances_old;
    SELECT COUNT(*) INTO new_count FROM saga_instances;
    
    IF old_count != new_count THEN
        RAISE EXCEPTION 'Row count mismatch: old=%, new=%', old_count, new_count;
    END IF;
    
    RAISE NOTICE 'Data migration verified: % rows migrated', new_count;
END $$;

-- ============================================================================
-- STEP 7: Drop old table (after verification)
-- ============================================================================

-- Uncomment after verifying data integrity:
-- DROP TABLE saga_instances_old;

-- ============================================================================
-- STEP 8: Verify partition distribution
-- ============================================================================

-- Check row distribution across partitions
SELECT 
    schemaname,
    tablename,
    n_live_tup as row_count,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_stat_user_tables
WHERE tablename LIKE 'saga_instances_p%'
ORDER BY tablename;

-- ============================================================================
-- INDEXES (created on parent, automatically on partitions)
-- ============================================================================

-- Primary key index (already exists on parent)
-- CREATE UNIQUE INDEX saga_instances_pkey ON saga_instances (id);

-- Indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_saga_instances_saga_id ON saga_instances (saga_id);
CREATE INDEX IF NOT EXISTS idx_saga_instances_saga_type ON saga_instances (saga_type);
CREATE INDEX IF NOT EXISTS idx_saga_instances_status ON saga_instances (status);
CREATE INDEX IF NOT EXISTS idx_saga_instances_created_at ON saga_instances (created_at);
CREATE INDEX IF NOT EXISTS idx_saga_instances_updated_at ON saga_instances (updated_at);
CREATE INDEX IF NOT EXISTS idx_saga_instances_saga_type_status ON saga_instances (saga_type, status);

-- ============================================================================
-- PARTITION MAINTENANCE FUNCTIONS
-- ============================================================================

-- Function to add new partition dynamically
CREATE OR REPLACE FUNCTION add_saga_partition(p_remainder int)
RETURNS void AS $$
DECLARE
    partition_name text;
BEGIN
    IF p_remainder < 0 OR p_remainder >= 16 THEN
        RAISE EXCEPTION 'Remainder must be between 0 and 15';
    END IF;
    
    partition_name := 'saga_instances_p' || p_remainder;
    
    EXECUTE format(
        'CREATE TABLE IF NOT EXISTS %I PARTITION OF saga_instances FOR VALUES WITH (MODULUS 16, REMAINDER %s)',
        partition_name, p_remainder
    );
    
    RAISE NOTICE 'Created partition %', partition_name;
END;
$$ LANGUAGE plpgsql;

-- Function to detach and archive old partition
CREATE OR REPLACE FUNCTION detach_saga_partition(p_remainder int, p_archive_table text DEFAULT NULL)
RETURNS void AS $$
DECLARE
    partition_name text;
    archive_name text;
BEGIN
    IF p_remainder < 0 OR p_remainder >= 16 THEN
        RAISE EXCEPTION 'Remainder must be between 0 and 15';
    END IF;
    
    partition_name := 'saga_instances_p' || p_remainder;
    
    -- Detach partition
    EXECUTE format('ALTER TABLE saga_instances DETACH PARTITION %I', partition_name);
    
    -- Optionally rename to archive table
    IF p_archive_table IS NOT NULL THEN
        archive_name := p_archive_table || '_' || partition_name;
        EXECUTE format('ALTER TABLE %I RENAME TO %I', partition_name, archive_name);
        RAISE NOTICE 'Detached and archived partition % as %', partition_name, archive_name;
    ELSE
        RAISE NOTICE 'Detached partition % (not archived)', partition_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- MONITORING QUERIES
-- ============================================================================

-- View partition sizes and row counts
-- SELECT 
--     schemaname,
--     tablename,
--     n_live_tup as row_count,
--     pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
-- FROM pg_stat_user_tables
-- WHERE tablename LIKE 'saga_instances_p%'
-- ORDER BY tablename;

-- Check for partition skew
-- SELECT 
--     tablename,
--     n_live_tup,
--     round(n_live_tup::numeric / sum(n_live_tup) OVER () * 100, 2) as pct_of_total
-- FROM pg_stat_user_tables
-- WHERE tablename LIKE 'saga_instances_p%'
-- ORDER BY n_live_tup DESC;