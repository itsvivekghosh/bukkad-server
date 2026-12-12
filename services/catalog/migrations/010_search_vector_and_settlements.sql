-- 010_search_vector_and_settlements.sql
-- Full-text search columns the Go search repositories filter on
-- (search_vector @@ websearch_tsquery(...)) plus settlement aggregate
-- columns on restaurant_settlements. Column generation is maintained by
-- Postgres (STORED generated columns) so no app-side trigger upkeep needed.
ALTER TABLE IF EXISTS restaurants ADD COLUMN IF NOT EXISTS search_vector TSVECTOR
    GENERATED ALWAYS AS (to_tsvector('english', coalesce(name,'') || ' ' || coalesce(description,''))) STORED;
ALTER TABLE IF EXISTS menu_items ADD COLUMN IF NOT EXISTS search_vector TSVECTOR
    GENERATED ALWAYS AS (to_tsvector('english', coalesce(name,'') || ' ' || coalesce(description,''))) STORED;

ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS order_count INTEGER NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS gross_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS commission DECIMAL(12,2) NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS restaurant_settlements ADD COLUMN IF NOT EXISTS net_amount DECIMAL(12,2) NOT NULL DEFAULT 0;
