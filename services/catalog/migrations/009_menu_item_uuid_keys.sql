-- Convert menu_items keys to UUID (Go catalog code uses UUID menu item and
-- restaurant IDs; the consolidated baseline is BIGINT-shaped). Referencing
-- columns in catalog-owned tables are converted alongside; FKs are dropped
-- and recreated. Legacy BIGINT values cannot be mapped across (fresh DBs
-- and Go-created rows are unaffected as Go code always wrote UUIDs).

DO $$
DECLARE
    r record;
    dropped_fks text[][] := '{}';
    tbl text;
    ref_tables text[] := ARRAY['inventory', 'inventory_reservations', 'stock_reservations', 'menu_item_variants'];
BEGIN
    -- Record + drop FKs referencing menu_items(id)
    FOR r IN
        SELECT con.conname AS conname, rel.relname AS table_name,
               (SELECT a.attname FROM pg_attribute a WHERE a.attrelid = con.conrelid AND a.attnum = ANY(con.conkey) LIMIT 1) AS column_name
        FROM pg_constraint con
        JOIN pg_class rel ON rel.oid = con.conrelid
        JOIN pg_class frel ON frel.oid = con.confrelid
        WHERE con.contype = 'f' AND frel.relname = 'menu_items'
    LOOP
        dropped_fks := dropped_fks || ARRAY[[r.table_name, r.conname, r.column_name]];
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', r.table_name, r.conname);
    END LOOP;

    -- Drop FK from menu_items.restaurant_id -> restaurants(id) if present
    FOR r IN
        SELECT con.conname AS conname
        FROM pg_constraint con
        JOIN pg_class rel ON rel.oid = con.conrelid
        JOIN pg_class frel ON frel.oid = con.confrelid
        WHERE con.contype = 'f' AND rel.relname = 'menu_items' AND frel.relname = 'restaurants'
    LOOP
        EXECUTE format('ALTER TABLE menu_items DROP CONSTRAINT %I', r.conname);
    END LOOP;

    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'menu_items' AND column_name = 'id' AND data_type = 'bigint') THEN
        ALTER TABLE menu_items ALTER COLUMN id DROP IDENTITY IF EXISTS;
        ALTER TABLE menu_items ALTER COLUMN id TYPE UUID USING gen_random_uuid();
        ALTER TABLE menu_items ALTER COLUMN id SET DEFAULT gen_random_uuid();
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'menu_items' AND column_name = 'restaurant_id' AND data_type = 'bigint') THEN
        ALTER TABLE menu_items ALTER COLUMN restaurant_id TYPE UUID USING gen_random_uuid();
    END IF;

    FOREACH tbl IN ARRAY ref_tables LOOP
        IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = tbl AND column_name = 'menu_item_id' AND data_type = 'bigint') THEN
            EXECUTE format('ALTER TABLE %I ALTER COLUMN menu_item_id TYPE UUID USING gen_random_uuid()', tbl);
        END IF;
    END LOOP;

    -- Convert any remaining referencing columns captured from dropped FKs
    FOR i IN 1 .. coalesce(array_length(dropped_fks, 1), 0) LOOP
        tbl := dropped_fks[i][1];
        IF EXISTS (
            SELECT 1 FROM information_schema.columns
            WHERE table_name = tbl AND column_name = dropped_fks[i][3] AND data_type = 'bigint'
        ) THEN
            EXECUTE format('ALTER TABLE %I ALTER COLUMN %I TYPE UUID USING gen_random_uuid()', tbl, dropped_fks[i][3]);
        END IF;
    END LOOP;

    -- Recreate FKs referencing menu_items(id)
    FOR i IN 1 .. coalesce(array_length(dropped_fks, 1), 0) LOOP
        EXECUTE format(
            'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (%I) REFERENCES menu_items(id)',
            dropped_fks[i][1], dropped_fks[i][2], dropped_fks[i][3]
        );
    END LOOP;

    -- Recreate menu_items -> restaurants FK
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'menu_items') THEN
        BEGIN
            ALTER TABLE menu_items ADD CONSTRAINT menu_items_restaurant_id_fkey FOREIGN KEY (restaurant_id) REFERENCES restaurants(id);
        EXCEPTION WHEN duplicate_object THEN
            NULL;
        END;
    END IF;
END $$;
