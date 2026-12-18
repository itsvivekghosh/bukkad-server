-- Columns expected by the Go menu item repository but absent from the
-- consolidated baseline (is_available exists there instead of is_active).
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS tags TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS nutrition_info JSONB NOT NULL DEFAULT '{}'::jsonb;
UPDATE menu_items SET is_active = is_available WHERE is_active IS DISTINCT FROM is_available;
