-- Gateway dynamic routing tables (services registry + routes), derived
-- from gateway repository SQL + models. dlq_entries is admin-owned
-- (created by admin migrations) and shared here.
CREATE TABLE IF NOT EXISTS services (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL DEFAULT '',
    health_path TEXT NOT NULL DEFAULT '/health',
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL DEFAULT 'ACTIVE',
    registered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS routes (
    id UUID PRIMARY KEY,
    service_id UUID NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    path TEXT NOT NULL DEFAULT '',
    method TEXT NOT NULL DEFAULT 'GET',
    target_url TEXT NOT NULL DEFAULT '',
    timeout INT NOT NULL DEFAULT 30,
    retries INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_routes_service_id ON routes(service_id);
