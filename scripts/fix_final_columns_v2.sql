-- ========== CATALOG DATABASE ==========
\c catalog;
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS version INTEGER;
UPDATE menu_versions SET version = version_number WHERE version IS NULL;
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS active BOOLEAN DEFAULT true;
ALTER TABLE promotion_campaigns ADD COLUMN IF NOT EXISTS starts_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();
ALTER TABLE promotion_campaigns ADD COLUMN IF NOT EXISTS ends_at TIMESTAMP WITH TIME ZONE;

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;

-- ========== COMMERCE DATABASE ==========
\c commerce;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS order_number VARCHAR(50);
UPDATE orders SET order_number = 'ORD-' || id::text WHERE order_number IS NULL;
ALTER TABLE order_timeline_events ADD COLUMN IF NOT EXISTS message TEXT;
ALTER TABLE order_timeline_events ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE payments ADD COLUMN IF NOT EXISTS provider VARCHAR(50);
ALTER TABLE payments ADD COLUMN IF NOT EXISTS gateway_ref VARCHAR(255);
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS title VARCHAR(255);
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS items_json TEXT;

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;

-- ========== ENGAGEMENT DATABASE ==========
\c engagement;
ALTER TABLE chat_session_messages ADD COLUMN IF NOT EXISTS sender_role VARCHAR(50);
ALTER TABLE chat_session_messages ADD COLUMN IF NOT EXISTS message_id BIGSERIAL;
ALTER TABLE fraud_scores ADD COLUMN IF NOT EXISTS entity_id BIGINT;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS case_id BIGSERIAL PRIMARY KEY;
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS reward BIGINT DEFAULT 0;

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;
