-- Cross-service restaurant identity: catalog restaurants use UUID primary
-- keys while commerce orders/settlements key restaurants by BIGINT.
-- restaurant_uuid carries the catalog UUID alongside the legacy BIGINT id
-- so catalog-side analytics/settlements can join by either identifier.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS restaurant_uuid UUID;
ALTER TABLE restaurant_settlements ADD COLUMN IF NOT EXISTS restaurant_uuid UUID;

CREATE INDEX IF NOT EXISTS idx_orders_restaurant_uuid ON orders(restaurant_uuid);
CREATE INDEX IF NOT EXISTS idx_restaurant_settlements_restaurant_uuid ON restaurant_settlements(restaurant_uuid);
