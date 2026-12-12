-- Loyalty Transactions (ledger backing loyalty history and reconciliation)
CREATE TABLE IF NOT EXISTS loyalty_transactions (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    type VARCHAR(32) NOT NULL, -- EARNED, PROMOTION, BONUS, CAMPAIGN, REDEEM
    points INT NOT NULL DEFAULT 0,
    reference_id VARCHAR(64),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='loyalty_transactions' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_loyalty_transactions_user_id ON loyalty_transactions(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='loyalty_transactions' AND column_name='created_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_loyalty_transactions_created_at ON loyalty_transactions(created_at DESC)'; END IF; END $$;
