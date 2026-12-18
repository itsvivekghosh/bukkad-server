-- Admin support-ticket repositories read ticket_number/customer_id/order_id/
-- category/description/resolution_notes, but on shared databases the
-- support_tickets table may come from engagement's shape (user_id only).
-- Add the admin-expected columns compatibly.
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS ticket_number TEXT;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS customer_id UUID;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS order_id BIGINT;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'general';
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS resolution_notes TEXT NOT NULL DEFAULT '';
