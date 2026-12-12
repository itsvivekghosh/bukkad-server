-- 004_payment_idempotency_and_paid_at.sql
-- Payment creation checks/writes idempotency_records (scope+key unique),
-- but the table was never created by any migration, so every
-- POST /api/v1/payments failed with SQLSTATE 42P01. Also adds payments.paid_at
-- selected by GetPaymentsByOrderID (its absence masked GetOrder as 404).
CREATE TABLE IF NOT EXISTS idempotency_records (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key TEXT NOT NULL,
    scope TEXT NOT NULL,
    owner_id BIGINT,
    status VARCHAR(50) NOT NULL,
    response_payload TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT uq_idempotency_scope_key UNIQUE (scope, idempotency_key)
);

ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS provider_ref TEXT;
-- Columns written by payment.Repository.CreatePayment INSERT:
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS purpose TEXT;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS payment_method TEXT;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS wallet_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS gateway_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS gateway_order_id TEXT;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS gateway_payment_id TEXT;
