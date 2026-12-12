-- DB-backed idempotency for order creation (race-safe complement to the
-- Redis fast-path check): concurrent retries with the same key collapse
-- onto a single orders row via the partial unique index.
ALTER TABLE orders ADD COLUMN IF NOT EXISTS idempotency_key TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS uq_orders_idempotency_key
    ON orders (idempotency_key) WHERE idempotency_key IS NOT NULL;
