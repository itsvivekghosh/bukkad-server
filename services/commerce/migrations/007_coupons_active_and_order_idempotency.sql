-- 007_coupons_active_and_order_idempotency.sql
-- coupons: Go insert writes `active`; legacy DB has is_active only.
ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS restaurant_id BIGINT;
-- orders: Go insert writes idempotency_key; legacy DBs lack the column.
ALTER TABLE IF EXISTS orders ADD COLUMN IF NOT EXISTS idempotency_key TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS uq_orders_idempotency_key ON orders(idempotency_key) WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';
