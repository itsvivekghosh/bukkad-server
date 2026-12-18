-- 007_id_uuid_columns.sql
-- The Go identity repositories address users by a UUID column `id_uuid`
-- (and addresses by `user_id_uuid`), while legacy databases key users by
-- BIGINT `id`. Add the UUID columns compatibly on both shapes:
--   * UUID-native DBs: id_uuid is a generated column mirroring id.
--   * Legacy BIGINT DBs: id_uuid is a plain column backfilled with
--     md5(id::text)::uuid (stable, distinct per legacy id).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='users' AND column_name='id' AND data_type='uuid') THEN
        BEGIN
            EXECUTE 'ALTER TABLE users ADD COLUMN IF NOT EXISTS id_uuid UUID GENERATED ALWAYS AS (id) STORED';
        EXCEPTION WHEN OTHERS THEN NULL;
        END;
    ELSIF EXISTS (SELECT 1 FROM information_schema.columns
                  WHERE table_name='users' AND column_name='id' AND data_type='bigint') THEN
        EXECUTE 'ALTER TABLE users ADD COLUMN IF NOT EXISTS id_uuid UUID';
        EXECUTE 'UPDATE users SET id_uuid = md5(id::text)::uuid WHERE id_uuid IS NULL';
    END IF;
END $$;

ALTER TABLE IF EXISTS user_addresses ADD COLUMN IF NOT EXISTS user_id_uuid UUID;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='user_addresses' AND column_name='user_id' AND data_type='uuid') THEN
        EXECUTE 'UPDATE user_addresses SET user_id_uuid = user_id WHERE user_id_uuid IS NULL AND user_id IS NOT NULL';
    ELSIF EXISTS (SELECT 1 FROM information_schema.columns
                  WHERE table_name='user_addresses' AND column_name='user_id' AND data_type='bigint') THEN
        EXECUTE 'UPDATE user_addresses SET user_id_uuid = md5(user_id::text)::uuid WHERE user_id_uuid IS NULL AND user_id IS NOT NULL';
    END IF;
END $$;
