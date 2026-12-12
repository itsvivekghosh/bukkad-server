-- 005_cart_columns.sql
-- carts/cart_items in databases created from the older inline schema lack
-- columns the Go repositories require (carts.status, cart_items.special_instructions).
ALTER TABLE IF EXISTS carts ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE';
ALTER TABLE IF EXISTS cart_items ADD COLUMN IF NOT EXISTS special_instructions TEXT;
UPDATE carts SET status = 'ACTIVE' WHERE status IS NULL OR status = '';
