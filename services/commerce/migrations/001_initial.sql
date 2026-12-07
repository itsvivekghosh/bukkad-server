-- Migration for commerce service
-- Orders, Order Items, Payments, Fulfillments tables

-- Orders table
CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'CREATED',
    total_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    order_number VARCHAR(50) NOT NULL UNIQUE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    estimated_delivery_at TIMESTAMP WITH TIME ZONE,
    subtotal DECIMAL(10,2) NOT NULL DEFAULT 0,
    delivery_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    tax_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    loyalty_points_redeemed INT NOT NULL DEFAULT 0,
    tip_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    delivery_address_id BIGINT,
    special_instructions TEXT,
    estimated_delivery_time INT,
    scheduled_at TIMESTAMP WITH TIME ZONE,
    live_eta_minutes INT,
    live_eta_at TIMESTAMP WITH TIME ZONE,
    wallet_amount_used DECIMAL(10,2) NOT NULL DEFAULT 0,
    fulfillment_type VARCHAR(20) NOT NULL DEFAULT 'DELIVERY',
    device_id VARCHAR(100),
    guest_phone VARCHAR(20),
    gift_message TEXT,
    recipient_name VARCHAR(100),
    recipient_phone VARCHAR(20),
    cancellation_reason TEXT,
    cancelled_by VARCHAR(50),
    coupon_id BIGINT,
    version BIGINT NOT NULL DEFAULT 1
);

CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_orders_restaurant_id ON orders(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_order_number ON orders(order_number);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at DESC);

-- Order Items table
CREATE TABLE IF NOT EXISTS order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    menu_item_id BIGINT NOT NULL,
    item_name VARCHAR(255) NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    special_instructions TEXT
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
CREATE INDEX IF NOT EXISTS idx_order_items_menu_item_id ON order_items(menu_item_id);

-- Order Item Customizations table
CREATE TABLE IF NOT EXISTS order_item_customizations (
    id BIGSERIAL PRIMARY KEY,
    order_item_id BIGINT NOT NULL REFERENCES order_items(id) ON DELETE CASCADE,
    customization_choice_id BIGINT NOT NULL,
    additional_price DECIMAL(10,2) NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_order_item_customizations_order_item_id ON order_item_customizations(order_item_id);

-- Payments table
CREATE TABLE IF NOT EXISTS payments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    customer_id BIGINT NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    provider VARCHAR(50),
    provider_ref VARCHAR(100),
    purpose VARCHAR(50) NOT NULL DEFAULT 'ORDER',
    payment_method VARCHAR(50),
    wallet_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    gateway_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    transaction_id VARCHAR(100),
    gateway_order_id VARCHAR(100),
    gateway_payment_id VARCHAR(100),
    idempotency_key VARCHAR(100) NOT NULL,
    payment_gateway_response TEXT,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payments_order_id ON payments(order_id);
CREATE INDEX IF NOT EXISTS idx_payments_customer_id ON payments(customer_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_payments_idempotency_key ON payments(idempotency_key);
CREATE INDEX IF NOT EXISTS idx_payments_created_at ON payments(created_at DESC);

-- Wallet Balances table
CREATE TABLE IF NOT EXISTS wallet_balances (
    customer_id BIGINT PRIMARY KEY,
    balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Wallet Transactions table
CREATE TABLE IF NOT EXISTS wallet_transactions (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    balance_after DECIMAL(10,2) NOT NULL,
    reference VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_wallet_transactions_customer_id ON wallet_transactions(customer_id);
CREATE INDEX IF NOT EXISTS idx_wallet_transactions_created_at ON wallet_transactions(created_at DESC);

-- Idempotency Records table
CREATE TABLE IF NOT EXISTS idempotency_records (
    id BIGSERIAL PRIMARY KEY,
    idempotency_key VARCHAR(100) NOT NULL,
    scope VARCHAR(50) NOT NULL,
    owner_id BIGINT,
    status VARCHAR(50) NOT NULL,
    response_payload TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    UNIQUE(scope, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_idempotency_records_expires_at ON idempotency_records(expires_at);

-- Fulfillments table
CREATE TABLE IF NOT EXISTS fulfillments (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL UNIQUE,
    customer_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    type VARCHAR(20) NOT NULL DEFAULT 'DELIVERY',
    agent_id BIGINT,
    assigned_at TIMESTAMP WITH TIME ZONE,
    picked_up_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fulfillments_order_id ON fulfillments(order_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_customer_id ON fulfillments(customer_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_restaurant_id ON fulfillments(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_agent_id ON fulfillments(agent_id);
CREATE INDEX IF NOT EXISTS idx_fulfillments_status ON fulfillments(status);
CREATE INDEX IF NOT EXISTS idx_fulfillments_type ON fulfillments(type);
CREATE INDEX IF NOT EXISTS idx_fulfillments_created_at ON fulfillments(created_at DESC);

-- Delivery Addresses table
CREATE TABLE IF NOT EXISTS delivery_addresses (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    label VARCHAR(100) NOT NULL,
    address_line1 VARCHAR(255) NOT NULL,
    address_line2 VARCHAR(255),
    city VARCHAR(100) NOT NULL,
    state VARCHAR(100) NOT NULL,
    postal_code VARCHAR(20) NOT NULL,
    country VARCHAR(100) NOT NULL DEFAULT 'India',
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_delivery_addresses_customer_id ON delivery_addresses(customer_id);

-- Shipment Tracking table
CREATE TABLE IF NOT EXISTS shipment_tracking (
    id BIGSERIAL PRIMARY KEY,
    fulfillment_id BIGINT NOT NULL UNIQUE REFERENCES fulfillments(id) ON DELETE CASCADE,
    tracking_number VARCHAR(100) NOT NULL,
    carrier VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'CREATED',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_shipment_tracking_fulfillment_id ON shipment_tracking(fulfillment_id);
CREATE INDEX IF NOT EXISTS idx_shipment_tracking_tracking_number ON shipment_tracking(tracking_number);

-- Tracking Events table
CREATE TABLE IF NOT EXISTS tracking_events (
    id BIGSERIAL PRIMARY KEY,
    tracking_id BIGINT NOT NULL REFERENCES shipment_tracking(id) ON DELETE CASCADE,
    status VARCHAR(50) NOT NULL,
    location VARCHAR(255),
    description TEXT NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tracking_events_tracking_id ON tracking_events(tracking_id);
CREATE INDEX IF NOT EXISTS idx_tracking_events_timestamp ON tracking_events(timestamp);

-- Carts table
CREATE TABLE IF NOT EXISTS carts (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    restaurant_id BIGINT,
    coupon_code VARCHAR(50)
);

CREATE INDEX IF NOT EXISTS idx_carts_customer_id ON carts(customer_id);

-- Cart Items table
CREATE TABLE IF NOT EXISTS cart_items (
    id BIGSERIAL PRIMARY KEY,
    cart_id BIGINT NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
    menu_item_id BIGINT NOT NULL,
    item_name VARCHAR(255) NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    special_instructions TEXT
);

CREATE INDEX IF NOT EXISTS idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX IF NOT EXISTS idx_cart_items_menu_item_id ON cart_items(menu_item_id);

-- Coupons table
CREATE TABLE IF NOT EXISTS coupons (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    description TEXT,
    discount_type VARCHAR(20) NOT NULL,
    discount_value DECIMAL(10,2) NOT NULL,
    minimum_order_amount DECIMAL(10,2),
    maximum_discount_amount DECIMAL(10,2),
    valid_from TIMESTAMP WITH TIME ZONE NOT NULL,
    valid_until TIMESTAMP WITH TIME ZONE NOT NULL,
    usage_limit INT,
    used_count INT NOT NULL DEFAULT 0,
    per_user_limit INT,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    restaurant_id BIGINT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_coupons_code ON coupons(code);
CREATE INDEX IF NOT EXISTS idx_coupons_restaurant_id ON coupons(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_coupons_active ON coupons(active);

-- Coupon Usage table
CREATE TABLE IF NOT EXISTS coupon_usage (
    id BIGSERIAL PRIMARY KEY,
    coupon_id BIGINT NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    customer_id BIGINT NOT NULL,
    order_id BIGINT REFERENCES orders(id) ON DELETE SET NULL,
    used_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_coupon_usage_coupon_id ON coupon_usage(coupon_id);
CREATE INDEX IF NOT EXISTS idx_coupon_usage_customer_id ON coupon_usage(customer_id);

-- Disputes table
CREATE TABLE IF NOT EXISTS disputes (
    id BIGSERIAL PRIMARY KEY,
    payment_id BIGINT NOT NULL,
    customer_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL,
    reason TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'OPEN',
    amount DECIMAL(10,2) NOT NULL,
    resolution TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_disputes_payment_id ON disputes(payment_id);
CREATE INDEX IF NOT EXISTS idx_disputes_customer_id ON disputes(customer_id);
CREATE INDEX IF NOT EXISTS idx_disputes_status ON disputes(status);

-- Settlement Runs table
CREATE TABLE IF NOT EXISTS settlement_runs (
    id BIGSERIAL PRIMARY KEY,
    run_date DATE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    total_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_settlement_runs_run_date ON settlement_runs(run_date DESC);
CREATE INDEX IF NOT EXISTS idx_settlement_runs_status ON settlement_runs(status);

-- Restaurant Settlements table
CREATE TABLE IF NOT EXISTS restaurant_settlements (
    id BIGSERIAL PRIMARY KEY,
    settlement_run_id BIGINT NOT NULL REFERENCES settlement_runs(id) ON DELETE CASCADE,
    restaurant_id BIGINT NOT NULL,
    order_count INT NOT NULL DEFAULT 0,
    gross_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    commission DECIMAL(15,2) NOT NULL DEFAULT 0,
    net_amount DECIMAL(15,2) NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_restaurant_settlements_run_id ON restaurant_settlements(settlement_run_id);
CREATE INDEX IF NOT EXISTS idx_restaurant_settlements_restaurant_id ON restaurant_settlements(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_restaurant_settlements_status ON restaurant_settlements(status);

-- Commission Tiers table
CREATE TABLE IF NOT EXISTS commission_tiers (
    id BIGSERIAL PRIMARY KEY,
    min_order_count INT NOT NULL,
    max_order_count INT,
    commission_pct DECIMAL(5,2) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_commission_tiers_active ON commission_tiers(active);

-- Dunning Runs table
CREATE TABLE IF NOT EXISTS dunning_runs (
    id BIGSERIAL PRIMARY KEY,
    payment_id BIGINT NOT NULL,
    attempt INT NOT NULL DEFAULT 1,
    status VARCHAR(50) NOT NULL DEFAULT 'SCHEDULED',
    scheduled_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dunning_runs_payment_id ON dunning_runs(payment_id);
CREATE INDEX IF NOT EXISTS idx_dunning_runs_scheduled_at ON dunning_runs(scheduled_at);

-- Outbox Events table
CREATE TABLE IF NOT EXISTS outbox_events (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id BIGINT NOT NULL,
    payload TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    retry_count INT NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    published_at TIMESTAMP WITH TIME ZONE,
    processing_started_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_outbox_events_status ON outbox_events(status);
CREATE INDEX IF NOT EXISTS idx_outbox_events_aggregate ON outbox_events(aggregate_type, aggregate_id);
CREATE INDEX IF NOT EXISTS idx_outbox_events_created_at ON outbox_events(created_at);

-- Dead Letter Events table
CREATE TABLE IF NOT EXISTS dead_letter_events (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(100) NOT NULL,
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id BIGINT NOT NULL,
    payload TEXT NOT NULL,
    last_error TEXT,
    retry_count INT NOT NULL DEFAULT 0,
    source VARCHAR(100),
    status VARCHAR(50) NOT NULL DEFAULT 'FAILED',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    requeued_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_dead_letter_events_status ON dead_letter_events(status);
CREATE INDEX IF NOT EXISTS idx_dead_letter_events_created_at ON dead_letter_events(created_at);

-- Saga Instances table
CREATE TABLE IF NOT EXISTS saga_instances (
    id BIGSERIAL PRIMARY KEY,
    saga_type VARCHAR(100) NOT NULL,
    saga_id VARCHAR(100) NOT NULL UNIQUE,
    current_step VARCHAR(100),
    status VARCHAR(50) NOT NULL DEFAULT 'STARTED',
    payload TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_saga_instances_saga_id ON saga_instances(saga_id);
CREATE INDEX IF NOT EXISTS idx_saga_instances_status ON saga_instances(status);

-- Saga Steps table
CREATE TABLE IF NOT EXISTS saga_steps (
    id BIGSERIAL PRIMARY KEY,
    saga_instance_id BIGINT NOT NULL REFERENCES saga_instances(id) ON DELETE CASCADE,
    step_order INT NOT NULL,
    step_name VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    payload TEXT,
    compensation_payload TEXT,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_saga_steps_instance_id ON saga_steps(saga_instance_id);

-- Agent COD Wallets table
CREATE TABLE IF NOT EXISTS agent_cod_wallets (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL UNIQUE,
    total_cash_collected DECIMAL(15,2) NOT NULL DEFAULT 0,
    total_cash_deposited DECIMAL(15,2) NOT NULL DEFAULT 0,
    last_reconciled_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_agent_cod_wallets_agent_id ON agent_cod_wallets(agent_id);

-- Rider Earnings table
CREATE TABLE IF NOT EXISTS rider_earnings (
    id BIGSERIAL PRIMARY KEY,
    agent_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    paid_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    bonus_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    bonus_reason TEXT
);

CREATE INDEX IF NOT EXISTS idx_rider_earnings_agent_id ON rider_earnings(agent_id);
CREATE INDEX IF NOT EXISTS idx_rider_earnings_order_id ON rider_earnings(order_id);
CREATE INDEX IF NOT EXISTS idx_rider_earnings_status ON rider_earnings(status);

-- Order Timeline Events table
CREATE TABLE IF NOT EXISTS order_timeline_events (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    event_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    status VARCHAR(50) NOT NULL,
    message TEXT,
    actor_id BIGINT,
    actor_role VARCHAR(50)
);

CREATE INDEX IF NOT EXISTS idx_order_timeline_events_order_id ON order_timeline_events(order_id);
CREATE INDEX IF NOT EXISTS idx_order_timeline_events_created_at ON order_timeline_events(created_at);

-- Order Delivery Proof table
CREATE TABLE IF NOT EXISTS order_delivery_proof (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    agent_id BIGINT,
    proof_type VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    otp_code_hash VARCHAR(100),
    otp_issued_at TIMESTAMP WITH TIME ZONE,
    otp_expires_at TIMESTAMP WITH TIME ZONE,
    otp_attempts INT NOT NULL DEFAULT 0,
    verified_at TIMESTAMP WITH TIME ZONE,
    photo_storage_key VARCHAR(255),
    photo_uploaded_at TIMESTAMP WITH TIME ZONE,
    recipient_name VARCHAR(100),
    capture_latitude DECIMAL(10,8),
    capture_longitude DECIMAL(11,8),
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_order_delivery_proof_order_id ON order_delivery_proof(order_id);
CREATE INDEX IF NOT EXISTS idx_order_delivery_proof_agent_id ON order_delivery_proof(agent_id);

-- Order ETA Snapshots table
CREATE TABLE IF NOT EXISTS order_eta_snapshots (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    eta_minutes INT NOT NULL,
    actual_minutes INT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    eta_at TIMESTAMP WITH TIME ZONE,
    confidence_low_minutes INT,
    confidence_high_minutes INT,
    traffic_factor DECIMAL(5,2),
    surge_multiplier DECIMAL(5,2),
    factors_summary TEXT
);

CREATE INDEX IF NOT EXISTS idx_order_eta_snapshots_order_id ON order_eta_snapshots(order_id);
CREATE INDEX IF NOT EXISTS idx_order_eta_snapshots_created_at ON order_eta_snapshots(created_at);

-- Order Invoices table
CREATE TABLE IF NOT EXISTS order_invoices (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    order_number VARCHAR(50) NOT NULL,
    invoice_number VARCHAR(50) NOT NULL UNIQUE,
    currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    customer_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    gst_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    total DECIMAL(10,2) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    subtotal DECIMAL(10,2) NOT NULL,
    delivery_fee DECIMAL(10,2) NOT NULL DEFAULT 0,
    tax_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    cgst_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    sgst_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    total_amount DECIMAL(10,2) NOT NULL,
    restaurant_gstin VARCHAR(50),
    issued_at TIMESTAMP WITH TIME ZONE NOT NULL,
    pdf_storage_key VARCHAR(255),
    pdf_generated_at TIMESTAMP WITH TIME ZONE,
    emailed_at TIMESTAMP WITH TIME ZONE,
    email_recipient VARCHAR(255),
    email_attempts INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_order_invoices_order_id ON order_invoices(order_id);
CREATE INDEX IF NOT EXISTS idx_order_invoices_invoice_number ON order_invoices(invoice_number);
CREATE INDEX IF NOT EXISTS idx_order_invoices_customer_id ON order_invoices(customer_id);

-- Cart Item Customizations table
CREATE TABLE IF NOT EXISTS cart_item_customizations (
    id BIGSERIAL PRIMARY KEY,
    cart_item_id BIGINT NOT NULL REFERENCES cart_items(id) ON DELETE CASCADE,
    customization_choice_id BIGINT NOT NULL,
    additional_price DECIMAL(10,2) NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_cart_item_customizations_cart_item_id ON cart_item_customizations(cart_item_id);

-- Gift Cards table
CREATE TABLE IF NOT EXISTS gift_cards (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    balance DECIMAL(10,2) NOT NULL DEFAULT 0,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    amount DECIMAL(10,2) NOT NULL,
    purchased_by BIGINT,
    recipient_email VARCHAR(255),
    recipient_name VARCHAR(100),
    message TEXT,
    redeemed_by BIGINT,
    redeemed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_gift_cards_code ON gift_cards(code);
CREATE INDEX IF NOT EXISTS idx_gift_cards_status ON gift_cards(status);

-- Gift Orders table
CREATE TABLE IF NOT EXISTS gift_orders (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    sender_user_id BIGINT,
    recipient_name VARCHAR(100) NOT NULL,
    recipient_phone VARCHAR(20) NOT NULL,
    recipient_address_id BIGINT,
    message TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_gift_orders_order_id ON gift_orders(order_id);

-- Group Orders table
CREATE TABLE IF NOT EXISTS group_orders (
    id BIGSERIAL PRIMARY KEY,
    host_user_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'CREATED',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    title VARCHAR(255),
    placed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_group_orders_host_user_id ON group_orders(host_user_id);
CREATE INDEX IF NOT EXISTS idx_group_orders_restaurant_id ON group_orders(restaurant_id);

-- Group Order Members table
CREATE TABLE IF NOT EXISTS group_order_members (
    id BIGSERIAL PRIMARY KEY,
    group_order_id BIGINT NOT NULL REFERENCES group_orders(id) ON DELETE CASCADE,
    customer_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'INVITED',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    invite_phone VARCHAR(20),
    amount_contribution DECIMAL(10,2),
    paid BOOLEAN NOT NULL DEFAULT FALSE,
    joined_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_group_order_members_group_order_id ON group_order_members(group_order_id);
CREATE INDEX IF NOT EXISTS idx_group_order_members_customer_id ON group_order_members(customer_id);

-- Subscription Plans table
CREATE TABLE IF NOT EXISTS subscription_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    title VARCHAR(255) NOT NULL,
    items_json TEXT NOT NULL,
    weekday VARCHAR(20) NOT NULL,
    delivery_time VARCHAR(20) NOT NULL,
    delivery_address_id BIGINT NOT NULL,
    payment_method VARCHAR(50) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
    start_date DATE NOT NULL,
    next_delivery_date DATE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscription_plans_user_id ON subscription_plans(user_id);
CREATE INDEX IF NOT EXISTS idx_subscription_plans_restaurant_id ON subscription_plans(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_subscription_plans_status ON subscription_plans(status);

-- Subscription Deliveries table
CREATE TABLE IF NOT EXISTS subscription_deliveries (
    id BIGSERIAL PRIMARY KEY,
    subscription_plan_id UUID NOT NULL REFERENCES subscription_plans(id) ON DELETE CASCADE,
    order_id BIGINT REFERENCES orders(id) ON DELETE SET NULL,
    scheduled_date DATE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING'
);

CREATE INDEX IF NOT EXISTS idx_subscription_deliveries_plan_id ON subscription_deliveries(subscription_plan_id);
CREATE INDEX IF NOT EXISTS idx_subscription_deliveries_scheduled_date ON subscription_deliveries(scheduled_date);

-- Restaurant Commission table
CREATE TABLE IF NOT EXISTS restaurant_commissions (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    commission_rate DECIMAL(5,2) NOT NULL,
    commission_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_restaurant_commissions_restaurant_id ON restaurant_commissions(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_restaurant_commissions_order_id ON restaurant_commissions(order_id);
CREATE INDEX IF NOT EXISTS idx_restaurant_commissions_status ON restaurant_commissions(status);

-- Scheduled Orders table
CREATE TABLE IF NOT EXISTS scheduled_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id BIGINT NOT NULL,
    restaurant_id BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    items_json TEXT NOT NULL,
    fulfillment_type VARCHAR(20) NOT NULL DEFAULT 'DELIVERY',
    scheduled_at TIMESTAMP WITH TIME ZONE,
    delivery_address_id BIGINT,
    special_instructions TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_scheduled_orders_customer_id ON scheduled_orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_scheduled_orders_restaurant_id ON scheduled_orders(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_scheduled_orders_status ON scheduled_orders(status);
CREATE INDEX IF NOT EXISTS idx_scheduled_orders_scheduled_at ON scheduled_orders(scheduled_at);