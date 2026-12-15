-- Catalog repositories insert created_at/updated_at (and promo_banners.is_active),
-- but the initial schema defines menu_categories without timestamps and
-- promo_banners with only `active`. Add the missing columns compatibly.
ALTER TABLE menu_categories ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE menu_categories ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE promo_banners ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
UPDATE promo_banners SET is_active = active WHERE is_active IS DISTINCT FROM active;
