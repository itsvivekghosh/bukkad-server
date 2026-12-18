-- Legacy dump-era schema created menu_categories.id as a BIGINT identity
-- and menu_items.category_id as BIGINT, while catalog repositories treat
-- category ids as UUIDs everywhere (inserting explicit UUIDs fails with
-- 428C9/22P02). Convert both columns to UUID compatibly.
DO $$
DECLARE
    r record;
BEGIN
    FOR r IN
        SELECT conname FROM pg_constraint
        WHERE conrelid = 'menu_items'::regclass AND contype = 'f'
          AND pg_get_constraintdef(oid) ILIKE '%menu_categories%'
    LOOP
        EXECUTE 'ALTER TABLE menu_items DROP CONSTRAINT ' || quote_ident(r.conname);
    END LOOP;
END $$;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'menu_categories' AND column_name = 'id'
                 AND data_type <> 'uuid') THEN
        ALTER TABLE menu_categories ALTER COLUMN id DROP IDENTITY IF EXISTS;
        ALTER TABLE menu_categories
            ALTER COLUMN id TYPE UUID USING gen_random_uuid();
        ALTER TABLE menu_categories
            ALTER COLUMN id SET DEFAULT gen_random_uuid();
    END IF;
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'menu_items' AND column_name = 'category_id'
                 AND data_type <> 'uuid') THEN
        ALTER TABLE menu_items
            ALTER COLUMN category_id TYPE UUID USING gen_random_uuid();
    END IF;
END $$;

-- Restore referential integrity dropped above: items must reference a
-- real menu category (FK violations surface as 400s in the update path).
UPDATE menu_items SET category_id = NULL
WHERE category_id IS NOT NULL
  AND category_id NOT IN (SELECT id FROM menu_categories);
ALTER TABLE menu_items DROP CONSTRAINT IF EXISTS fk_menu_items_category;
ALTER TABLE menu_items ADD CONSTRAINT fk_menu_items_category
    FOREIGN KEY (category_id) REFERENCES menu_categories(id) ON DELETE SET NULL;
