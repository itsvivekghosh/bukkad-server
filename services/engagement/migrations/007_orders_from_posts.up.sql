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

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='orders_from_posts' AND column_name='post_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_orders_from_posts_post_id ON orders_from_posts(post_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='orders_from_posts' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_orders_from_posts_user_id ON orders_from_posts(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='orders_from_posts' AND column_name='idempotency_key') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_orders_from_posts_idempotency_key ON orders_from_posts(idempotency_key)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='orders_from_posts' AND column_name='status') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_orders_from_posts_status ON orders_from_posts(status)'; END IF; END $$;
