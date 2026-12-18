-- Referral Trackings
CREATE TABLE IF NOT EXISTS referral_trackings (
    id VARCHAR(64) PRIMARY KEY,
    referrer_user_id VARCHAR(64) NOT NULL,
    referred_user_id VARCHAR(64) NOT NULL,
    referral_code VARCHAR(32) NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'PENDING', -- PENDING, COMPLETED, EXPIRED
    bonus_awarded INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='referral_trackings' AND column_name='referrer_user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_referral_trackings_referrer_id ON referral_trackings(referrer_user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='referral_trackings' AND column_name='referred_user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_referral_trackings_referred_id ON referral_trackings(referred_user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='referral_trackings' AND column_name='referral_code') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_referral_trackings_code ON referral_trackings(referral_code)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='referral_trackings' AND column_name='status') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_referral_trackings_status ON referral_trackings(status)'; END IF; END $$;
