CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY,
  email TEXT UNIQUE,
  phone TEXT,
  password_hash TEXT,
  first_name TEXT,
  last_name TEXT,
  roles TEXT[] DEFAULT '{}',
  scopes TEXT[] DEFAULT '{}',
  tenant_id UUID,
  is_active BOOLEAN DEFAULT true,
  email_verified BOOLEAN DEFAULT false,
  phone_verified BOOLEAN DEFAULT false,
  mfa_enabled BOOLEAN DEFAULT false,
  mfa_secret TEXT,
  last_login_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now(),
  deleted_at TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS sessions (id UUID PRIMARY KEY, user_id UUID NOT NULL, refresh_token TEXT, expires_at TIMESTAMPTZ, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS oauth2_clients (id UUID PRIMARY KEY, name TEXT, secret_hash TEXT, redirect_uris TEXT[], scopes TEXT[], created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (id UUID PRIMARY KEY, client_id UUID, user_id UUID, code TEXT, code_hash TEXT, redirect_uri TEXT, scopes TEXT[], expires_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS oauth2_access_tokens (id UUID PRIMARY KEY, client_id UUID, user_id UUID, token_hash TEXT, scopes TEXT[], expires_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS oauth2_refresh_tokens (id UUID PRIMARY KEY, client_id UUID, user_id UUID, token_hash TEXT, scopes TEXT[], family_id TEXT, expires_at TIMESTAMPTZ, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS devices (id UUID PRIMARY KEY, user_id UUID NOT NULL, device_id TEXT, name TEXT, platform TEXT, push_token TEXT, is_trusted BOOLEAN DEFAULT false, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS addresses (id UUID PRIMARY KEY, user_id UUID NOT NULL, label TEXT, recipient TEXT, line1 TEXT, city TEXT, is_default BOOLEAN DEFAULT false, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE IF NOT EXISTS tenants (id UUID PRIMARY KEY, name TEXT, slug TEXT UNIQUE, domain TEXT, is_active BOOLEAN DEFAULT true, created_at TIMESTAMPTZ DEFAULT now());
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_agent TEXT;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS ip TEXT;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS device_id TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS mfa_secret TEXT;
