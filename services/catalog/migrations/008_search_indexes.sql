-- Search/list indexes for high-traffic catalog reads.
-- Trigram GIN indexes make the ILIKE fallback in tsvector search fast;
-- composite indexes support restaurant listing sorted by rating/recency.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_restaurants_name_trgm
    ON restaurants USING gin (name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_menu_items_name_trgm
    ON menu_items USING gin (name gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_restaurants_active_rating
    ON restaurants (is_active, rating DESC, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_reviews_restaurant_status_created
    ON reviews (restaurant_id, status, created_at DESC);
