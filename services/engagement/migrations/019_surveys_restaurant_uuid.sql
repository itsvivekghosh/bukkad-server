-- surveys.restaurant_id: VARCHAR -> UUID to match Go service queries
-- (earlier 006 migration created it as character varying).
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'surveys' AND column_name = 'restaurant_id' AND data_type = 'character varying'
    ) THEN
        ALTER TABLE surveys ALTER COLUMN restaurant_id TYPE UUID USING restaurant_id::uuid;
    END IF;
END $$;
