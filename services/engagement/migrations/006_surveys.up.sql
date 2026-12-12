-- Survey Responses
CREATE TABLE IF NOT EXISTS survey_responses (
    id VARCHAR(64) PRIMARY KEY,
    survey_id VARCHAR(64) NOT NULL,
    user_id VARCHAR(64) NOT NULL,
    answers JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='survey_responses' AND column_name='survey_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_survey_responses_survey_id ON survey_responses(survey_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='survey_responses' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_survey_responses_user_id ON survey_responses(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='survey_responses' AND column_name='created_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_survey_responses_created_at ON survey_responses(created_at DESC)'; END IF; END $$;
