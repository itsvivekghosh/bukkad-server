-- reviews.id: BIGINT identity -> UUID (Go catalog code inserts UUID review
-- IDs). Existing rows are remapped through a temporary old->new ID map so
-- review_images links survive.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'reviews' AND column_name = 'id' AND data_type = 'bigint'
    ) THEN
        ALTER TABLE review_images DROP CONSTRAINT IF EXISTS review_images_review_id_fkey;

        ALTER TABLE reviews ADD COLUMN id_new UUID;
        CREATE TEMP TABLE review_id_map AS
            SELECT id AS old_id, gen_random_uuid() AS new_id FROM reviews;
        UPDATE reviews r SET id_new = m.new_id FROM review_id_map m WHERE m.old_id = r.id;

        ALTER TABLE review_images ADD COLUMN IF NOT EXISTS review_id_new UUID;
        UPDATE review_images ri SET review_id_new = m.new_id
        FROM review_id_map m WHERE m.old_id = ri.review_id;
        DELETE FROM review_images WHERE review_id_new IS NULL;
        ALTER TABLE review_images DROP COLUMN review_id;
        ALTER TABLE review_images RENAME COLUMN review_id_new TO review_id;
        ALTER TABLE review_images ALTER COLUMN review_id SET NOT NULL;

        ALTER TABLE reviews ALTER COLUMN id DROP IDENTITY IF EXISTS;
        ALTER TABLE reviews DROP COLUMN id;
        ALTER TABLE reviews RENAME COLUMN id_new TO id;
        ALTER TABLE reviews ADD PRIMARY KEY (id);
        ALTER TABLE reviews ALTER COLUMN id SET DEFAULT gen_random_uuid();
        ALTER TABLE reviews ALTER COLUMN id SET NOT NULL;
        DROP TABLE review_id_map;

        ALTER TABLE review_images ADD CONSTRAINT review_images_review_id_fkey
            FOREIGN KEY (review_id) REFERENCES reviews(id) ON DELETE CASCADE;
    END IF;
END $$;
