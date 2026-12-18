-- Convert subscription_plans.id from UUID to BIGINT identity: Go domain
-- and handlers use int64 plan IDs (ParamsInt), while the consolidated
-- schema created UUID keys that cannot scan into int64. Existing
-- deliveries are remapped through a temporary old->new ID map.
ALTER TABLE subscription_deliveries DROP CONSTRAINT IF EXISTS subscription_deliveries_subscription_plan_id_fkey;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'subscription_plans' AND column_name = 'id' AND data_type = 'uuid'
    ) THEN
        ALTER TABLE subscription_plans ADD COLUMN id_new BIGINT GENERATED ALWAYS AS IDENTITY;
        CREATE TEMP TABLE plan_id_map AS SELECT id AS old_id, id_new AS new_id FROM subscription_plans;

        ALTER TABLE subscription_deliveries ADD COLUMN IF NOT EXISTS subscription_plan_id_new BIGINT;
        UPDATE subscription_deliveries d
        SET subscription_plan_id_new = m.new_id
        FROM plan_id_map m
        WHERE m.old_id = d.subscription_plan_id;
        DELETE FROM subscription_deliveries WHERE subscription_plan_id_new IS NULL;
        ALTER TABLE subscription_deliveries DROP COLUMN subscription_plan_id;
        ALTER TABLE subscription_deliveries RENAME COLUMN subscription_plan_id_new TO subscription_plan_id;
        ALTER TABLE subscription_deliveries ALTER COLUMN subscription_plan_id SET NOT NULL;

        ALTER TABLE subscription_plans DROP COLUMN id;
        ALTER TABLE subscription_plans RENAME COLUMN id_new TO id;
        ALTER TABLE subscription_plans ADD PRIMARY KEY (id);
        DROP TABLE plan_id_map;
    END IF;
END $$;

ALTER TABLE subscription_deliveries ADD CONSTRAINT subscription_deliveries_subscription_plan_id_fkey
    FOREIGN KEY (subscription_plan_id) REFERENCES subscription_plans(id) ON DELETE CASCADE;
