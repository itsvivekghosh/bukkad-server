-- Dual user identifiers: legacy BIGINT `id` (identity-generated, scanned
-- into model.User.BigIntID) alongside UUID `id_uuid` (used by all Go
-- handlers/services as the user identity). Existing UUID primary key
-- becomes id_uuid; a new BIGINT identity column takes the `id` name.
ALTER TABLE users RENAME COLUMN id TO id_uuid;
ALTER TABLE users ADD COLUMN id BIGINT GENERATED ALWAYS AS IDENTITY;
ALTER TABLE users ALTER COLUMN id_uuid SET DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_id_bigint ON users(id);

-- Addresses: user_id_uuid mirrors user_id for the renamed repository queries.
ALTER TABLE user_addresses ADD COLUMN IF NOT EXISTS user_id_uuid UUID;
UPDATE user_addresses SET user_id_uuid = user_id WHERE user_id_uuid IS NULL;
CREATE INDEX IF NOT EXISTS idx_user_addresses_user_id_uuid ON user_addresses(user_id_uuid);
