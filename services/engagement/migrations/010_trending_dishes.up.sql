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

CREATE INDEX IF NOT EXISTS idx_trending_dishes_restaurant_id ON trending_dishes(restaurant_id);
CREATE INDEX IF NOT EXISTS idx_trending_dishes_score ON trending_dishes(score DESC);
CREATE INDEX IF NOT EXISTS idx_trending_dishes_period ON trending_dishes(period_start, period_end);