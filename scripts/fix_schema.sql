-- Fix column name mismatches across all databases

-- ========== IDENTITY DATABASE ==========
\c identity;

-- Users table: add missing columns
ALTER TABLE users ADD COLUMN IF NOT EXISTS profile_completed BOOLEAN DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_verified BOOLEAN DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_confirmed_at TIMESTAMP WITH TIME ZONE;

-- Customers table: ensure all columns exist
ALTER TABLE customers ADD COLUMN IF NOT EXISTS wallet_balance DECIMAL(10,2) DEFAULT 0.0;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS profile_image_url TEXT;
ALTER TABLE customers ADD COLUMN IF NOT EXISTS totp_secret VARCHAR(255);
ALTER TABLE customers ADD COLUMN IF NOT EXISTS loyalty_points INTEGER DEFAULT 0;

-- Addresses: add missing columns
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS line1 VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS line2 VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS zip_code VARCHAR(20);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS country VARCHAR(2) DEFAULT 'US';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS landmark VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS type VARCHAR(20) DEFAULT 'HOME';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS latitude DOUBLE PRECISION;
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS longitude DOUBLE PRECISION;
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS is_default BOOLEAN DEFAULT false;
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS tenant_id UUID;

-- Refresh tokens: ensure family_id
ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS family_id VARCHAR(64);
ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS user_agent TEXT;
ALTER TABLE refresh_tokens ADD COLUMN IF NOT EXISTS device_id VARCHAR(100);

-- Device tokens: ensure platform
ALTER TABLE device_tokens ADD COLUMN IF NOT EXISTS platform VARCHAR(20);

-- Api keys: ensure revoked_at
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS revoked_at TIMESTAMP WITH TIME ZONE;

-- Tenants: ensure all columns
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS brand_name VARCHAR(255);
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS logo_url TEXT;
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS theme_color VARCHAR(50);
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS currency VARCHAR(10) DEFAULT 'USD';

-- Membership plans: ensure all columns
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS free_delivery BOOLEAN DEFAULT false;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS discount_percent DECIMAL(5,2) DEFAULT 0;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS tier_level INTEGER DEFAULT 1;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS max_discount_percent DECIMAL(5,2) DEFAULT 0;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS referral_bonus_percent DECIMAL(5,2) DEFAULT 0;
ALTER TABLE membership_plans ADD COLUMN IF NOT EXISTS referral_max_per_month INTEGER DEFAULT 0;

-- Affiliate referrals: ensure reward_paid
ALTER TABLE affiliate_referrals ADD COLUMN IF NOT EXISTS reward_paid BOOLEAN DEFAULT false;

-- Consent records: ensure all columns
ALTER TABLE consent_records ADD COLUMN IF NOT EXISTS granted_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE consent_records ADD COLUMN IF NOT EXISTS withdrawn_at TIMESTAMP WITH TIME ZONE;

-- Addresses: ensure line1, line2
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS line1 VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS line2 VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS zip_code VARCHAR(20);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS country VARCHAR(2) DEFAULT 'US';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS landmark VARCHAR(255);
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS type VARCHAR(20) DEFAULT 'HOME';
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS latitude DOUBLE PRECISION;
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS longitude DOUBLE PRECISION;
ALTER TABLE addresses ADD COLUMN IF NOT EXISTS is_default BOOLEAN DEFAULT false;

-- ========== CATALOG DATABASE ==========
\c catalog;

-- Restaurants: add missing columns
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS image_url TEXT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS opening_time VARCHAR(10);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS closing_time VARCHAR(10);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS is_pure_veg BOOLEAN DEFAULT false;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS avg_rating DECIMAL(3,2) DEFAULT 0.0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS total_reviews INTEGER DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS average_delivery_time INTEGER DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS minimum_order_amount DECIMAL(10,2) DEFAULT 0.0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS delivery_fee DECIMAL(10,2) DEFAULT 0.0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS free_delivery_available BOOLEAN DEFAULT false;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS free_delivery_above DECIMAL(10,2) DEFAULT 0.0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS commission_percent DECIMAL(5,2) DEFAULT 0.0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS latitude DOUBLE PRECISION;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS longitude DOUBLE PRECISION;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS delivery_radius_km INTEGER DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS owner_id BIGINT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS license_number VARCHAR(100);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS fssai_number VARCHAR(100);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS busy_mode BOOLEAN DEFAULT false;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS busy_until VARCHAR(50);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS extra_prep_minutes INTEGER DEFAULT 0;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS onboarding_status VARCHAR(50);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS onboarding_rejection_reason TEXT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS tenant_id BIGINT;
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS features TEXT[];
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS virtual_brand_name VARCHAR(255);
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS gallery_images TEXT[];
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS food_types TEXT[];

-- Menu items: add category_id, is_veg, is_spicy, image_url
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS category_id BIGINT REFERENCES menu_categories(id);
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS is_veg BOOLEAN DEFAULT false;
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS is_spicy BOOLEAN DEFAULT false;
ALTER TABLE menu_items ADD COLUMN IF NOT EXISTS image_url TEXT;

-- Reviews: ensure all columns
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS menu_item_id BIGINT REFERENCES menu_items(id);
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS customer_id VARCHAR(100);
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS rating INTEGER;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS comment TEXT;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';

-- Menu categories: ensure display_order, active
ALTER TABLE menu_categories ADD COLUMN IF NOT EXISTS display_order INTEGER DEFAULT 0;
ALTER TABLE menu_categories ADD COLUMN IF NOT EXISTS active BOOLEAN DEFAULT true;

-- Promo banners: ensure name column
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS name VARCHAR(255);

-- Promotion campaigns: ensure discount_percent
ALTER TABLE promotion_campaigns ADD COLUMN IF NOT EXISTS discount_percent DECIMAL(5,2);

-- Menu versions: ensure version_number column
ALTER TABLE menu_versions ADD COLUMN IF NOT EXISTS version_number INTEGER NOT NULL DEFAULT 1;

-- ========== COMMERCE DATABASE ==========
\c commerce;

-- Orders: rename total to total_amount, add missing columns
ALTER TABLE orders ADD COLUMN IF NOT EXISTS total_amount BIGINT;
UPDATE orders SET total_amount = total WHERE total_amount IS NULL;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS tax BIGINT DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS delivery_fee BIGINT DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS discount BIGINT DEFAULT 0;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS delivery_address JSONB;
ALTER TABLE orders ADD COLUMN IF NOT EXISTS special_instructions TEXT;

-- Order items: ensure all columns
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS menu_item_id BIGINT;
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS quantity INTEGER NOT NULL DEFAULT 1;
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS unit_price BIGINT;
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS total_price BIGINT;
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS customizations JSONB;

-- Payments: ensure customer_id
ALTER TABLE payments ADD COLUMN IF NOT EXISTS customer_id BIGINT;

-- Wallets: ensure all columns
ALTER TABLE wallets ADD COLUMN IF NOT EXISTS customer_id BIGINT UNIQUE;
ALTER TABLE wallets ADD COLUMN IF NOT EXISTS balance BIGINT DEFAULT 0;

-- Wallet transactions: ensure wallet_id
ALTER TABLE wallet_transactions ADD COLUMN IF NOT EXISTS wallet_id BIGINT REFERENCES wallets(id);

-- Delivery agents: ensure updated_at
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Subscription plans: ensure is_active
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Coupons: ensure all columns
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS discount_type VARCHAR(50);
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS discount_value DECIMAL(10,2);
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS min_order_amount BIGINT DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS max_discount BIGINT;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS usage_limit INTEGER;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS used_count INTEGER DEFAULT 0;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS valid_from TIMESTAMP WITH TIME ZONE;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS valid_until TIMESTAMP WITH TIME ZONE;
ALTER TABLE coupons ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Gift cards: ensure code, balance, status
ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS code VARCHAR(50) UNIQUE;
ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS balance BIGINT;
ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'active';
ALTER TABLE gift_cards ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP WITH TIME ZONE;

-- Group orders: ensure host_id, status, deadline
ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS host_id BIGINT;
ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'open';
ALTER TABLE group_orders ADD COLUMN IF NOT EXISTS deadline TIMESTAMP WITH TIME ZONE;

-- Group order members: ensure all columns
ALTER TABLE group_order_members ADD COLUMN IF NOT EXISTS user_id BIGINT;
ALTER TABLE group_order_members ADD COLUMN IF NOT EXISTS items JSONB;
ALTER TABLE group_order_members ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';

-- Subscriptions: ensure all columns
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS customer_id BIGINT;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS plan_id BIGINT;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'active';
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS start_date TIMESTAMP WITH TIME ZONE;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS end_date TIMESTAMP WITH TIME ZONE;
ALTER TABLE subscriptions ADD COLUMN IF NOT EXISTS next_delivery_date TIMESTAMP WITH TIME ZONE;

-- Subscription plans: ensure price, frequency
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS price BIGINT;
ALTER TABLE subscription_plans ADD COLUMN IF NOT EXISTS frequency VARCHAR(50);

-- Delivery agents: ensure all columns
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS user_id BIGINT UNIQUE;
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS name VARCHAR(255);
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS phone VARCHAR(50);
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS vehicle_type VARCHAR(50);
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS is_online BOOLEAN DEFAULT false;
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS current_lat DECIMAL(10,8);
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS current_lng DECIMAL(11,8);
ALTER TABLE delivery_agents ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Delivery assignments: ensure all columns
ALTER TABLE delivery_assignments ADD COLUMN IF NOT EXISTS order_id BIGINT REFERENCES orders(id);
ALTER TABLE delivery_assignments ADD COLUMN IF NOT EXISTS agent_id BIGINT REFERENCES delivery_agents(id);
ALTER TABLE delivery_assignments ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'assigned';
ALTER TABLE delivery_assignments ADD COLUMN IF NOT EXISTS picked_up_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE delivery_assignments ADD COLUMN IF NOT EXISTS delivered_at TIMESTAMP WITH TIME ZONE;

-- Dunning runs: ensure all columns
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS payment_id BIGINT REFERENCES payments(id);
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS attempt INTEGER DEFAULT 1;
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS executed_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE dunning_runs ADD COLUMN IF NOT EXISTS error TEXT;

-- Settlements: ensure all columns
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS restaurant_id BIGINT;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS amount BIGINT;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS period_start TIMESTAMP WITH TIME ZONE;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS period_end TIMESTAMP WITH TIME ZONE;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS processed_at TIMESTAMP WITH TIME ZONE;

-- Commission tiers: ensure all columns
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS tier_name VARCHAR(50);
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS min_orders INTEGER;
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS max_orders INTEGER;
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS commission_rate DECIMAL(5,2);
ALTER TABLE commission_tiers ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Rider earnings: ensure all columns
ALTER TABLE rider_earnings ADD COLUMN IF NOT EXISTS agent_id BIGINT REFERENCES delivery_agents(id);
ALTER TABLE rider_earnings ADD COLUMN IF NOT EXISTS order_id BIGINT REFERENCES orders(id);
ALTER TABLE rider_earnings ADD COLUMN IF NOT EXISTS amount BIGINT;
ALTER TABLE rider_earnings ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE rider_earnings ADD COLUMN IF NOT EXISTS paid_at TIMESTAMP WITH TIME ZONE;

-- Cities: ensure all columns
ALTER TABLE cities ADD COLUMN IF NOT EXISTS state VARCHAR(100);
ALTER TABLE cities ADD COLUMN IF NOT EXISTS country VARCHAR(2) DEFAULT 'US';
ALTER TABLE cities ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Delivery zones: ensure all columns
ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS city_id BIGINT REFERENCES cities(id);
ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS name VARCHAR(100);
ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS boundary JSONB;
ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS surge_multiplier DECIMAL(3,2) DEFAULT 1.0;
ALTER TABLE delivery_zones ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- ========== ENGAGEMENT DATABASE ==========
\c engagement;

-- Posts: ensure all columns
ALTER TABLE posts ADD COLUMN IF NOT EXISTS content TEXT NOT NULL;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS image_url TEXT;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS visibility VARCHAR(50) DEFAULT 'public';
ALTER TABLE posts ADD COLUMN IF NOT EXISTS like_count INTEGER DEFAULT 0;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS comment_count INTEGER DEFAULT 0;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS is_converted BOOLEAN DEFAULT false;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Post likes: ensure unique constraint
ALTER TABLE post_likes ADD COLUMN IF NOT EXISTS user_id BIGINT NOT NULL;

-- Loyalty point balances: ensure lifetime_points
ALTER TABLE loyalty_point_balances ADD COLUMN IF NOT EXISTS lifetime_points BIGINT DEFAULT 0;
ALTER TABLE loyalty_point_balances ADD COLUMN IF NOT EXISTS tier VARCHAR(50) DEFAULT 'bronze';

-- Loyalty points ledger: ensure all columns
ALTER TABLE loyalty_points_ledger ADD COLUMN IF NOT EXISTS transaction_type VARCHAR(50);
ALTER TABLE loyalty_points_ledger ADD COLUMN IF NOT EXISTS reference_id BIGINT;
ALTER TABLE loyalty_points_ledger ADD COLUMN IF NOT EXISTS description TEXT;

-- Referrals: ensure referred_id
ALTER TABLE referrals ADD COLUMN IF NOT EXISTS referred_id BIGINT;

-- Fraud cases: ensure all columns
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS event_type VARCHAR(100);
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS risk_score INTEGER;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS assigned_to BIGINT;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS resolution TEXT;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMP WITH TIME ZONE;

-- Fraud flags: ensure all columns
ALTER TABLE fraud_flags ADD COLUMN IF NOT EXISTS flag_type VARCHAR(100);
ALTER TABLE fraud_flags ADD COLUMN IF NOT EXISTS severity VARCHAR(50);
ALTER TABLE fraud_flags ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE fraud_flags ADD COLUMN IF NOT EXISTS is_resolved BOOLEAN DEFAULT false;

-- Surveys: ensure questions JSONB
ALTER TABLE surveys ADD COLUMN IF NOT EXISTS questions JSONB;
ALTER TABLE surveys ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Survey responses: ensure answers JSONB
ALTER TABLE survey_responses ADD COLUMN IF NOT EXISTS answers JSONB;

-- Support tickets: ensure all columns
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS subject VARCHAR(255);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS priority VARCHAR(50) DEFAULT 'medium';
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS assigned_to BIGINT;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMP WITH TIME ZONE;

-- Notifications: ensure content column
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS content TEXT;

-- Chat sessions: ensure session_id column
ALTER TABLE chat_sessions ADD COLUMN IF NOT EXISTS session_id BIGINT;
UPDATE chat_sessions SET session_id = id WHERE session_id IS NULL;

-- Chat messages: ensure all columns
ALTER TABLE chat_messages ADD COLUMN IF NOT EXISTS message_type VARCHAR(50) DEFAULT 'text';
ALTER TABLE chat_messages ADD COLUMN IF NOT EXISTS attachment_url TEXT;

-- Fraud cases: ensure all columns
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS event_type VARCHAR(100);
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS risk_score INTEGER;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS assigned_to BIGINT;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS resolution TEXT;
ALTER TABLE fraud_cases ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMP WITH TIME ZONE;

-- Trending dishes: ensure all columns
ALTER TABLE trending_dishes ADD COLUMN IF NOT EXISTS dish_name VARCHAR(255);
ALTER TABLE trending_dishes ADD COLUMN IF NOT EXISTS restaurant_id BIGINT;
ALTER TABLE trending_dishes ADD COLUMN IF NOT EXISTS order_count INTEGER DEFAULT 0;
ALTER TABLE trending_dishes ADD COLUMN IF NOT EXISTS period_start TIMESTAMP WITH TIME ZONE;
ALTER TABLE trending_dishes ADD COLUMN IF NOT EXISTS period_end TIMESTAMP WITH TIME ZONE;

-- ========== ADMIN DATABASE ==========
\c admin;

-- Analytics exports: ensure all columns
ALTER TABLE analytics_exports ADD COLUMN IF NOT EXISTS export_type VARCHAR(100);
ALTER TABLE analytics_exports ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE analytics_exports ADD COLUMN IF NOT EXISTS file_path TEXT;
ALTER TABLE analytics_exports ADD COLUMN IF NOT EXISTS requested_by BIGINT;
ALTER TABLE analytics_exports ADD COLUMN IF NOT EXISTS completed_at TIMESTAMP WITH TIME ZONE;

-- Churn scores: ensure all columns
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS risk_score DECIMAL(5,4);
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS risk_level VARCHAR(50);
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS days_since_last_order INTEGER;
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS order_count INTEGER;
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS last_order_date TIMESTAMP WITH TIME ZONE;

-- Feature flags: ensure all columns
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS key VARCHAR(100) UNIQUE;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS name VARCHAR(255);
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS enabled BOOLEAN DEFAULT false;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS rollout_percentage INTEGER DEFAULT 0;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS targeting_rules JSONB;
ALTER TABLE feature_flags ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Fraud events admin: ensure all columns
ALTER TABLE fraud_events_admin ADD COLUMN IF NOT EXISTS risk_score INTEGER;
ALTER TABLE fraud_events_admin ADD COLUMN IF NOT EXISTS action_taken VARCHAR(100);

-- Fraud review actions: ensure all columns
ALTER TABLE fraud_review_actions ADD COLUMN IF NOT EXISTS reviewer_id BIGINT;
ALTER TABLE fraud_review_actions ADD COLUMN IF NOT EXISTS action VARCHAR(50);
ALTER TABLE fraud_review_actions ADD COLUMN IF NOT EXISTS notes TEXT;

-- Restaurant order stats: ensure all columns
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS total_orders BIGINT DEFAULT 0;
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS total_revenue BIGINT DEFAULT 0;
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS avg_order_value DECIMAL(10,2) DEFAULT 0.0;
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS avg_rating DECIMAL(3,2) DEFAULT 0.0;
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS period_start TIMESTAMP WITH TIME ZONE;
ALTER TABLE restaurant_order_stats ADD COLUMN IF NOT EXISTS period_end TIMESTAMP WITH TIME ZONE;

-- Disputes: ensure all columns
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS order_id BIGINT;
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS customer_id BIGINT;
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS reason VARCHAR(255);
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'open';
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS resolution TEXT;
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS resolved_by BIGINT;
ALTER TABLE disputes ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMP WITH TIME ZONE;

-- Support tickets admin: ensure all columns
ALTER TABLE support_tickets_admin ADD COLUMN IF NOT EXISTS subject VARCHAR(255);
ALTER TABLE support_tickets_admin ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE support_tickets_admin ADD COLUMN IF NOT EXISTS priority VARCHAR(50) DEFAULT 'medium';
ALTER TABLE support_tickets_admin ADD COLUMN IF NOT EXISTS assigned_to BIGINT;
ALTER TABLE support_tickets_admin ADD COLUMN IF NOT EXISTS resolved_at TIMESTAMP WITH TIME ZONE;

-- DLQ events: ensure all columns
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS topic VARCHAR(255);
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS payload TEXT;
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS error TEXT;
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS attempts INTEGER DEFAULT 0;
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE dlq_events ADD COLUMN IF NOT EXISTS processed_at TIMESTAMP WITH TIME ZONE;

-- API keys admin: ensure all columns
ALTER TABLE api_keys_admin ADD COLUMN IF NOT EXISTS key_hash VARCHAR(255) NOT NULL;
ALTER TABLE api_keys_admin ADD COLUMN IF NOT EXISTS scopes TEXT;
ALTER TABLE api_keys_admin ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP WITH TIME ZONE;
ALTER TABLE api_keys_admin ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Audit events admin: ensure all columns
ALTER TABLE audit_events_admin ADD COLUMN IF NOT EXISTS metadata TEXT;
ALTER TABLE audit_events_admin ADD COLUMN IF NOT EXISTS signature VARCHAR(255);

-- Grant permissions
GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;
