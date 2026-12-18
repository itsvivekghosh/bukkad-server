-- Align churn_scores with the Go repository (user_id/factors/etc. columns
-- and the (user_id) unique index its ON CONFLICT upsert requires), and add
-- experiment_exposures used by the experiment assignment repository.

ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS user_id UUID;
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS risk_level TEXT NOT NULL DEFAULT '';
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS factors TEXT NOT NULL DEFAULT '';
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS last_order_at TIMESTAMPTZ;
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS total_orders BIGINT NOT NULL DEFAULT 0;
ALTER TABLE churn_scores ADD COLUMN IF NOT EXISTS total_spent DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE churn_scores ALTER COLUMN customer_id DROP NOT NULL;
ALTER TABLE churn_scores ALTER COLUMN model_version DROP NOT NULL;
ALTER TABLE churn_scores ALTER COLUMN computed_at DROP NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_churn_scores_user_unique ON churn_scores(user_id);

CREATE TABLE IF NOT EXISTS experiment_exposures (
    id UUID PRIMARY KEY,
    experiment_key TEXT NOT NULL,
    user_id UUID NOT NULL,
    variant TEXT NOT NULL DEFAULT '',
    bucket INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (experiment_key, user_id)
);
