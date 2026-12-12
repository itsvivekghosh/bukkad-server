-- Affiliate code columns used by dev bootstrap + affiliate repository
-- (max_uses/current_uses/status naming from the Java-era schema).
ALTER TABLE affiliate_codes ADD COLUMN IF NOT EXISTS max_uses INT NOT NULL DEFAULT 0;
ALTER TABLE affiliate_codes ADD COLUMN IF NOT EXISTS current_uses INT NOT NULL DEFAULT 0;
ALTER TABLE affiliate_codes ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active';
