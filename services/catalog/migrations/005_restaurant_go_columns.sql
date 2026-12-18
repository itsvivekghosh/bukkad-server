-- Align restaurants with the Go catalog model/repository queries.
-- The consolidated baseline is Java-shaped (BIGINT id, cuisine_id NOT NULL,
-- avg_rating/total_reviews names); Go code uses UUID ids and
-- city/state/pincode/lat/lng/email/rating/review_count/min_order/
-- delivery_time/cuisines/tags/opening_hours columns.
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS city TEXT NOT NULL DEFAULT '';
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS state TEXT NOT NULL DEFAULT '';
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS pincode TEXT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS latitude NUMERIC(10,7);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS longitude NUMERIC(10,7);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS email TEXT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS rating NUMERIC(3,2) DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS review_count INT DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS min_order NUMERIC(10,2) DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS delivery_time INT DEFAULT 30;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS cuisines TEXT[] DEFAULT '{}';
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS tags TEXT[] DEFAULT '{}';
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS opening_hours TEXT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS owner_id BIGINT;

DO $$
DECLARE
    r record;
    tbl text;
    fk_tables text[] := ARRAY['dynamic_pricing_rules', 'menu_categories', 'menu_items', 'menu_versions', 'restaurant_ratings_summary', 'reviews'];
BEGIN
    -- Drop FKs referencing restaurants(id) so the PK type can change.
    FOR r IN
        SELECT con.conname AS conname, rel.relname AS table_name
        FROM pg_constraint con
        JOIN pg_class rel ON rel.oid = con.conrelid
        JOIN pg_class frel ON frel.oid = con.confrelid
        WHERE con.contype = 'f' AND frel.relname = 'restaurants'
    LOOP
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', r.table_name, r.conname);
    END LOOP;

    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'restaurants' AND column_name = 'id' AND data_type = 'bigint'
    ) THEN
        ALTER TABLE restaurants ALTER COLUMN id DROP IDENTITY IF EXISTS;
        ALTER TABLE restaurants ALTER COLUMN id TYPE UUID USING gen_random_uuid();
        ALTER TABLE restaurants ALTER COLUMN id SET DEFAULT gen_random_uuid();
    END IF;

    -- Convert referencing restaurant_id columns to UUID (Go code uses UUID
    -- restaurant ids; legacy BIGINT values cannot be mapped).
    FOREACH tbl IN ARRAY fk_tables LOOP
        IF EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_name = tbl AND column_name = 'restaurant_id' AND data_type = 'bigint'
        ) THEN
            EXECUTE format('ALTER TABLE %I ALTER COLUMN restaurant_id TYPE UUID USING gen_random_uuid()', tbl);
        END IF;
        IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = tbl) THEN
            EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (restaurant_id) REFERENCES restaurants(id)', tbl, tbl || '_restaurant_id_fkey');
        END IF;
    END LOOP;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'restaurants' AND column_name = 'cuisine_id' AND is_nullable = 'NO'
    ) THEN
        ALTER TABLE restaurants ALTER COLUMN cuisine_id DROP NOT NULL;
    END IF;
END $$;
