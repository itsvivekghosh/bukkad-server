-- Idempotency Keys for Order From Post
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key VARCHAR(128) NOT NULL,
    post_id VARCHAR(64) NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL,
    order_id VARCHAR(64),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (key, post_id, user_id)
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='idempotency_keys' AND column_name='expires_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_idempotency_keys_expires ON idempotency_keys(expires_at)'; END IF; END $$;
