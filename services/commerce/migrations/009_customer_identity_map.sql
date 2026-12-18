-- 009_customer_identity_map.sql
-- Maps identity-service UUID user ids to the legacy BIGINT customer ids
-- commerce orders/carts/coupons are keyed by. Legacy customer endpoints
-- previously required a numeric customer_id in the token `sub`, which
-- UUID-issuing tokens can never satisfy.
CREATE SEQUENCE IF NOT EXISTS customer_identity_seq;
DO $$
DECLARE
    max_id BIGINT;
BEGIN
    SELECT COALESCE(MAX(id), 0) INTO max_id FROM users;
    IF max_id > 0 THEN
        PERFORM setval('customer_identity_seq', max_id + 1, false);
    END IF;
EXCEPTION WHEN OTHERS THEN NULL;
END $$;

CREATE TABLE IF NOT EXISTS customer_identity_map (
    identity_user_id TEXT PRIMARY KEY,
    legacy_customer_id BIGINT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
