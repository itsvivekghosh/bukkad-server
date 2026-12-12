-- order_items.menu_item_uuid: dual-identity column written by the Go
-- repository alongside legacy BIGINT menu_item_id.
ALTER TABLE IF EXISTS order_items ADD COLUMN IF NOT EXISTS menu_item_uuid UUID;
