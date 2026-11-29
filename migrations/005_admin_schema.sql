-- Admin Service Database Schema
-- Matches Go structs in services/admin/internal/entity/*.go

-- Drop existing tables
DROP TABLE IF EXISTS analytics_exports CASCADE;
DROP TABLE IF EXISTS churn_scores CASCADE;
DROP TABLE IF EXISTS consent_records_admin CASCADE;
DROP TABLE IF EXISTS data_export_requests CASCADE;
DROP TABLE IF EXISTS experiment_exposures CASCADE;
DROP TABLE IF EXISTS feature_flags CASCADE;
DROP TABLE IF EXISTS fraud_events_admin CASCADE;
DROP TABLE IF EXISTS fraud_review_actions CASCADE;
DROP TABLE IF EXISTS restaurant_order_stats CASCADE;
DROP TABLE IF EXISTS disputes CASCADE;
DROP TABLE IF EXISTS support_tickets_admin CASCADE;
DROP TABLE IF EXISTS dlq_events CASCADE;
DROP TABLE IF EXISTS api_keys_admin CASCADE;
DROP TABLE IF EXISTS audit_events_admin CASCADE;

-- Analytics Exports (matches AnalyticsExportTask struct)
CREATE TABLE analytics_exports (
    id BIGSERIAL PRIMARY KEY,
    export_type VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    file_path TEXT,
    requested_by BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);

-- Churn Scores (matches ChurnScore struct)
CREATE TABLE churn_scores (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT UNIQUE NOT NULL,
    risk_score DECIMAL(5,4) NOT NULL,
    risk_level VARCHAR(50) NOT NULL,
    days_since_last_order INTEGER,
    order_count INTEGER,
    last_order_date TIMESTAMP WITH TIME ZONE,
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Consent Records Admin (matches ConsentRecord struct)
CREATE TABLE consent_records_admin (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    purpose VARCHAR(100) NOT NULL,
    granted BOOLEAN NOT NULL,
    granted_at TIMESTAMP WITH TIME ZONE,
    withdrawn_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(customer_id, purpose)
);

-- Data Export Requests (matches DataExportRequest struct)
CREATE TABLE data_export_requests (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    file_path TEXT,
    requested_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);

-- Experiment Exposures (matches ExperimentExposure struct)
CREATE TABLE experiment_exposures (
    id BIGSERIAL PRIMARY KEY,
    experiment_key VARCHAR(100) NOT NULL,
    user_id BIGINT NOT NULL,
    variant VARCHAR(50) NOT NULL,
    exposed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(experiment_key, user_id)
);

-- Feature Flags (matches FeatureFlag struct)
CREATE TABLE feature_flags (
    id BIGSERIAL PRIMARY KEY,
    key VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    enabled BOOLEAN DEFAULT false,
    rollout_percentage INTEGER DEFAULT 0,
    targeting_rules JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Fraud Events Admin (matches FraudEvent struct)
CREATE TABLE fraud_events_admin (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    risk_score INTEGER NOT NULL,
    action_taken VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Fraud Review Actions (matches FraudReviewAction struct)
CREATE TABLE fraud_review_actions (
    id BIGSERIAL PRIMARY KEY,
    fraud_event_id BIGINT REFERENCES fraud_events_admin(id),
    reviewer_id BIGINT NOT NULL,
    action VARCHAR(50) NOT NULL,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Restaurant Order Stats (matches RestaurantOrderStat struct)
CREATE TABLE restaurant_order_stats (
    id BIGSERIAL PRIMARY KEY,
    restaurant_id BIGINT NOT NULL,
    total_orders BIGINT DEFAULT 0,
    total_revenue BIGINT DEFAULT 0,
    avg_order_value DECIMAL(10,2) DEFAULT 0.0,
    avg_rating DECIMAL(3,2) DEFAULT 0.0,
    period_start TIMESTAMP WITH TIME ZONE,
    period_end TIMESTAMP WITH TIME ZONE,
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Disputes (matches Dispute struct)
CREATE TABLE disputes (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT,
    customer_id BIGINT,
    reason VARCHAR(255),
    status VARCHAR(50) DEFAULT 'open',
    resolution TEXT,
    resolved_by BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- Support Tickets Admin (matches SupportTicket struct)
CREATE TABLE support_tickets_admin (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    subject VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) DEFAULT 'open',
    priority VARCHAR(50) DEFAULT 'medium',
    assigned_to BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- DLQ Events
CREATE TABLE dlq_events (
    id BIGSERIAL PRIMARY KEY,
    topic VARCHAR(255) NOT NULL,
    payload TEXT NOT NULL,
    error TEXT,
    attempts INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    processed_at TIMESTAMP WITH TIME ZONE
);

-- API Keys Admin
CREATE TABLE api_keys_admin (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    key_hash VARCHAR(255) NOT NULL,
    scopes TEXT,
    expires_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Audit Events Admin (matches AuditEvent struct)
CREATE TABLE audit_events_admin (
    id BIGSERIAL PRIMARY KEY,
    actor_id BIGINT NOT NULL,
    action VARCHAR(100) NOT NULL,
    resource VARCHAR(100) NOT NULL,
    metadata TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    signature VARCHAR(255)
);

-- Indexes
CREATE INDEX idx_churn_customer ON churn_scores(customer_id);
CREATE INDEX idx_consent_customer ON consent_records_admin(customer_id);
CREATE INDEX idx_experiment_key ON experiment_exposures(experiment_key);
CREATE INDEX idx_feature_flags_key ON feature_flags(key);
CREATE INDEX idx_fraud_admin_user ON fraud_events_admin(user_id);
CREATE INDEX idx_disputes_order ON disputes(order_id);
CREATE INDEX idx_disputes_customer ON disputes(customer_id);
CREATE INDEX idx_support_user ON support_tickets_admin(user_id);
CREATE INDEX idx_dlq_topic ON dlq_events(topic);
CREATE INDEX idx_audit_actor ON audit_events_admin(actor_id);

-- Grant permissions
GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;