-- Reviews by menu item / order (nullable; legacy rows keep NULL)
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS menu_item_id UUID;
ALTER TABLE reviews ADD COLUMN IF NOT EXISTS order_id UUID;

CREATE INDEX IF NOT EXISTS idx_reviews_menu_item_id ON reviews(menu_item_id);
CREATE INDEX IF NOT EXISTS idx_reviews_order_id ON reviews(order_id);
