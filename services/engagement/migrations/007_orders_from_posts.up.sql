-- Orders From Posts
CREATE TABLE IF NOT EXISTS orders_from_posts (
    id VARCHAR(64) PRIMARY KEY,
    post_id VARCHAR(64) NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL,
    order_id VARCHAR(64) NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL UNIQUE,
    status VARCHAR(16) NOT NULL DEFAULT 'PENDING', -- PENDING, COMPLETED, FAILED
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_from_posts_post_id ON orders_from_posts(post_id);
CREATE INDEX IF NOT EXISTS idx_orders_from_posts_user_id ON orders_from_posts(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_from_posts_idempotency_key ON orders_from_posts(idempotency_key);
CREATE INDEX IF NOT EXISTS idx_orders_from_posts_status ON orders_from_posts(status);