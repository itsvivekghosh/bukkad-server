-- Membership plans for the identity service (optional; code falls back to defaults when absent).
CREATE TABLE IF NOT EXISTS membership_plans (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_cents BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'USD',
    features JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO membership_plans (id, name, description, price_cents, currency, features)
VALUES
    ('basic', 'Basic', 'Basic membership with standard features', 0, 'USD', '["Basic access", "Email support"]'::jsonb),
    ('premium', 'Premium', 'Premium membership with advanced features', 999, 'USD', '["Priority support", "Advanced analytics", "API access", "Custom branding"]'::jsonb),
    ('enterprise', 'Enterprise', 'Enterprise membership with full features', 4999, 'USD', '["Dedicated support", "Custom integrations", "SLA guarantee", "White-label"]'::jsonb)
ON CONFLICT (id) DO NOTHING;
