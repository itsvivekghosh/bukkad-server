-- Shared-database deployments: the users table may have been created by
-- the commerce-owned DDL (BIGSERIAL id, no roles/permissions/mfa_enabled).
-- Identity repositories select these columns on every user read, so their
-- absence breaks login/profile entirely. Add them compatibly.
ALTER TABLE users ADD COLUMN IF NOT EXISTS roles TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE users ADD COLUMN IF NOT EXISTS permissions TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE users ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN NOT NULL DEFAULT false;
