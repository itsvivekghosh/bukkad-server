-- Menu Item Views for Trending Calculation
CREATE TABLE IF NOT EXISTS menu_item_views (
    id BIGSERIAL PRIMARY KEY,
    menu_item_id VARCHAR(64) NOT NULL,
    viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_menu_item_views_item_id ON menu_item_views(menu_item_id);
CREATE INDEX IF NOT EXISTS idx_menu_item_views_viewed_at ON menu_item_views(viewed_at DESC);