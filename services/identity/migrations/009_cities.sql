-- cities table queried by PlatformRepository (previously missing -> 42P01)
CREATE TABLE IF NOT EXISTS cities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
INSERT INTO cities (name) VALUES ('Bangalore'),('Chennai'),('Delhi'),('Hyderabad'),('Mumbai'),('Pune')
ON CONFLICT (name) DO NOTHING;
