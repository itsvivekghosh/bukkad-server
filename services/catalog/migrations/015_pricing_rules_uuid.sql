-- Align dynamic_pricing_rules with the Go catalog schema.
-- Legacy table (001_initial) used bigint identity + rule_name/active and no
-- updated_at, while the Go repository writes (id uuid, restaurant_id uuid,
-- name, is_active, updated_at). The 005 restaurant PK migration converted
-- restaurants.id to uuid but left this table on bigint, orphaning pricing
-- rules. This migration converts the table to the Go schema; legacy rows
-- keep their rule_name/multiplier but lose the bigint restaurant linkage
-- (restaurant_id is set NULL) because those IDs no longer exist.

ALTER TABLE public.dynamic_pricing_rules
    ADD COLUMN IF NOT EXISTS name character varying(100),
    ADD COLUMN IF NOT EXISTS is_active boolean DEFAULT true,
    ADD COLUMN IF NOT EXISTS updated_at timestamp(6) without time zone DEFAULT now();

UPDATE public.dynamic_pricing_rules
SET name = COALESCE(name, rule_name),
    is_active = COALESCE(is_active, active, true),
    updated_at = COALESCE(updated_at, created_at, now())
WHERE name IS NULL OR is_active IS NULL OR updated_at IS NULL;

ALTER TABLE public.dynamic_pricing_rules
    ALTER COLUMN id DROP IDENTITY IF EXISTS;

ALTER TABLE public.dynamic_pricing_rules
    ALTER COLUMN restaurant_id TYPE uuid USING NULL::uuid,
    ALTER COLUMN id TYPE uuid USING gen_random_uuid(),
    ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE public.dynamic_pricing_rules
    ALTER COLUMN name SET NOT NULL,
    ALTER COLUMN restaurant_id DROP NOT NULL;

ALTER TABLE public.dynamic_pricing_rules
    ALTER COLUMN rule_name DROP NOT NULL;
