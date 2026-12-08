DROP INDEX IF EXISTS idx_orders_from_posts_status;
DROP INDEX IF EXISTS idx_orders_from_posts_idempotency_key;
DROP INDEX IF EXISTS idx_orders_from_posts_user_id;
DROP INDEX IF EXISTS idx_orders_from_posts_post_id;
DROP TABLE IF EXISTS orders_from_posts;