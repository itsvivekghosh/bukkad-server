-- Go catalog repositories query cuisines.is_active/created_at/updated_at;
-- the consolidated baseline carries the legacy `active` column only.
ALTER TABLE cuisines ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE cuisines ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE cuisines ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'cuisines' AND column_name = 'active') THEN
        UPDATE cuisines SET is_active = active;
    END IF;
END $$;
