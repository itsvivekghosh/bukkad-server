-- Loyalty Points
CREATE TABLE IF NOT EXISTS loyalty_points (
    user_id VARCHAR(64) PRIMARY KEY,
    points INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Referral Codes
CREATE TABLE IF NOT EXISTS referral_codes (
    user_id VARCHAR(64) PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    referrals_count INT NOT NULL DEFAULT 0,
    bonus_earned INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='referral_codes' AND column_name='code') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_referral_codes_code ON referral_codes(code)'; END IF; END $$;
