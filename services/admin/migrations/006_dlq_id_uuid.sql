-- 006_dlq_id_uuid.sql
-- dlq_entries.id was BIGINT (Java schema) while the Go admin models type
-- every entity ID as UUID; DLQ reprocess/skip queries bound UUID strings
-- into the BIGINT column and failed with SQLSTATE 22P02. Convert the PK
-- to UUID (md5-derived for any legacy rows) and drop the identity.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_name='dlq_entries' AND column_name='id' AND data_type='bigint') THEN
        BEGIN
            EXECUTE 'ALTER TABLE dlq_entries ALTER COLUMN id DROP IDENTITY';
        EXCEPTION WHEN OTHERS THEN NULL;
        END;
        EXECUTE 'ALTER TABLE dlq_entries ALTER COLUMN id DROP DEFAULT';
        EXECUTE 'ALTER TABLE dlq_entries ALTER COLUMN id TYPE UUID USING (md5(id::text)::uuid)';
        EXECUTE 'ALTER TABLE dlq_entries ALTER COLUMN id SET DEFAULT gen_random_uuid()';
    END IF;
END $$;
