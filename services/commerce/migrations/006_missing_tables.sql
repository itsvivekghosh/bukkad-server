-- 006_missing_tables.sql
-- Tables/columns the Go commerce repositories require but older databases
-- lack (each surfaced as SQLSTATE 42P01/42703 in E2E):
--   order_invoices, order_etas, rider_delivery_batches(+orders),
--   rider_location_updates, coupons.description & friends,
--   payments.payment_gateway_response/completed_at
-- Column order matters: repositories use SELECT * with positional scans.

CREATE TABLE IF NOT EXISTS order_invoices (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    invoice_number VARCHAR(100) NOT NULL,
    gst_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    total DECIMAL(12,2) NOT NULL DEFAULT 0,
    subtotal DECIMAL(12,2) NOT NULL DEFAULT 0,
    delivery_fee DECIMAL(12,2) NOT NULL DEFAULT 0,
    tax_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    cgst_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    sgst_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    restaurant_gstin VARCHAR(50) NOT NULL DEFAULT '',
    issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    pdf_storage_key TEXT,
    pdf_generated_at TIMESTAMPTZ,
    emailed_at TIMESTAMPTZ,
    email_recipient TEXT,
    email_attempts INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS order_etas (
    id BIGINT PRIMARY KEY,
    order_id BIGINT NOT NULL,
    eta_minutes INTEGER NOT NULL DEFAULT 0,
    confidence_low INTEGER NOT NULL DEFAULT 0,
    confidence_high INTEGER NOT NULL DEFAULT 0,
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    factors JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rider_delivery_batches (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rider_delivery_batch_orders (
    id BIGSERIAL PRIMARY KEY,
    batch_id BIGINT NOT NULL REFERENCES rider_delivery_batches(id) ON DELETE CASCADE,
    order_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_rider_delivery_batch_orders UNIQUE (batch_id, order_id)
);

CREATE TABLE IF NOT EXISTS rider_location_updates (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS minimum_order_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS maximum_discount_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS coupons ADD COLUMN IF NOT EXISTS per_user_limit INTEGER NOT NULL DEFAULT 0;

ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS payment_gateway_response TEXT;
ALTER TABLE IF EXISTS payments ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;
