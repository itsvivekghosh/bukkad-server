-- Legacy dump-era schema created promo_banners.id as a BIGINT IDENTITY,
-- while catalog repositories insert explicit UUIDs (fails with 428C9).
-- Convert the PK to UUID (table is expected to be empty or trivial).
DO $$
DECLARE
    r record;
BEGIN
    FOR r IN
        SELECT conname, conrelid::regclass AS tbl
        FROM pg_constraint
        WHERE confrelid = 'promo_banners'::regclass AND contype = 'f'
    LOOP
        EXECUTE 'ALTER TABLE ' || r.tbl || ' DROP CONSTRAINT ' || quote_ident(r.conname);
    END LOOP;
END $$;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name = 'promo_banners' AND column_name = 'id'
                 AND data_type <> 'uuid') THEN
        ALTER TABLE promo_banners ALTER COLUMN id DROP IDENTITY IF EXISTS;
        ALTER TABLE promo_banners
            ALTER COLUMN id TYPE UUID USING gen_random_uuid();
        ALTER TABLE promo_banners
            ALTER COLUMN id SET DEFAULT gen_random_uuid();
    END IF;
END $$;
