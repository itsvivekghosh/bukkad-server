-- Composite indexes for the hot order-list queries (customer/restaurant
-- order history with recency ordering). Single-column indexes already
-- exist in 001; these support the (owner, created_at DESC) access paths
-- used by ListOrdersByCustomerOptimized and restaurant order lists.
CREATE INDEX IF NOT EXISTS idx_orders_customer_created
    ON orders (customer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_restaurant_status_created
    ON orders (restaurant_id, status, created_at DESC);
