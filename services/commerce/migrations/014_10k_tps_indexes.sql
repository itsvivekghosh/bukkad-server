-- 10K TPS Optimized Indexes
-- Run AFTER 013_commission_tiers_columns.sql

-- Coupon usage: atomic increment path (coupon validation hot path)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_coupon_usage_coupon_customer
    ON coupon_usage (coupon_id, customer_id);

-- Inventory hot path (stock reservation)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_inventory_menu_item_id
    ON inventory (menu_item_id);

-- Stock reservations: active only (reservation expiry cleanup)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_stock_reservations_active
    ON stock_reservations (menu_item_id, expires_at)
    WHERE status = 'ACTIVE';

-- Delivery assignment lookup (order -> assignment)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_delivery_assignments_order_status
    ON delivery_assignments (order_id, status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_delivery_assignments_agent_status
    ON delivery_assignments (agent_id, status);

-- Outbox relay: claim pending events (partition-aware)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_outbox_pending_claim
    ON platform_outbox_events (processed_at, retry_count, claimed_at)
    WHERE processed_at IS NULL AND retry_count < 10;

-- Payment idempotency (payment creation)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_payments_idempotency
    ON payments (idempotency_key);

-- Wallet transactions for balance lookup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_wallet_transactions_customer_created
    ON wallet_transactions (customer_id, created_at DESC);

-- Order timeline for customer history
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_order_timeline_order_created
    ON order_timeline_events (order_id, created_at DESC);

-- Settlement processing
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_restaurant_settlements_status_date
    ON restaurant_settlements (status, settlement_date);

-- Order items by menu item (for inventory sync)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_order_items_menu_item_uuid
    ON order_items (menu_item_uuid);