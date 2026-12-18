-- Notifications
CREATE TABLE IF NOT EXISTS notifications (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    channel VARCHAR(16) NOT NULL, -- EMAIL, SMS, PUSH
    template VARCHAR(64) NOT NULL,
    subject VARCHAR(255),
    body TEXT NOT NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'PENDING', -- SENT, FAILED, PENDING
    data JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='notifications' AND column_name='user_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='notifications' AND column_name='channel') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_notifications_channel ON notifications(channel)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='notifications' AND column_name='status') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications(status)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='notifications' AND column_name='created_at') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(created_at DESC)'; END IF; END $$;
