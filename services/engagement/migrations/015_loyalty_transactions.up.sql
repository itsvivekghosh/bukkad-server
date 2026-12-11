-- Loyalty Transactions (ledger backing loyalty history and reconciliation)
CREATE TABLE IF NOT EXISTS loyalty_transactions (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    type VARCHAR(32) NOT NULL, -- EARNED, PROMOTION, BONUS, CAMPAIGN, REDEEM
    points INT NOT NULL DEFAULT 0,
    reference_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_loyalty_transactions_user_id ON loyalty_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_loyalty_transactions_created_at ON loyalty_transactions(created_at DESC);
