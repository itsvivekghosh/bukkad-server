-- Loyalty Reconciliations
CREATE TABLE IF NOT EXISTS loyalty_reconciliations (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    expected_points INT NOT NULL,
    actual_points INT NOT NULL,
    difference INT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'PENDING', -- PENDING, RESOLVED, IGNORED
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='loyalty_reconciliations' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_loyalty_reconciliations_user_id ON loyalty_reconciliations(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='loyalty_reconciliations' AND column_name='status') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_loyalty_reconciliations_status ON loyalty_reconciliations(status)'; END IF; END $$;
