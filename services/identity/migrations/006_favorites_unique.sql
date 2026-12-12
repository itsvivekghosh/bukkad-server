-- 006_favorites_unique.sql
-- user_favorites had no UNIQUE(user_id, restaurant_id), so the repository's
-- INSERT ... ON CONFLICT (user_id, restaurant_id) failed with SQLSTATE 42P10.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'uq_user_favorites_user_restaurant'
    ) THEN
        -- Deduplicate any pre-existing rows before adding the constraint.
        DELETE FROM user_favorites a USING user_favorites b
        WHERE a.ctid < b.ctid
          AND a.user_id = b.user_id
          AND a.restaurant_id = b.restaurant_id;
        ALTER TABLE user_favorites
            ADD CONSTRAINT uq_user_favorites_user_restaurant
            UNIQUE (user_id, restaurant_id);
    END IF;
END $$;
