-- Fraud Cases
CREATE TABLE IF NOT EXISTS fraud_cases (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    order_id VARCHAR(64),
    type VARCHAR(32) NOT NULL, -- HIGH_FREQUENCY, SUSPICIOUS_ADDRESS, FAST_REFUND, DISPUTE, COMPOSITE
    score DECIMAL(3,2) NOT NULL,
    severity VARCHAR(16) NOT NULL, -- LOW, MEDIUM, HIGH, CRITICAL
    status VARCHAR(16) NOT NULL DEFAULT 'OPEN', -- OPEN, UNDER_REVIEW, RESOLVED, DISMISSED
    evidence JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fraud_cases_user_id ON fraud_cases(user_id);
CREATE INDEX IF NOT EXISTS idx_fraud_cases_order_id ON fraud_cases(order_id);
CREATE INDEX IF NOT EXISTS idx_fraud_cases_type ON fraud_cases(type);
CREATE INDEX IF NOT EXISTS idx_fraud_cases_status ON fraud_cases(status);
CREATE INDEX IF NOT EXISTS idx_fraud_cases_created_at ON fraud_cases(created_at DESC);
