-- Payment/settlement repositories read min_orders/max_orders/commission_rate/is_active
-- from commission_tiers, while the legacy auto-created table shapes them as
-- min_order_count/max_order_count/commission_pct/active. Add the expected
-- columns (backfilled) so both shapes work on a shared database.
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS min_orders INTEGER;
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS max_orders INTEGER;
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS commission_rate NUMERIC(5,2);
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
UPDATE commission_tiers SET min_orders = min_order_count WHERE min_orders IS NULL;
UPDATE commission_tiers SET max_orders = max_order_count WHERE max_orders IS NULL;
UPDATE commission_tiers SET commission_rate = commission_pct WHERE commission_rate IS NULL;
UPDATE commission_tiers SET is_active = active WHERE active IS NOT NULL;
