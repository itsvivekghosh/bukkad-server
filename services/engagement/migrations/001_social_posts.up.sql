-- Social Posts
CREATE TABLE IF NOT EXISTS social_posts (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    content TEXT NOT NULL,
    restaurant_id VARCHAR(64),
    media_urls TEXT[],
    likes_count INT DEFAULT 0,
    comments_count INT DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_posts' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_posts_user_id ON social_posts(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_posts' AND column_name='restaurant_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_posts_restaurant_id ON social_posts(restaurant_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_posts' AND column_name='created_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_posts_created_at ON social_posts(created_at DESC)'; END IF; END $$;

-- Social Likes
CREATE TABLE IF NOT EXISTS social_likes (
    post_id VARCHAR(64) NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (post_id, user_id)
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_likes' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_likes_user_id ON social_likes(user_id)'; END IF; END $$;

-- Social Comments
CREATE TABLE IF NOT EXISTS social_comments (
    id VARCHAR(64) PRIMARY KEY,
    post_id VARCHAR(64) NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
    user_id VARCHAR(64) NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_comments' AND column_name='post_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_comments_post_id ON social_comments(post_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_comments' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_comments_user_id ON social_comments(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='social_comments' AND column_name='created_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_social_comments_created_at ON social_comments(created_at DESC)'; END IF; END $$;
