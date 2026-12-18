-- Catalog UUID linkage for order items so inventory reservations can be
-- released/consumed against the catalog inventory table (keyed by UUID).
ALTER TABLE order_items ADD COLUMN IF NOT EXISTS menu_item_uuid UUID;
CREATE INDEX IF NOT EXISTS idx_order_items_menu_item_uuid
    ON order_items (menu_item_uuid) WHERE menu_item_uuid IS NOT NULL;
