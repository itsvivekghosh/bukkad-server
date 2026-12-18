-- Trending Dishes
CREATE TABLE IF NOT EXISTS trending_dishes (
    id VARCHAR(64) PRIMARY KEY,
    restaurant_id VARCHAR(64) NOT NULL,
    menu_item_id VARCHAR(64) NOT NULL,
    dish_name VARCHAR(255) NOT NULL,
    score DECIMAL(10,4) NOT NULL DEFAULT 0,
    order_count INT NOT NULL DEFAULT 0,
    view_count INT NOT NULL DEFAULT 0,
    period_start TIMESTAMPTZ NOT NULL,
    period_end TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='trending_dishes' AND column_name='restaurant_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_trending_dishes_restaurant_id ON trending_dishes(restaurant_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='trending_dishes' AND column_name='score') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_trending_dishes_score ON trending_dishes(score DESC)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='trending_dishes' AND column_name='period_start') AND EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='trending_dishes' AND column_name='period_end') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_trending_dishes_period ON trending_dishes(period_start, period_end)'; END IF; END $$;
