-- reviews.customer_id: BIGINT -> UUID (Go catalog identifies customers by
-- identity UUIDs). Existing rows (if any) cannot be mapped across ID
-- systems and are reassigned fresh UUIDs.
ALTER TABLE reviews ALTER COLUMN customer_id TYPE UUID USING gen_random_uuid();

-- menu_versions: columns expected by the Go repository.
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS label TEXT NOT NULL DEFAULT '';
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'DRAFT';
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ;
