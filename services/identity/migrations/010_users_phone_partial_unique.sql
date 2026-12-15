-- Email-only registrations store phone as '' (empty string). A plain
-- UNIQUE constraint on users.phone therefore rejects every email-only
-- signup after the first ("duplicate key value violates unique
-- constraint users_phone_key"). The constraint originates from the
-- commerce-owned shared users DDL (phone VARCHAR UNIQUE); replace it
-- with a partial unique index that only constrains real phone numbers.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.table_constraints
               WHERE table_name = 'users' AND constraint_name = 'users_phone_key'
                 AND constraint_type = 'UNIQUE') THEN
        ALTER TABLE users DROP CONSTRAINT users_phone_key;
    END IF;
END $$;
DROP INDEX IF EXISTS users_phone_key;
CREATE UNIQUE INDEX IF NOT EXISTS users_phone_key ON users(phone) WHERE phone <> '';
