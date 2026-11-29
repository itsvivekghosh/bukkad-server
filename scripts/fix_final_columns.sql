-- ========== CATALOG DATABASE ==========
\c catalog;

-- menu_versions: ensure version_number column exists (alias for version)
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS version_number INTEGER NOT NULL DEFAULT 1;

-- promo_banners: ensure campaign_id column
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS campaign_id BIGINT;

-- promotion_campaigns: ensure max_discount column
ALTER TABLE promotion_campaigns ADD COLUMN IF NOT EXISTS max_discount BIGINT;

-- promo_banners: ensure is_active column
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;

-- ========== COMMERCE DATABASE ==========
\c commerce;

-- orders: ensure currency column
ALTER TABLE orders ADD COLUMN IF NOT EXISTS currency VARCHAR(10) DEFAULT 'USD';

-- payments: ensure currency column
ALTER TABLE payments ADD COLUMN IF NOT EXISTS currency VARCHAR(10) DEFAULT 'USD';

-- order_timeline_events: ensure status column
ALTER TABLE order_timeline_events ADD COLUMN IF NOT EXISTS status VARCHAR(50);

-- subscription_plans: ensure restaurant_id column
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS restaurant_id BIGINT;

-- subscriptions: ensure restaurant_id column
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS restaurant_id BIGINT;

-- orders: ensure status column
ALTER TABLE orders ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;

-- ========== ENGAGEMENT DATABASE ==========
\c engagement;

-- chat_sessions: ensure customer_id column
ALTER TABLE chat_sessions ADD COLUMN IF NOT EXISTS customer_id BIGINT;

-- loyalty_points_ledger: ensure reason column
ALTER TABLE loyalty_points_ledger ADD COLUMN IF NOT EXISTS reason VARCHAR(255);

-- chat_session_messages table
CREATE TABLE IF NOT EXISTS chat_session_messages (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES chat_sessions(id),
    sender_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    message_type VARCHAR(50) DEFAULT 'text',
    attachment_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- fraud_scores table
CREATE TABLE IF NOT EXISTS fraud_scores (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    score INTEGER NOT NULL,
    risk_level VARCHAR(50) DEFAULT 'medium',
    factors JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- notifications: ensure read column
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS read BOOLEAN DEFAULT false;

-- referrals: ensure reward column
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS reward BIGINT DEFAULT 0;

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;
