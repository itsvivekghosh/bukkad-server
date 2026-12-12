-- 008_go_schema_alignment.sql
-- Aligns the legacy (Java-era) catalog schema in the shared database with
-- the columns/types the Go catalog repositories query. Idempotent: safe to
-- run repeatedly and on both fresh (001-007) and legacy databases.
--
-- Fixes observed in E2E testing (each surfaces as SQLSTATE 42703/42883):
--   menu_items.original_price / is_available / nutrition_info / is_veg
--   menu_categories.is_active (legacy column is named `active`)
--   reviews.images, reviews.{id,restaurant_id,customer_id} UUID conversion

ALTER TABLE IF EXISTS menu_items ADD COLUMN IF NOT EXISTS original_price NUMERIC(10,2);
ALTER TABLE IF EXISTS menu_items ADD COLUMN IF NOT EXISTS is_available BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE IF EXISTS menu_items ADD COLUMN IF NOT EXISTS nutrition_info JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE IF EXISTS menu_items ADD COLUMN IF NOT EXISTS is_veg BOOLEAN NOT NULL DEFAULT false;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='menu_items' AND column_name='is_vegetarian') THEN
        UPDATE menu_items SET is_veg = is_vegetarian WHERE is_veg = false;
    END IF;
END $$;

ALTER TABLE IF EXISTS menu_categories ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='menu_categories' AND column_name='active') THEN
        UPDATE menu_categories SET is_active = active;
    END IF;
END $$;

ALTER TABLE IF EXISTS reviews ADD COLUMN IF NOT EXISTS images TEXT[] NOT NULL DEFAULT '{}';

-- reviews were created by the Java schema with BIGINT ids, while the Go
-- catalog treats every entity id as UUID. Convert (seed tables are empty
-- or dev-only; md5-derived UUIDs preserve distinctness for legacy rows).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='reviews' AND column_name='id' AND data_type='bigint') THEN
        BEGIN
            EXECUTE 'ALTER TABLE review_images DROP CONSTRAINT IF EXISTS review_images_review_id_fkey';
        EXCEPTION WHEN OTHERS THEN NULL;
        END;
        BEGIN
            EXECUTE 'ALTER TABLE reviews ALTER COLUMN id DROP IDENTITY';
        EXCEPTION WHEN OTHERS THEN NULL;
        END;
        EXECUTE 'ALTER TABLE reviews ALTER COLUMN id TYPE UUID USING (md5(id::text)::uuid)';
        BEGIN
            EXECUTE 'ALTER TABLE review_images ALTER COLUMN review_id TYPE UUID USING (md5(review_id::text)::uuid)';
            EXECUTE 'ALTER TABLE review_images ADD CONSTRAINT review_images_review_id_fkey FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE';
        EXCEPTION WHEN OTHERS THEN NULL;
        END;
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='reviews' AND column_name='restaurant_id' AND data_type='bigint') THEN
        EXECUTE 'ALTER TABLE reviews ALTER COLUMN restaurant_id TYPE UUID USING (md5(restaurant_id::text)::uuid)';
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='reviews' AND column_name='customer_id' AND data_type='bigint') THEN
        EXECUTE 'ALTER TABLE reviews ALTER COLUMN customer_id TYPE UUID USING (md5(customer_id::text)::uuid)';
    END IF;
END $$;

-- menu_item_id / order_id in reviews may also be legacy BIGINT; convert if present.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='reviews' AND column_name='menu_item_id' AND data_type='bigint') THEN
        EXECUTE 'ALTER TABLE reviews ALTER COLUMN menu_item_id TYPE UUID USING (CASE WHEN menu_item_id IS NULL THEN NULL ELSE md5(menu_item_id::text)::uuid END)';
    END IF;
END $$;
