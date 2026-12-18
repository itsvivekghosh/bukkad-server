-- 003_orders_go_columns.sql
-- Adds the Go order columns that the inline Migrate() schema expects but
-- databases created from the older inline schema are missing. Without
-- these, every order INSERT/SELECT fails with SQLSTATE 42703
-- (e.g. column "live_eta_at" does not exist).

ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS live_eta_minutes INTEGER;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS live_eta_at TIMESTAMPTZ;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS fulfillment_type VARCHAR(50);
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS device_id VARCHAR(100);
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS guest_phone VARCHAR(20);
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS gift_message TEXT;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS recipient_name VARCHAR(255);
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS recipient_phone VARCHAR(20);
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS coupon_id BIGINT;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS version INTEGER NOT NULL DEFAULT 1;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS cancellation_reason TEXT;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS cancelled_by BIGINT;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS tax DECIMAL(10,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS total DECIMAL(10,2) NOT NULL DEFAULT 0;
-- Legacy DBs may have `total` NOT NULL without a default; the Go INSERT
-- writes total_amount (not total), so default it from total_amount.
ALTER TABLE IF EXISTS orders ALTER COLUMN total SET DEFAULT 0;
UPDATE orders SET total = total_amount WHERE total IS NULL;

-- order_items: Go schema uses item_name + special_instructions; legacy
-- databases created from the older inline schema have `name` instead.
ALTER TABLE IF EXISTS order_items ADD COLUMN IF NOT EXISTS item_name VARCHAR(255);
ALTER TABLE IF EXISTS order_items ADD COLUMN IF NOT EXISTS special_instructions TEXT;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='order_items' AND column_name='name') THEN
        UPDATE order_items SET item_name = name WHERE item_name IS NULL;
    END IF;
END $$;

-- Resync identity sequences after legacy/manual inserts with explicit ids
-- (otherwise every new order fails with duplicate key on orders_pkey).
SELECT setval('orders_id_seq', COALESCE((SELECT MAX(id) FROM orders), 1), true);
SELECT setval('order_items_id_seq', COALESCE((SELECT MAX(id) FROM order_items), 1), true);

-- order_timeline_events: Go timeline repository selects/inserts
-- actor_id/actor_role, which legacy schemas lack (42703 on every
-- timeline read, which also masked GetOrder as 404).
ALTER TABLE IF EXISTS order_timeline_events ADD COLUMN IF NOT EXISTS actor_id BIGINT;
ALTER TABLE IF EXISTS order_timeline_events ADD COLUMN IF NOT EXISTS actor_role VARCHAR(50);
