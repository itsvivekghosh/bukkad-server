-- Attachments
CREATE TABLE IF NOT EXISTS attachments (
    id VARCHAR(64) PRIMARY KEY,
    entity_type VARCHAR(32) NOT NULL, -- POST, MESSAGE, SUPPORT_TICKET, etc.
    entity_id VARCHAR(64) NOT NULL,
    url TEXT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(128) NOT NULL,
    uploaded_by VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='attachments' AND column_name='entity_type') AND EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='attachments' AND column_name='entity_id') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_attachments_entity ON attachments(entity_type, entity_id)'; END IF; END $$;
DO $$ BEGIN IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name='attachments' AND column_name='uploaded_by') THEN EXECUTE 'CREATE INDEX IF NOT EXISTS idx_attachments_uploaded_by ON attachments(uploaded_by)'; END IF; END $$;
