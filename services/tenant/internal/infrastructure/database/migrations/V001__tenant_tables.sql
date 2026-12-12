-- Tenant Service initial schema
-- Run via GORM AutoMigrate or manually

-- Tenants table
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    domain VARCHAR(255) UNIQUE,
    logo_url VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending' NOT NULL,
    settings JSONB DEFAULT '{}',
    feature_flags JSONB DEFAULT '{}',
    billing_email VARCHAR(255),
    trial_ends_at TIMESTAMPTZ,
    subscription_id VARCHAR(100),
    owner_id UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_name ON tenants(name);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_status ON tenants(status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tenant_owner ON tenants(owner_id);

-- Onboarding Sessions table
CREATE TABLE IF NOT EXISTS onboarding_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id VARCHAR(36) UNIQUE NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    current_step INT DEFAULT 1 NOT NULL,
    total_steps INT DEFAULT 5 NOT NULL,
    started_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_onboarding_session_id ON onboarding_sessions(session_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_onboarding_tenant ON onboarding_sessions(tenant_id);

-- Onboarding Steps table
CREATE TABLE IF NOT EXISTS onboarding_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id VARCHAR(36) NOT NULL REFERENCES onboarding_sessions(session_id) ON DELETE CASCADE,
    step_number INT NOT NULL,
    name VARCHAR(50) NOT NULL,
    description TEXT,
    required BOOLEAN DEFAULT true NOT NULL,
    completed BOOLEAN DEFAULT false NOT NULL,
    data JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_onboarding_step_session_step ON onboarding_steps(session_id, step_number);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_onboarding_step_session ON onboarding_steps(session_id);

-- Domain Verifications table
CREATE TABLE IF NOT EXISTS domain_verifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain VARCHAR(255) NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    status VARCHAR(20) DEFAULT 'pending' NOT NULL,
    verification_method VARCHAR(20) NOT NULL,
    verification_token VARCHAR(64) NOT NULL UNIQUE,
    verified_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_domain_verification_domain ON domain_verifications(domain) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_domain_verification_token ON domain_verifications(verification_token) WHERE deleted_at IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_domain_verification_tenant ON domain_verifications(tenant_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_domain_verification_status ON domain_verifications(status);

-- Feature Flags table
CREATE TABLE IF NOT EXISTS feature_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    key VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    default_value TEXT NOT NULL,
    value_type VARCHAR(20) DEFAULT 'boolean' NOT NULL,
    overridden BOOLEAN DEFAULT false NOT NULL,
    value TEXT,
    targeting_rules JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_feature_flag_tenant_key ON feature_flags(tenant_id, key) WHERE deleted_at IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_feature_flag_tenant ON feature_flags(tenant_id);

-- Usage Metrics table
CREATE TABLE IF NOT EXISTS usage_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    metric VARCHAR(100) NOT NULL,
    time_window INTERVAL NOT NULL,
    count BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_metric_tenant ON usage_metrics(tenant_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_metric_metric ON usage_metrics(metric);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_metric_tenant_metric ON usage_metrics(tenant_id, metric);

-- Users table (for Tenant Service - minimal)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    avatar_url VARCHAR(500),
    is_active BOOLEAN DEFAULT true NOT NULL,
    is_verified BOOLEAN DEFAULT false NOT NULL,
    email_verified BOOLEAN DEFAULT false NOT NULL,
    phone_verified BOOLEAN DEFAULT false NOT NULL,
    mfa_enabled BOOLEAN DEFAULT false NOT NULL,
    mfa_secret VARCHAR(255),
    last_login_at TIMESTAMPTZ,
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    roles TEXT[] DEFAULT '{}',
    scopes TEXT[] DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_user_email_tenant ON users(email, tenant_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_user_phone_tenant ON users(phone, tenant_id) WHERE deleted_at IS NULL AND phone IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_user_tenant ON users(tenant_id);

-- Sessions table
CREATE TABLE IF NOT EXISTS sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    access_token VARCHAR(512) NOT NULL UNIQUE,
    refresh_token VARCHAR(512) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    user_agent TEXT,
    ip_address VARCHAR(45),
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_tenant_user ON sessions(tenant_id, user_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_access_token ON sessions(access_token) WHERE deleted_at IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_refresh_token ON sessions(refresh_token) WHERE deleted_at IS NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_expires ON sessions(expires_at);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_sessions_revoked ON sessions(revoked_at) WHERE revoked_at IS NOT NULL;

-- MFA Devices table
CREATE TABLE IF NOT EXISTS mfa_devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    name VARCHAR(100),
    secret VARCHAR(255) NOT NULL,
    backup_codes TEXT[],
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mfa_user_tenant ON mfa_devices(user_id, tenant_id);

-- Enable Row Level Security
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE onboarding_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE onboarding_steps ENABLE ROW LEVEL SECURITY;
ALTER TABLE domain_verifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE feature_flags ENABLE ROW LEVEL SECURITY;
ALTER TABLE usage_metrics ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE mfa_devices ENABLE ROW LEVEL SECURITY;

-- RLS Policies - Tenant Isolation
CREATE POLICY tenant_isolation ON tenants
    USING (id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON onboarding_sessions
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON onboarding_steps
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON domain_verifications
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON feature_flags
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON usage_metrics
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON sessions
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

CREATE POLICY tenant_isolation ON mfa_devices
    USING (tenant_id = current_setting('app.current_tenant')::uuid);

-- Platform admin bypass
CREATE POLICY platform_admin_access ON tenants
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON onboarding_sessions
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON onboarding_steps
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON domain_verifications
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON feature_flags
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON usage_metrics
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON users
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON sessions
    USING (current_setting('app.is_platform_admin')::boolean = true);

CREATE POLICY platform_admin_access ON mfa_devices
    USING (current_setting('app.is_platform_admin')::boolean = true);

-- gormx.BaseModel (platform/database/gormx) always inserts a Version column
-- (optimistic locking); tables created without it fail every INSERT.
ALTER TABLE IF EXISTS tenants ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS onboarding_sessions ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS onboarding_steps ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS domain_verifications ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS feature_flags ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS usage_metrics ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS users ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS sessions ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
ALTER TABLE IF EXISTS mfa_devices ADD COLUMN IF NOT EXISTS version BIGINT NOT NULL DEFAULT 0;
