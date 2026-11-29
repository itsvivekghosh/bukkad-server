-- Engagement Service Database Schema - COMPLETE with all columns
-- Matches Go structs in services/engagement/internal/entity/*.go

DROP TABLE IF EXISTS trending_dishes CASCADE;
DROP TABLE IF EXISTS delivery_surveys CASCADE;
DROP TABLE IF EXISTS order_references CASCADE;
DROP TABLE IF EXISTS fraud_alerts CASCADE;
DROP TABLE IF EXISTS support_chat_messages CASCADE;
DROP TABLE IF EXISTS support_chat_rooms CASCADE;
DROP TABLE IF EXISTS support_tickets CASCADE;
DROP TABLE IF EXISTS survey_responses CASCADE;
DROP TABLE IF EXISTS surveys CASCADE;
DROP TABLE IF EXISTS fraud_flags CASCADE;
DROP TABLE IF EXISTS fraud_cases CASCADE;
DROP TABLE IF EXISTS fraud_scores CASCADE;
DROP TABLE IF EXISTS fraud_alerts CASCADE;
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS affiliate_referrals CASCADE;
DROP TABLE IF EXISTS affiliate_codes CASCADE;
DROP TABLE IF EXISTS referrals CASCADE;
DROP TABLE IF EXISTS loyalty_points_ledger CASCADE;
DROP TABLE IF EXISTS loyalty_point_balances CASCADE;
DROP TABLE IF EXISTS post_comments CASCADE;
DROP TABLE IF EXISTS post_likes CASCADE;
DROP TABLE IF EXISTS posts CASCADE;
DROP TABLE IF EXISTS chat_session_messages CASCADE;
DROP TABLE IF EXISTS chat_sessions CASCADE;
DROP TABLE IF EXISTS chat_rooms CASCADE;
DROP TABLE IF EXISTS attachments CASCADE;
DROP TABLE IF EXISTS outbox_events CASCADE;

-- Posts table
CREATE TABLE posts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    restaurant_id BIGINT,
    content TEXT NOT NULL,
    image_url TEXT,
    visibility VARCHAR(50) DEFAULT 'public',
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0,
    is_converted BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Post Likes table
CREATE TABLE post_likes (
    id BIGSERIAL PRIMARY KEY,
    post_id BIGINT REFERENCES posts(id),
    user_id BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(post_id, user_id)
);

-- Post Comments table
CREATE TABLE post_comments (
    id BIGSERIAL PRIMARY KEY,
    post_id BIGINT REFERENCES posts(id),
    user_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Chat Sessions table
CREATE TABLE chat_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    customer_id BIGINT,
    agent_id BIGINT,
    session_id BIGINT,
    order_id BIGINT,
    agent_id BIGINT,
    status VARCHAR(50) DEFAULT 'active',
    priority VARCHAR(50),
    subject VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    closed_at TIMESTAMP WITH TIME ZONE
);

-- Chat Session Messages table
CREATE TABLE chat_session_messages (
    id BIGSERIAL PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES chat_sessions(id),
    sender_id BIGINT NOT NULL,
    content TEXT NOT NULL,
    message_type VARCHAR(50) DEFAULT 'text',
    attachment_url TEXT,
    content_type VARCHAR(100),
    sender_role VARCHAR(50),
    reply_to_id BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Chat Rooms table
CREATE TABLE chat_rooms (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    type VARCHAR(50) DEFAULT 'support',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Attachments table
CREATE TABLE attachments (
    id BIGSERIAL PRIMARY KEY,
    entity_type VARCHAR(50),
    entity_id BIGINT,
    file_name VARCHAR(255),
    file_url TEXT,
    file_size BIGINT,
    mime_type VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Loyalty Point Balances table
CREATE TABLE loyalty_point_balances (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT UNIQUE NOT NULL,
    points BIGINT DEFAULT 0,
    lifetime_points BIGINT DEFAULT 0,
    tier VARCHAR(50) DEFAULT 'bronze',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Loyalty Points Ledger table
CREATE TABLE loyalty_points_ledger (
    id BIGSERIAL PRIMARY KEY,
    customer_id BIGINT NOT NULL,
    points BIGINT NOT NULL,
    transaction_type VARCHAR(50) NOT NULL DEFAULT 'credit',
    reference_id BIGINT,
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Referrals table
CREATE TABLE referrals (
    id BIGSERIAL PRIMARY KEY,
    referrer_id BIGINT NOT NULL,
    referee_id BIGINT,
    referred_id BIGINT,
    code VARCHAR(50),
    reward BIGINT DEFAULT 0,
    reward_amount BIGINT DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Affiliate Codes table
CREATE TABLE affiliate_codes (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    affiliate_id BIGINT NOT NULL,
    commission_rate DECIMAL(5,2) DEFAULT 0.0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Affiliate Referrals table
CREATE TABLE affiliate_referrals (
    id BIGSERIAL PRIMARY KEY,
    affiliate_id BIGINT NOT NULL,
    referee_id BIGINT,
    code VARCHAR(50),
    commission_earned BIGINT DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Notifications table
CREATE TABLE notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    title VARCHAR(255),
    body TEXT,
    type VARCHAR(50),
    reference_id BIGINT,
    reference_type VARCHAR(50),
    content TEXT,
    read BOOLEAN DEFAULT false,
    is_read BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Chat Rooms table (duplicate - keeping)
CREATE TABLE chat_rooms (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    type VARCHAR(50) DEFAULT 'support',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Fraud Cases table
CREATE TABLE fraud_cases (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT,
    event_type VARCHAR(100),
    risk_score INTEGER,
    status VARCHAR(50) DEFAULT 'open',
    assigned_to BIGINT,
    resolution TEXT,
    details TEXT,
    detection_method VARCHAR(100),
    confidence_level INTEGER,
    fraud_type VARCHAR(100),
    flags_found INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- Fraud Scores table
CREATE TABLE fraud_scores (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    score INTEGER NOT NULL,
    risk_level VARCHAR(50) DEFAULT 'medium',
    entity_id BIGINT,
    entity_type VARCHAR(50),
    level VARCHAR(50),
    factors JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Fraud Alerts table
CREATE TABLE fraud_alerts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT,
    event_type VARCHAR(100),
    risk_score INTEGER,
    status VARCHAR(50) DEFAULT 'open',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Surveys table
CREATE TABLE surveys (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255),
    questions JSONB,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Survey Responses table
CREATE TABLE survey_responses (
    id BIGSERIAL PRIMARY KEY,
    survey_id BIGINT REFERENCES surveys(id),
    user_id BIGINT,
    answers JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Trending Dishes table
CREATE TABLE trending_dishes (
    id BIGSERIAL PRIMARY KEY,
    dish_name VARCHAR(255),
    restaurant_id BIGINT,
    order_count INTEGER DEFAULT 0,
    period_start TIMESTAMP WITH TIME ZONE,
    period_end TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Support Tickets table
CREATE TABLE support_tickets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    subject VARCHAR(255),
    description TEXT,
    status VARCHAR(50) DEFAULT 'open',
    priority VARCHAR(50) DEFAULT 'medium',
    assigned_to BIGINT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    resolved_at TIMESTAMP WITH TIME ZONE
);

-- Support Chat Rooms table
CREATE TABLE support_chat_rooms (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT,
    agent_id BIGINT,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Support Chat Messages table
CREATE TABLE support_chat_messages (
    id BIGSERIAL PRIMARY KEY,
    room_id BIGINT REFERENCES support_chat_rooms(id),
    sender_id BIGINT,
    content TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Order References table
CREATE TABLE order_references (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    customer_id BIGINT NOT NULL,
    reference_type VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Delivery Surveys table
CREATE TABLE delivery_surveys (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT,
    rating INTEGER CHECK (rating BETWEEN 1 AND 5),
    feedback TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_posts_user ON posts(user_id);
CREATE INDEX idx_posts_restaurant ON posts(restaurant_id);
CREATE INDEX idx_post_likes_post ON post_likes(post_id);
CREATE INDEX idx_post_comments_post ON post_comments(post_id);
CREATE INDEX idx_chat_sessions_user ON chat_sessions(user_id);
CREATE INDEX idx_chat_messages_session ON chat_session_messages(session_id);
CREATE INDEX idx_loyalty_balances_customer ON loyalty_point_balances(customer_id);
CREATE INDEX idx_loyalty_ledger_customer ON loyalty_points_ledger(customer_id);
CREATE INDEX idx_referrals_referrer ON referrals(referrer_id);
CREATE INDEX idx_notifications_user ON notifications(user_id);
CREATE INDEX idx_fraud_cases_user ON fraud_cases(user_id);
CREATE INDEX idx_support_tickets_user ON support_tickets(user_id);

GRANT ALL ON ALL TABLES IN SCHEMA public TO bhukkad;
GRANT ALL ON ALL SEQUENCES IN SCHEMA public TO bhukkad;