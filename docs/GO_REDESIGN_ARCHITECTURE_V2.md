# Go Services Redesign Architecture - Enhanced with Deep Analysis

## Executive Summary

Based on deep analysis of the existing codebase (6 services, 150+ Go files, platform-lib with 30+ packages), this document provides a comprehensive redesign addressing critical gaps in **multi-tenancy enforcement**, **security posture**, **observability**, **performance**, and **operational excellence**.

---

## 1. Current State Analysis (Critical Findings)

### 1.1 Architecture Overview
```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         CURRENT ARCHITECTURE (GAPS HIGHLIGHTED)             │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐             │
│  │ Gateway  │───▶│ Identity │    │ Commerce │    │  Admin   │             │
│  │ (Fiber)  │    │ (Fiber)  │    │ (Fiber)  │    │ (Fiber)  │             │
│  └──────────┘    └──────────┘    └──────────┘    └──────────┘             │
│       │              │              │              │                        │
│       └──────────────┼──────────────┼──────────────┘                        │
│                      ▼                                                      │
│            ┌─────────────────────┐                                        │
│            │    platform-lib     │                                        │
│            │  (30+ packages)     │                                        │
│            └─────────────────────┘                                        │
│                      │                                                      │
│       ┌──────────────┼──────────────┐                                     │
│       ▼              ▼              ▼                                     │
│  ┌─────────┐   ┌─────────┐   ┌─────────┐                                 │
│  │PostgreSQL│   │  Redis  │   │  Kafka  │                                 │
│  │(raw SQL) │   │(cache)  │   │(events) │                                 │
│  └─────────┘   └─────────┘   └─────────┘                                 │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 Critical Security Gaps

| Gap | Current State | Risk Level | Impact |
|-----|---------------|------------|--------|
| **No DB-level tenant isolation** | TenantID in models only, no RLS | 🔴 CRITICAL | Cross-tenant data leakage |
| **HS256 JWT in Identity** | Symmetric keys, no rotation | 🔴 CRITICAL | Token forgery, key compromise |
| **No mTLS between services** | Plain HTTP/gRPC | 🟠 HIGH | MITM, service spoofing |
| **Secrets in config files** | Viper reads from YAML/env | 🟠 HIGH | Secret leakage in logs/git |
| **No request signing** | No payload integrity | 🟡 MEDIUM | Request tampering |
| **Weak password policy** | Min 8 chars only | 🟡 MEDIUM | Credential stuffing |
| **No API versioning** | Breaking changes risk | 🟡 MEDIUM | Client breakage |

### 1.3 Performance & Scalability Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **Raw SQL everywhere** | 1000+ hand-written queries | N+1 queries, injection risk, maintenance burden |
| **No connection pool tuning** | Default pgxpool settings | Connection exhaustion under load |
| **No query caching** | Direct DB hits for reads | High latency, DB overload |
| **No prepared statement caching** | Ad-hoc queries | Parse/planning overhead |
| **Blocking I/O in handlers** | Fiber handlers do DB calls | Thread starvation at scale |
| **No worker pools** | Goroutines spawned ad-hoc | Memory leaks, uncontrolled concurrency |
| **No Redis pipeline/batching** | Individual Redis calls | RTT amplification |

### 1.4 Observability Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **No distributed tracing in business logic** | Only HTTP middleware | Blind spots in service calls |
| **Unstructured logging** | zerolog without context | Debugging nightmare |
| **No tenant/user correlation in logs** | Missing tenant_id, user_id | Cannot trace multi-tenant issues |
| **Custom metrics only** | Prometheus but no standards | Inconsistent dashboards |
| **No SLO/SLI definitions** | No error budgets | No reliability targets |

### 1.5 Data Integrity Gaps

| Gap | Current State | Impact |
|-----|---------------|--------|
| **No optimistic locking on all entities** | Only Order has version | Lost updates |
| **No foreign key enforcement** | Some missing FKs | Orphaned records |
| **No audit trail on all tables** | Only order_timeline_events | Compliance gaps |
| **Soft delete inconsistent** | deleted_at on some tables | Query leaks |
| **No CDC for analytics** | Batch jobs only | Stale analytics |

---

## 2. Target Architecture (Hardened)

### 2.1 Zero-Trust Network Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                    ZERO-TRUST ARCHITECTURE (TARGET)                         │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌──────────────┐     mTLS      ┌──────────────┐     mTLS      ┌────────┐ │
│  │   Client     │◀─────────────▶│  API Gateway │◀─────────────▶│ Auth   │ │
│  │  (SPA/Mobile)│   (Envoy/     │  (Envoy/     │   (gRPC/      │ Service│ │
│  │              │    Istio)     │   gRPC-GW)   │    REST)      │        │ │
│  └──────────────┘               └──────┬───────┘               └────────┘ │
│                                        │                                    │
│              ┌─────────────────────────┼─────────────────────────┐        │
│              ▼                         ▼                         ▼        │
│       ┌─────────────┐          ┌─────────────┐          ┌─────────────┐  │
│       │  Catalog    │          │ Commerce    │          │   Admin     │  │
│       │  Service    │          │  Service    │          │  Service    │  │
│       │  (gRPC)     │          │  (gRPC)     │          │  (gRPC)     │  │
│       └──────┬──────┘          └──────┬──────┘          └──────┬──────┘  │
│              │                        │                        │          │
│              └────────────────────────┼────────────────────────┘          │
│                                       ▼                                   │
│                        ┌─────────────────────────┐                        │
│                        │    Service Mesh (Istio) │                        │
│                        │  - mTLS everywhere      │                        │
│                        │  - AuthZ (OPA)          │                        │
│                        │  - Rate limiting        │                        │
│                        │  - Circuit breaking     │                        │
│                        └───────────┬─────────────┘                        │
│                                    │                                      │
│         ┌──────────────────────────┼──────────────────────────┐          │
│         ▼                          ▼                          ▼          │
│  ┌─────────────┐           ┌─────────────┐           ┌─────────────┐   │
│  │ PostgreSQL  │           │    Redis    │           │    Kafka    │   │
│  │  (Primary)  │           │  (Cluster)  │           │  (Cluster)  │   │
│  │  - RLS      │           │  - Sentinel │           │  - KRaft    │   │
│  │  - Partitions│          │  - Cluster  │           │  - Tiered   │   │
│  │  - pgBouncer│           │  - Modules  │           │  - Storage  │   │
│  └─────────────┘           └─────────────┘           └─────────────┘   │
│         │                          │                          │          │
│         ▼                          ▼                          ▼          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                    MAXWELL CDC → KAFKA → CONSUMERS              │    │
│  │  - Real-time analytics sync                                     │    │
│  │  - Search index updates (Elasticsearch/Typesense)               │    │
│  │  - Cache invalidation events                                    │    │
│  │  - Audit log streaming                                          │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 3. Enhanced Multi-Tenancy Implementation

### 3.1 Database-Level Enforcement (RLS)

```sql
-- migrations/001_rls_policies.sql
-- Enable RLS on ALL tenant-scoped tables
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE restaurants ENABLE ROW LEVEL SECURITY;
ALTER TABLE menus ENABLE ROW LEVEL SECURITY;
ALTER TABLE menu_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE deliveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE coupons ENABLE ROW LEVEL SECURITY;
ALTER TABLE gift_cards ENABLE ROW LEVEL SECURITY;
ALTER TABLE subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE wallets ENABLE ROW LEVEL SECURITY;
ALTER TABLE wallet_transactions ENABLE ROW LEVEL SECURITY;
-- ... all 47 tenant-scoped tables

-- Create SECURITY DEFINER function for tenant context
CREATE OR REPLACE FUNCTION current_tenant_id() RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER AS $$
  SELECT current_setting('app.current_tenant', true)::uuid
$$;

-- RLS Policies - Tenant Isolation
CREATE POLICY tenant_isolation ON tenants
  USING (id = current_tenant_id());

CREATE POLICY tenant_isolation ON users
  USING (tenant_id = current_tenant_id());

CREATE POLICY tenant_isolation ON orders
  USING (tenant_id = current_tenant_id());

-- Cross-tenant access for platform admins (bypass RLS)
CREATE POLICY platform_admin_access ON tenants
  USING (current_setting('app.is_platform_admin', true)::boolean = true);

-- Indexes for RLS performance
CREATE INDEX CONCURRENTLY idx_orders_tenant_id ON orders(tenant_id);
CREATE INDEX CONCURRENTLY idx_users_tenant_id ON users(tenant_id);
CREATE INDEX CONCURRENTLY idx_restaurants_tenant_id ON restaurants(tenant_id);
-- ... composite indexes for common query patterns
```

### 3.2 GORM Multi-Tenant Plugin (Enhanced)

```go
// platform/pkg/database/gormx/plugin/tenant.go
package plugin

import (
    "context"
    "errors"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
    "gorm.io/gorm/schema"
)

var (
    ErrTenantIDImmutable = errors.New("tenant_id is immutable")
    ErrNoTenantContext   = errors.New("tenant context required")
)

type tenantContextKey string
const TenantContextKey tenantContextKey = "app.current_tenant"

type TenantPlugin struct {
    // Tables that don't require tenant isolation (platform tables)
    ExemptTables map[string]bool
}

func NewTenantPlugin(exemptTables ...string) *TenantPlugin {
    exempt := make(map[string]bool)
    for _, t := range exemptTables {
        exempt[t] = true
    }
    return &TenantPlugin{ExemptTables: exempt}
}

func (p *TenantPlugin) Name() string { return "tenant" }

func (p *TenantPlugin) Initialize(db *gorm.DB) error {
    // Register callbacks with priority to run FIRST
    cb := db.Callback()
    
    // Query callbacks - add tenant filter
    cb.Query().Before("gorm:query").Register("tenant:before_query", p.addTenantFilter)
    cb.Row().Before("gorm:row").Register("tenant:before_row", p.addTenantFilter)
    cb.Raw().Before("gorm:raw").Register("tenant:before_raw", p.addTenantFilter)
    
    // Create callbacks - auto-set tenant_id
    cb.Create().Before("gorm:create").Register("tenant:before_create", p.setTenantOnCreate)
    
    // Update callbacks - prevent tenant_id changes
    cb.Update().Before("gorm:update").Register("tenant:before_update", p.preventTenantChange)
    
    // Delete callbacks - add tenant filter
    cb.Delete().Before("gorm:delete").Register("tenant:before_delete", p.addTenantFilter)
    
    return nil
}

func (p *TenantPlugin) addTenantFilter(db *gorm.DB) {
    // Skip for exempt tables (platform tables like tenants, roles, permissions)
    if p.ExemptTables[db.Statement.Table] {
        return
    }
    
    // Skip if already has tenant_id condition (e.g., explicit queries)
    if p.hasTenantCondition(db.Statement) {
        return
    }
    
    tenantID := GetTenantID(db.Statement.Context)
    if tenantID == uuid.Nil {
        // In development, allow; in production, enforce
        if isProduction() {
            db.Statement.AddError(ErrNoTenantContext)
        }
        return
    }
    
    // Check if model has TenantID field
    if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
        db.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
            clause.Eq{Column: clause.Column{Name: "tenant_id"}, Value: tenantID},
        }})
    }
}

func (p *TenantPlugin) setTenantOnCreate(db *gorm.DB) {
    tenantID := GetTenantID(db.Statement.Context)
    if tenantID == uuid.Nil {
        return // Will fail at DB level if NOT NULL
    }
    
    if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
        // Only set if zero value
        if val, _ := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue); isZero(val) {
            _ = field.Set(db.Statement.Context, db.Statement.ReflectValue, tenantID)
        }
    }
}

func (p *TenantPlugin) preventTenantChange(db *gorm.DB) {
    p.addTenantFilter(db)
    
    if db.Statement.Changed("TenantID") {
        db.Statement.AddError(ErrTenantIDImmutable)
    }
}

func (p *TenantPlugin) hasTenantCondition(stmt *gorm.Statement) bool {
    for _, clause := range stmt.Clauses {
        if where, ok := clause.Expression.(clause.Where); ok {
            for _, expr := range where.Exprs {
                if eq, ok := expr.(clause.Eq); ok {
                    if eq.Column.Name == "tenant_id" {
                        return true
                    }
                }
            }
        }
    }
    return false
}

// Context helpers
func GetTenantID(ctx context.Context) uuid.UUID {
    if ctx == nil {
        return uuid.Nil
    }
    if val := ctx.Value(TenantContextKey); val != nil {
        if tid, ok := val.(uuid.UUID); ok {
            return tid
        }
    }
    return uuid.Nil
}

func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
    return context.WithValue(ctx, TenantContextKey, tenantID)
}

func WithPlatformAdmin(ctx context.Context) context.Context {
    return context.WithValue(ctx, "app.is_platform_admin", true)
}

func isProduction() bool {
    // Check env
    return os.Getenv("ENV") == "production"
}

func isZero(v interface{}) bool {
    if v == nil {
        return true
    }
    switch val := v.(type) {
    case uuid.UUID:
        return val == uuid.Nil
    case string:
        return val == ""
    case int64:
        return val == 0
    }
    return false
}
```

### 3.3 gRPC Tenant Interceptor (Enhanced)

```go
// platform/pkg/grpc/interceptor/tenant.go
package interceptor

import (
    "context"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
    "github.com/google/uuid"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
)

const (
    TenantHeader     = "x-tenant-id"
    TenantContextKey = "tenant_context"
)

type TenantContext struct {
    TenantID     uuid.UUID
    IsPlatformAdmin bool
    UserID       uuid.UUID
    Roles        []string
}

func TenantUnaryInterceptor() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        tc, err := extractTenantContext(ctx)
        if err != nil {
            return nil, err
        }
        
        // Propagate to context for GORM plugin
        ctx = plugin.WithTenantID(ctx, tc.TenantID)
        if tc.IsPlatformAdmin {
            ctx = plugin.WithPlatformAdmin(ctx)
        }
        
        // Store full context for business logic
        ctx = context.WithValue(ctx, TenantContextKey, tc)
        
        return handler(ctx, req)
    }
}

func TenantStreamInterceptor() grpc.StreamServerInterceptor {
    return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
        ctx := ss.Context()
        tc, err := extractTenantContext(ctx)
        if err != nil {
            return err
        }
        
        ctx = plugin.WithTenantID(ctx, tc.TenantID)
        if tc.IsPlatformAdmin {
            ctx = plugin.WithPlatformAdmin(ctx)
        }
        ctx = context.WithValue(ctx, TenantContextKey, tc)
        
        wrapped := &wrappedStream{ServerStream: ss, ctx: ctx}
        return handler(srv, wrapped)
    }
}

func extractTenantContext(ctx context.Context) (*TenantContext, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return nil, status.Error(codes.Unauthenticated, "missing metadata")
    }
    
    tc := &TenantContext{}
    
    // Extract tenant ID
    tenantIDs := md.Get(TenantHeader)
    if len(tenantIDs) == 0 {
        // Try from JWT claims (set by auth interceptor)
        if claims := getClaimsFromContext(ctx); claims != nil {
            if claims.TenantID != uuid.Nil {
                tc.TenantID = claims.TenantID
                tc.UserID = claims.UserID
                tc.Roles = claims.Roles
            }
        }
    } else {
        tid, err := uuid.Parse(tenantIDs[0])
        if err != nil {
            return nil, status.Error(codes.InvalidArgument, "invalid tenant ID")
        }
        tc.TenantID = tid
    }
    
    // Check platform admin
    if admins := md.Get("x-platform-admin"); len(admins) > 0 && admins[0] == "true" {
        tc.IsPlatformAdmin = true
    }
    
    if tc.TenantID == uuid.Nil && !tc.IsPlatformAdmin {
        return nil, status.Error(codes.Unauthenticated, "tenant context required")
    }
    
    return tc, nil
}

func GetTenantContext(ctx context.Context) (*TenantContext, bool) {
    tc, ok := ctx.Value(TenantContextKey).(*TenantContext)
    return tc, ok
}

// Client-side interceptor for outgoing calls
func TenantClientInterceptor() grpc.UnaryClientInterceptor {
    return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
        tc, ok := GetTenantContext(ctx)
        if !ok {
            return invoker(ctx, method, req, reply, cc, opts...)
        }
        
        md := metadata.Pairs()
        if tc.TenantID != uuid.Nil {
            md = md.Append(TenantHeader, tc.TenantID.String())
        }
        if tc.IsPlatformAdmin {
            md = md.Append("x-platform-admin", "true")
        }
        
        ctx = metadata.NewOutgoingContext(ctx, md)
        return invoker(ctx, method, req, reply, cc, opts...)
    }
}

type wrappedStream struct {
    grpc.ServerStream
    ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
    return w.ctx
}
```

---

## 4. Security Hardening

### 4.1 JWT Security (RS256 + JWKS)

```go
// platform/pkg/auth/jwt/jwks.go
package jwt

import (
    "context"
    "crypto/rsa"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/oauth2/jws"
)

type JWKSManager struct {
    jwksURL    string
    client     *http.Client
    cache      map[string]*rsa.PublicKey
    cacheMux   sync.RWMutex
    keyID      string
    issuer     string
    audience   string
    refreshInterval time.Duration
}

func NewJWKSManager(jwksURL, issuer, audience string) *JWKSManager {
    return &JWKSManager{
        jwksURL:   jwksURL,
        client:    &http.Client{Timeout: 5 * time.Second},
        cache:     make(map[string]*rsa.PublicKey),
        issuer:    issuer,
        audience:  audience,
        refreshInterval: 1 * time.Hour,
    }
}

func (m *JWKSManager) Start(ctx context.Context) error {
    if err := m.refreshKeys(ctx); err != nil {
        return err
    }
    
    go func() {
        ticker := time.NewTicker(m.refreshInterval)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                _ = m.refreshKeys(ctx)
            }
        }
    }()
    return nil
}

func (m *JWKSManager) refreshKeys(ctx context.Context) error {
    req, _ := http.NewRequestWithContext(ctx, "GET", m.jwksURL, nil)
    resp, err := m.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    var jwks struct {
        Keys []json.RawMessage `json:"keys"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
        return err
    }
    
    newCache := make(map[string]*rsa.PublicKey)
    for _, keyData := range jwks.Keys {
        var key struct {
            Kty string `json:"kty"`
            Kid string `json:"kid"`
            N   string `json:"n"`
            E   string `json:"e"`
        }
        if err := json.Unmarshal(keyData, &key); err != nil {
            continue
        }
        if key.Kty != "RSA" {
            continue
        }
        
        pubKey, err := jws.DecodePublicKey(keyData)
        if err != nil {
            continue
        }
        newCache[key.Kid] = pubKey.(*rsa.PublicKey)
    }
    
    m.cacheMux.Lock()
    m.cache = newCache
    m.cacheMux.Unlock()
    return nil
}

func (m *JWKSManager) GetPublicKey(kid string) (*rsa.PublicKey, error) {
    m.cacheMux.RLock()
    key, ok := m.cache[kid]
    m.cacheMux.RUnlock()
    
    if ok {
        return key, nil
    }
    
    // Force refresh and retry
    if err := m.refreshKeys(context.Background()); err != nil {
        return nil, err
    }
    
    m.cacheMux.RLock()
    key, ok = m.cache[kid]
    m.cacheMux.RUnlock()
    
    if !ok {
        return nil, fmt.Errorf("key not found: %s", kid)
    }
    return key, nil
}

func (m *JWKSManager) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        
        kid, ok := token.Header["kid"].(string)
        if !ok {
            return nil, fmt.Errorf("missing kid header")
        }
        
        return m.GetPublicKey(kid)
    }, jwt.WithValidMethods([]string{"RS256", "RS384", "RS512"}))
    
    if err != nil {
        return nil, err
    }
    
    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token")
    }
    
    // Validate standard claims
    if claims.Issuer != m.issuer {
        return nil, fmt.Errorf("invalid issuer")
    }
    if !claims.Audience.Contains(m.audience) {
        return nil, fmt.Errorf("invalid audience")
    }
    
    return claims, nil
}
```

### 4.2 Secret Management (Vault Integration)

```go
// platform/pkg/secrets/vault.go
package secrets

import (
    "context"
    "fmt"
    "time"
    "github.com/hashicorp/vault/api"
    "github.com/hashicorp/vault/api/auth/approle"
)

type VaultClient struct {
    client     *api.Client
    mountPath  string
    cache      map[string]*cachedSecret
    cacheMux   sync.RWMutex
    ttl        time.Duration
}

type cachedSecret struct {
    value     string
    expiresAt time.Time
}

func NewVaultClient(addr, roleID, secretID, mountPath string) (*VaultClient, error) {
    config := api.DefaultConfig()
    config.Address = addr
    
    client, err := api.NewClient(config)
    if err != nil {
        return nil, err
    }
    
    // AppRole auth
    appRoleAuth, err := approle.NewAppRoleAuth(roleID, &approle.SecretID{FromString: secretID})
    if err != nil {
        return nil, err
    }
    
    authInfo, err := client.Auth().Login(context.Background(), appRoleAuth)
    if err != nil {
        return nil, err
    }
    client.SetToken(authInfo.Auth.ClientToken)
    
    vc := &VaultClient{
        client:    client,
        mountPath: mountPath,
        cache:     make(map[string]*cachedSecret),
        ttl:       5 * time.Minute,
    }
    
    // Auto-renew token
    go vc.renewToken(context.Background())
    
    return vc, nil
}

func (v *VaultClient) GetSecret(ctx context.Context, path string) (string, error) {
    // Check cache
    v.cacheMux.RLock()
    if cached, ok := v.cache[path]; ok && time.Now().Before(cached.expiresAt) {
        v.cacheMux.RUnlock()
        return cached.value, nil
    }
    v.cacheMux.RUnlock()
    
    // Fetch from Vault
    secret, err := v.client.KVv2(v.mountPath).Get(ctx, path)
    if err != nil {
        return "", err
    }
    
    value, ok := secret.Data["value"].(string)
    if !ok {
        return "", fmt.Errorf("secret not found or invalid format")
    }
    
    // Cache
    v.cacheMux.Lock()
    v.cache[path] = &cachedSecret{
        value:     value,
        expiresAt: time.Now().Add(v.ttl),
    }
    v.cacheMux.Unlock()
    
    return value, nil
}

func (v *VaultClient) GetSecretMap(ctx context.Context, path string) (map[string]string, error) {
    secret, err := v.client.KVv2(v.mountPath).Get(ctx, path)
    if err != nil {
        return nil, err
    }
    
    result := make(map[string]string)
    for k, v := range secret.Data {
        if str, ok := v.(string); ok {
            result[k] = str
        }
    }
    return result, nil
}

// Database credentials rotation
func (v *VaultClient) GetDatabaseCredentials(ctx context.Context, role string) (username, password string, err error) {
    creds, err := v.client.Logical().ReadWithContext(ctx, fmt.Sprintf("database/creds/%s", role))
    if err != nil {
        return "", "", err
    }
    return creds.Data["username"].(string), creds.Data["password"].(string), nil
}
```

### 4.3 Request Signing & Integrity

```go
// platform/pkg/security/signing.go
package security

import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/base64"
    "fmt"
    "net/http"
    "sort"
    "strings"
    "time"
)

const (
    SignatureHeader = "X-Signature"
    TimestampHeader = "X-Timestamp"
    NonceHeader     = "X-Nonce"
    MaxClockSkew    = 5 * time.Minute
)

type Signer struct {
    secret []byte
}

func NewSigner(secret string) *Signer {
    return &Signer{secret: []byte(secret)}
}

func (s *Signer) SignRequest(req *http.Request, body []byte) error {
    timestamp := time.Now().Unix()
    nonce := generateNonce()
    
    // Create canonical string
    canonical := s.canonicalize(req, body, timestamp, nonce)
    
    // Sign
    mac := hmac.New(sha256.New, s.secret)
    mac.Write([]byte(canonical))
    signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
    
    // Add headers
    req.Header.Set(SignatureHeader, signature)
    req.Header.Set(TimestampHeader, fmt.Sprintf("%d", timestamp))
    req.Header.Set(NonceHeader, nonce)
    
    return nil
}

func (s *Signer) VerifyRequest(req *http.Request, body []byte) error {
    signature := req.Header.Get(SignatureHeader)
    timestampStr := req.Header.Get(TimestampHeader)
    nonce := req.Header.Get(NonceHeader)
    
    if signature == "" || timestampStr == "" || nonce == "" {
        return fmt.Errorf("missing signature headers")
    }
    
    // Check timestamp
    timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
    if err != nil {
        return fmt.Errorf("invalid timestamp")
    }
    if time.Now().Unix()-timestamp > int64(MaxClockSkew.Seconds()) {
        return fmt.Errorf("request timestamp too old")
    }
    
    // Check nonce replay (use Redis set with TTL)
    if !checkAndStoreNonce(nonce, MaxClockSkew) {
        return fmt.Errorf("nonce replay detected")
    }
    
    // Verify signature
    canonical := s.canonicalize(req, body, timestamp, nonce)
    mac := hmac.New(sha256.New, s.secret)
    mac.Write([]byte(canonical))
    expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
    
    if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
        return fmt.Errorf("invalid signature")
    }
    
    return nil
}

func (s *Signer) canonicalize(req *http.Request, body []byte, timestamp int64, nonce string) string {
    var parts []string
    parts = append(parts, req.Method)
    parts = append(parts, req.URL.Path)
    
    // Sort query params
    queryParams := req.URL.Query()
    keys := make([]string, 0, len(queryParams))
    for k := range queryParams {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    for _, k := range keys {
        parts = append(parts, k+"="+queryParams.Get(k))
    }
    
    // Body hash
    bodyHash := sha256.Sum256(body)
    parts = append(parts, base64.StdEncoding.EncodeToString(bodyHash[:]))
    
    parts = append(parts, fmt.Sprintf("%d", timestamp))
    parts = append(parts, nonce)
    
    return strings.Join(parts, "\n")
}

func checkAndStoreNonce(nonce string, ttl time.Duration) bool {
    // Use Redis SET NX with TTL
    // Return true if stored (new), false if exists (replay)
    return redisClient.SetNX(context.Background(), "nonce:"+nonce, "1", ttl).Val()
}
```

---

## 5. Performance Optimizations

### 5.1 Database Connection Pooling (Optimized)

```go
// platform/pkg/database/pool.go
package database

import (
    "context"
    "fmt"
    "runtime"
    "time"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jackc/pgx/v5/tracelog"
    "go.uber.org/zap"
)

type PoolConfig struct {
    Host            string
    Port            int
    User            string
    Password        string
    Database        string
    SSLMode         string
    MaxConns        int32
    MinConns        int32
    MaxConnLifetime time.Duration
    MaxConnIdleTime time.Duration
    HealthCheckPeriod time.Duration
    // Prepared statement cache
    PrepareThreshold uint32
    // Connection lifecycle hooks
    BeforeAcquire func(context.Context, *pgxpool.Conn) bool
    AfterRelease  func(*pgxpool.Conn) bool
    // Tracing
    Tracer       tracelog.Tracer
    LogLevel     tracelog.LogLevel
}

func NewOptimizedPool(ctx context.Context, cfg *PoolConfig) (*pgxpool.Pool, error) {
    dsn := buildDSN(cfg)
    
    poolConfig, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return nil, fmt.Errorf("parse config: %w", err)
    }
    
    // Calculate optimal pool size
    // Rule: max_conns = (cpu_cores * 4) + effective_spindle_count
    // For SSD: effective_spindle_count = cpu_cores
    numCPU := runtime.NumCPU()
    optimalMax := int32(numCPU * 8)
    if cfg.MaxConns > 0 && cfg.MaxConns < optimalMax {
        optimalMax = cfg.MaxConns
    }
    
    poolConfig.MaxConns = optimalMax
    poolConfig.MinConns = optimalMax / 4 // 25% warm connections
    poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
    if poolConfig.MaxConnLifetime == 0 {
        poolConfig.MaxConnLifetime = 30 * time.Minute
    }
    poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
    if poolConfig.MaxConnIdleTime == 0 {
        poolConfig.MaxConnIdleTime = 5 * time.Minute
    }
    poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod
    if poolConfig.HealthCheckPeriod == 0 {
        poolConfig.HealthCheckPeriod = 1 * time.Minute
    }
    
    // Prepared statement cache
    poolConfig.ConnConfig.DefaultQueryExecMode = pgxpool.QueryExecModeCacheDescribe
    if cfg.PrepareThreshold > 0 {
        poolConfig.ConnConfig.DefaultQueryExecMode = pgxpool.QueryExecModeCacheStatement
    }
    
    // Lifecycle hooks
    if cfg.BeforeAcquire != nil {
        poolConfig.BeforeAcquire = cfg.BeforeAcquire
    }
    if cfg.AfterRelease != nil {
        poolConfig.AfterRelease = cfg.AfterRelease
    }
    
    // Tracing
    if cfg.Tracer != nil {
        poolConfig.ConnConfig.Tracer = cfg.Tracer
    }
    
    pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
    if err != nil {
        return nil, fmt.Errorf("create pool: %w", err)
    }
    
    // Warm up pool
    for i := int32(0); i < poolConfig.MinConns; i++ {
        conn, err := pool.Acquire(ctx)
        if err != nil {
            zap.L().Warn("failed to warm connection", zap.Error(err))
            break
        }
        conn.Release()
    }
    
    // Start metrics collector
    go collectPoolMetrics(pool)
    
    return pool, nil
}

func collectPoolMetrics(pool *pgxpool.Pool) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        stats := pool.Stat()
        PoolAcquiredConns.Set(float64(stats.AcquiredConns()))
        PoolIdleConns.Set(float64(stats.IdleConns()))
        PoolTotalConns.Set(float64(stats.TotalConns()))
        PoolMaxConns.Set(float64(stats.MaxConns()))
        PoolEmptyAcquireCount.Add(float64(stats.EmptyAcquireCount()))
        PoolCanceledAcquireCount.Add(float64(stats.CanceledAcquireCount()))
        PoolAcquireDuration.Observe(stats.AcquireDuration().Seconds())
    }
}

// Metrics
var (
    PoolAcquiredConns = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "pgx_pool_acquired_connections",
        Help: "Number of acquired connections",
    })
    PoolIdleConns = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "pgx_pool_idle_connections",
        Help: "Number of idle connections",
    })
    PoolTotalConns = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "pgx_pool_total_connections",
        Help: "Total connections in pool",
    })
    PoolMaxConns = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "pgx_pool_max_connections",
        Help: "Max connections in pool",
    })
    PoolEmptyAcquireCount = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "pgx_pool_empty_acquire_total",
        Help: "Total empty acquire count",
    })
    PoolCanceledAcquireCount = prometheus.NewCounter(prometheus.CounterOpts{
        Name: "pgx_pool_canceled_acquire_total",
        Help: "Total canceled acquire count",
    })
    PoolAcquireDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name:    "pgx_pool_acquire_duration_seconds",
        Help:    "Connection acquire duration",
        Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
    })
)
```

### 5.2 Redis Sorted Set Metering (Production-Ready)

```go
// platform/pkg/metering/redis_metering.go
package metering

import (
    "context"
    "fmt"
    "strconv"
    "time"
    "github.com/redis/go-redis/v9"
    "github.com/google/uuid"
)

type RollingWindowMetering struct {
    client     *redis.Client
    keyPrefix  string
    luaScripts map[string]*redis.Script
}

func NewRollingWindowMetering(client *redis.Client) *RollingWindowMetering {
    m := &RollingWindowMetering{
        client:    client,
        keyPrefix: "metering:",
        luaScripts: make(map[string]*redis.Script),
    }
    m.registerScripts()
    return m
}

func (m *RollingWindowMetering) registerScripts() {
    // Atomic increment with expiry
    m.luaScripts["increment"] = redis.NewScript(`
        local key = KEYS[1]
        local now = tonumber(ARGV[1])
        local window = tonumber(ARGV[2])
        local count = tonumber(ARGV[3])
        local windowStart = now - window
        
        -- Remove expired entries
        redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
        
        -- Add current count with timestamp as score
        redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
        
        -- Set expiry on key (window + buffer)
        redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
        
        -- Return current total
        local entries = redis.call('ZRANGE', key, 0, -1)
        local total = 0
        for _, entry in ipairs(entries) do
            local c = tonumber(string.match(entry, '^(%d+)'))
            if c then total = total + c end
        end
        return total
    `)
    
    // Atomic quota check + increment
    m.luaScripts["check_and_increment"] = redis.NewScript(`
        local key = KEYS[1]
        local now = tonumber(ARGV[1])
        local window = tonumber(ARGV[2])
        local count = tonumber(ARGV[3])
        local limit = tonumber(ARGV[4])
        local windowStart = now - window
        
        redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
        
        local entries = redis.call('ZRANGE', key, 0, -1)
        local total = 0
        for _, entry in ipairs(entries) do
            local c = tonumber(string.match(entry, '^(%d+)'))
            if c then total = total + c end
        end
        
        if total + count > limit then
            return {0, total} -- denied, current usage
        end
        
        redis.call('ZADD', key, now, tostring(count) .. ':' .. now)
        redis.call('EXPIRE', key, math.ceil(window / 1000) + 60)
        
        return {1, total + count} -- allowed, new usage
    `)
    
    // Get usage series for charts
    m.luaScripts["get_series"] = redis.NewScript(`
        local key = KEYS[1]
        local now = tonumber(ARGV[1])
        local window = tonumber(ARGV[2])
        local buckets = tonumber(ARGV[3])
        local windowStart = now - window
        local bucketSize = window / buckets
        
        redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
        
        local entries = redis.call('ZRANGE', key, 0, -1)
        local bucketCounts = {}
        for i = 1, buckets do bucketCounts[i] = 0 end
        
        for _, entry in ipairs(entries) do
            local score = redis.call('ZSCORE', key, entry)
            local count = tonumber(string.match(entry, '^(%d+)'))
            local bucketIdx = math.floor((score - windowStart) / bucketSize) + 1
            if bucketIdx >= 1 and bucketIdx <= buckets then
                bucketCounts[bucketIdx] = bucketCounts[bucketIdx] + count
            end
        end
        
        local result = {}
        for i = 1, buckets do
            table.insert(result, windowStart + (i-1)*bucketSize)
            table.insert(result, bucketCounts[i])
        end
        return result
    `)
}

func (m *RollingWindowMetering) Increment(ctx context.Context, tenantID uuid.UUID, metric string, count int64, window time.Duration) (int64, error) {
    key := m.buildKey(tenantID, metric)
    now := time.Now().UnixMilli()
    
    result, err := m.luaScripts["increment"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), count).Int64()
    if err != nil {
        return 0, fmt.Errorf("increment failed: %w", err)
    }
    
    // Emit metric for Prometheus
    TenantMeteringCurrent.WithLabelValues(tenantID.String(), metric).Set(float64(result))
    
    return result, nil
}

func (m *RollingWindowMetering) CheckQuotaAndIncrement(ctx context.Context, tenantID uuid.UUID, metric string, count, limit int64, window time.Duration) (allowed bool, current int64, err error) {
    key := m.buildKey(tenantID, metric)
    now := time.Now().UnixMilli()
    
    result, err := m.luaScripts["check_and_increment"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), count, limit).Slice()
    if err != nil {
        return false, 0, fmt.Errorf("check quota failed: %w", err)
    }
    
    allowed = result[0].(int64) == 1
    current = result[1].(int64)
    
    TenantMeteringCurrent.WithLabelValues(tenantID.String(), metric).Set(float64(current))
    if !allowed {
        TenantQuotaExceededTotal.WithLabelValues(tenantID.String(), metric).Inc()
    }
    
    return allowed, current, nil
}

func (m *RollingWindowMetering) GetUsageSeries(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration, buckets int) ([]BucketUsage, error) {
    key := m.buildKey(tenantID, metric)
    now := time.Now().UnixMilli()
    
    result, err := m.luaScripts["get_series"].Run(ctx, m.client, []string{key}, now, window.Milliseconds(), buckets).Slice()
    if err != nil {
        return nil, fmt.Errorf("get series failed: %w", err)
    }
    
    series := make([]BucketUsage, buckets)
    for i := 0; i < buckets; i++ {
        ts := result[i*2].(int64)
        count := result[i*2+1].(int64)
        series[i] = BucketUsage{Timestamp: ts, Count: count}
    }
    return series, nil
}

func (m *RollingWindowMetering) GetCurrentUsage(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration) (int64, error) {
    key := m.buildKey(tenantID, metric)
    windowStart := time.Now().UnixMilli() - window.Milliseconds()
    
    // Use ZRANGEBYSCORE with Lua for atomicity
    script := redis.NewScript(`
        local key = KEYS[1]
        local windowStart = tonumber(ARGV[1])
        local entries = redis.call('ZRANGEBYSCORE', key, windowStart, '+inf')
        local total = 0
        for _, entry in ipairs(entries) do
            local c = tonumber(string.match(entry, '^(%d+)'))
            if c then total = total + c end
        end
        return total
    `)
    
    return script.Run(ctx, m.client, []string{key}, windowStart).Int64()
}

func (m *RollingWindowMetering) buildKey(tenantID uuid.UUID, metric string) string {
    return m.keyPrefix + tenantID.String() + ":" + metric
}

type BucketUsage struct {
    Timestamp int64 `json:"timestamp"`
    Count     int64 `json:"count"`
}

// Prometheus metrics
var (
    TenantMeteringCurrent = prometheus.NewGaugeVec(prometheus.GaugeOpts{
        Name: "tenant_metering_current",
        Help: "Current tenant usage for metering",
    }, []string{"tenant_id", "metric"})
    
    TenantQuotaExceededTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
        Name: "tenant_quota_exceeded_total",
        Help: "Total quota exceeded events",
    }, []string{"tenant_id", "metric"})
)
```

### 5.3 Worker Pool with Context Propagation

```go
// platform/pkg/worker/pool.go
package worker

import (
    "context"
    "runtime"
    "sync"
    "sync/atomic"
    "time"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
    "github.com/google/uuid"
    "go.uber.org/zap"
)

type Job func(ctx context.Context) error

type WorkerPool struct {
    name        string
    workers     int
    jobQueue    chan Job
    wg          sync.WaitGroup
    stopped     atomic.Bool
    activeJobs  atomic.Int64
    completed   atomic.Int64
    failed      atomic.Int64
    queueDepth  int
    logger      *zap.Logger
}

func NewWorkerPool(name string, workers, queueDepth int) *WorkerPool {
    if workers <= 0 {
        workers = runtime.NumCPU() * 2
    }
    if queueDepth <= 0 {
        queueDepth = workers * 100
    }
    
    return &WorkerPool{
        name:       name,
        workers:    workers,
        jobQueue:   make(chan Job, queueDepth),
        queueDepth: queueDepth,
        logger:     zap.L().Named("worker." + name),
    }
}

func (p *WorkerPool) Start(ctx context.Context) {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker(ctx, i)
    }
    p.logger.Info("worker pool started", zap.Int("workers", p.workers), zap.Int("queue_depth", p.queueDepth))
}

func (p *WorkerPool) worker(ctx context.Context, id int) {
    defer p.wg.Done()
    workerLogger := p.logger.With(zap.Int("worker_id", id))
    
    for {
        select {
        case <-ctx.Done():
            workerLogger.Info("worker stopped")
            return
        case job, ok := <-p.jobQueue:
            if !ok {
                workerLogger.Info("job queue closed")
                return
            }
            
            p.activeJobs.Add(1)
            start := time.Now()
            
            // Recover panics
            func() {
                defer func() {
                    if r := recover(); r != nil {
                        p.failed.Add(1)
                        workerLogger.Error("job panic recovered", zap.Any("panic", r), zap.Stack("stack"))
                    }
                }()
                
                if err := job(ctx); err != nil {
                    p.failed.Add(1)
                    workerLogger.Error("job failed", zap.Error(err), zap.Duration("duration", time.Since(start)))
                } else {
                    p.completed.Add(1)
                    workerLogger.Debug("job completed", zap.Duration("duration", time.Since(start)))
                }
            }()
            
            p.activeJobs.Add(-1)
        }
    }
}

func (p *WorkerPool) Submit(job Job) error {
    if p.stopped.Load() {
        return ErrPoolStopped
    }
    select {
    case p.jobQueue <- job:
        return nil
    default:
        return ErrQueueFull
    }
}

func (p *WorkerPool) SubmitWithTenant(ctx context.Context, tenantID uuid.UUID, job Job) error {
    // Wrap job with tenant context
    wrapped := func(ctx context.Context) error {
        ctx = plugin.WithTenantID(ctx, tenantID)
        return job(ctx)
    }
    return p.Submit(wrapped)
}

func (p *WorkerPool) SubmitWait(ctx context.Context, job Job) error {
    select {
    case <-ctx.Done():
        return ctx.Err()
    case p.jobQueue <- job:
        return nil
    }
}

func (p *WorkerPool) Stop() {
    p.stopped.Store(true)
    close(p.jobQueue)
    p.wg.Wait()
    p.logger.Info("worker pool stopped", 
        zap.Int64("completed", p.completed.Load()),
        zap.Int64("failed", p.failed.Load()))
}

func (p *WorkerPool) Stats() PoolStats {
    return PoolStats{
        Name:         p.name,
        Workers:      p.workers,
        QueueDepth:   p.queueDepth,
        ActiveJobs:   p.activeJobs.Load(),
        Completed:    p.completed.Load(),
        Failed:       p.failed.Load(),
        QueueLength:  len(p.jobQueue),
    }
}

type PoolStats struct {
    Name         string
    Workers      int
    QueueDepth   int
    ActiveJobs   int64
    Completed    int64
    Failed       int64
    QueueLength  int
}
```

---

## 6. gRPC Service Definitions (Complete)

### 6.1 Protobuf Structure

```
api/proto/
├── common/v1/
│   ├── common.proto          # Base types, pagination, errors
│   ├── metadata.proto        # Tenant, request context
│   └── validation.proto      # Custom validation rules
├── auth/v1/
│   ├── auth.proto            # Auth service
│   ├── token.proto           # Token types
│   └── mfa.proto             # MFA types
├── tenant/v1/
│   ├── tenant.proto          # Tenant management
│   ├── onboarding.proto      # Onboarding wizard
│   ├── domain.proto          # Domain verification
│   └── featureflag.proto     # Feature flags per tenant
├── catalog/v1/
│   ├── catalog.proto         # Products, categories
│   ├── search.proto          # Search service
│   └── sync.proto            # CDC sync events
├── commerce/v1/
│   ├── order.proto           # Order management
│   ├── payment.proto         # Payment processing
│   ├── delivery.proto        # Delivery tracking
│   ├── cart.proto            # Shopping cart
│   └── subscription.proto    # Subscriptions
├── admin/v1/
│   ├── admin.proto           # Admin operations
│   ├── analytics.proto       # Analytics queries
│   ├── billing.proto         # Billing & metering
│   └── webhook.proto         # Webhook management
└── notification/v1/
    ├── notification.proto    # Notifications
    ├── email.proto           # Email templates
    └── push.proto            # Push notifications
```

### 6.2 Example: Tenant Service Proto

```protobuf
// api/proto/tenant/v1/tenant.proto
syntax = "proto3";

package bhukkad.tenant.v1;

option go_package = "github.com/bhukkad/api/gen/go/tenant/v1;tenantv1";

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";
import "api/proto/common/v1/common.proto";
import "api/proto/common/v1/metadata.proto";

service TenantService {
  // Tenant lifecycle
  rpc CreateTenant(CreateTenantRequest) returns (Tenant);
  rpc GetTenant(GetTenantRequest) returns (Tenant);
  rpc UpdateTenant(UpdateTenantRequest) returns (Tenant);
  rpc DeleteTenant(DeleteTenantRequest) returns (google.protobuf.Empty);
  rpc ListTenants(ListTenantsRequest) returns (ListTenantsResponse);
  
  // Onboarding wizard
  rpc StartOnboarding(StartOnboardingRequest) returns (OnboardingSession);
  rpc CompleteOnboardingStep(CompleteOnboardingStepRequest) returns (OnboardingSession);
  rpc GetOnboardingStatus(GetOnboardingStatusRequest) returns (OnboardingSession);
  
  // Domain verification
  rpc VerifyDomain(VerifyDomainRequest) returns (DomainVerification);
  rpc GetDomainStatus(GetDomainStatusRequest) returns (DomainVerification);
  rpc RequestDomainVerification(RequestDomainVerificationRequest) returns (DomainVerification);
  
  // Feature flags
  rpc GetFeatureFlags(GetFeatureFlagsRequest) returns (FeatureFlags);
  rpc UpdateFeatureFlags(UpdateFeatureFlagsRequest) returns (FeatureFlags);
  rpc GetFeatureFlag(GetFeatureFlagRequest) returns (FeatureFlag);
  rpc SetFeatureFlagOverride(SetFeatureFlagOverrideRequest) returns (FeatureFlag);
  
  // Metering & Quotas
  rpc GetUsage(GetUsageRequest) returns (UsageResponse);
  rpc GetQuota(GetQuotaRequest) returns (QuotaResponse);
  rpc SetQuota(SetQuotaRequest) returns (QuotaResponse);
}

// Messages
message Tenant {
  string id = 1;
  string name = 2;
  string slug = 3;
  string domain = 4;
  string status = 5; // PENDING, ACTIVE, SUSPENDED, DELETED
  map<string, string> settings = 6;
  map<string, string> feature_flags = 7;
  google.protobuf.Timestamp trial_ends_at = 8;
  string subscription_id = 9;
  string owner_id = 10;
  google.protobuf.Timestamp created_at = 11;
  google.protobuf.Timestamp updated_at = 12;
}

message CreateTenantRequest {
  string name = 1;
  string slug = 2;
  string domain = 3;
  string owner_id = 4;
  map<string, string> initial_settings = 5;
}

message OnboardingSession {
  string session_id = 1;
  string tenant_id = 2;
  int32 current_step = 3;
  int32 total_steps = 4;
  repeated OnboardingStep steps = 5;
  google.protobuf.Timestamp started_at = 6;
  google.protobuf.Timestamp completed_at = 7;
}

message OnboardingStep {
  int32 step_number = 1;
  string name = 2;
  string description = 3;
  bool required = 4;
  bool completed = 5;
  map<string, string> data = 6;
}

message DomainVerification {
  string domain = 1;
  string status = 2; // PENDING, VERIFIED, FAILED
  string verification_method = 3; // DNS_TXT, DNS_CNAME, HTTP
  string verification_token = 4;
  google.protobuf.Timestamp verified_at = 5;
  google.protobuf.Timestamp expires_at = 6;
}

message FeatureFlags {
  map<string, FeatureFlag> flags = 1;
}

message FeatureFlag {
  string key = 1;
  string name = 2;
  string description = 3;
  bool default_value = 4;
  bool overridden = 5;
  bool value = 6;
  map<string, string> targeting_rules = 7;
}

message UsageRequest {
  string tenant_id = 1;
  repeated string metrics = 2;
  google.protobuf.Timestamp window_start = 3;
  google.protobuf.Timestamp window_end = 4;
  int32 buckets = 5;
}

message UsageResponse {
  map<string, UsageMetric> metrics = 1;
}

message UsageMetric {
  string metric = 1;
  int64 current = 2;
  int64 limit = 3;
  double utilization = 4;
  repeated BucketUsage series = 5;
}

message BucketUsage {
  int64 timestamp = 1;
  int64 count = 2;
}
```

---

## 7. Comprehensive Testing Strategy

### 7.1 Test Pyramid Structure

```
services/{service}/test/
├── unit/                           # Fast, isolated, no external deps
│   ├── service/
│   │   ├── auth_service_test.go
│   │   ├── order_service_test.go
│   │   └── tenant_service_test.go
│   ├── repository/
│   │   ├── user_repository_test.go
│   │   └── order_repository_test.go
│   ├── handler/
│   │   └── grpc_handler_test.go
│   └── domain/
│       ├── entity_test.go
│       └── value_object_test.go
├── integration/                    # With real dependencies (testcontainers)
│   ├── database_test.go
│   ├── grpc_test.go
│   ├── http_test.go
│   ├── kafka_test.go
│   ├── redis_test.go
│   ├── multitenant_test.go        # Cross-tenant isolation
│   └── migration_test.go
├── contract/                       # Pact/Protobuf contract tests
│   ├── consumer_pact_test.go
│   └── provider_verification_test.go
├── e2e/                            # Full system tests
│   ├── order_flow_test.go
│   ├── tenant_onboarding_test.go
│   └── billing_cycle_test.go
├── performance/                    # Load/stress tests
│   ├── k6_scenarios.js
│   └── benchmarks_test.go
└── chaos/                          # Chaos engineering
    ├── db_failure_test.go
    ├── network_partition_test.go
    └── dependency_failure_test.go
```

### 7.2 Cross-Tenant Isolation Test (Critical)

```go
// services/identity/test/integration/multitenant_test.go
package integration

import (
    "context"
    "testing"
    "github.com/bhukkad/identity/internal/domain/entity"
    "github.com/bhukkad/identity/internal/domain/repository"
    "github.com/bhukkad/platform/pkg/database/gormx/plugin"
    "github.com/google/uuid"
    "github.com/stretchr/testify/require"
    "gorm.io/gorm"
)

func TestCrossTenantIsolation(t *testing.T) {
    db, cleanup := SetupTestDB(t)
    defer cleanup()
    
    // Create two tenants
    tenant1 := createTestTenant(db, "Tenant One")
    tenant2 := createTestTenant(db, "Tenant Two")
    
    userRepo := repository.NewUserRepository(db)
    ctx := context.Background()
    
    // Create users in each tenant
    user1 := &entity.User{
        Email:       "user1@tenant1.com",
        PasswordHash: "hash",
        FirstName:   "User",
        LastName:    "One",
        TenantID:    tenant1.ID,
        IsActive:    true,
    }
    user2 := &entity.User{
        Email:       "user2@tenant2.com",
        PasswordHash: "hash",
        FirstName:   "User",
        LastName:    "Two",
        TenantID:    tenant2.ID,
        IsActive:    true,
    }
    
    require.NoError(t, userRepo.Create(ctx, user1))
    require.NoError(t, userRepo.Create(ctx, user2))
    
    // Test 1: Tenant 1 context should only see user1
    ctxTenant1 := plugin.WithTenantID(ctx, tenant1.ID)
    users, err := userRepo.FindByTenant(ctxTenant1, tenant1.ID)
    require.NoError(t, err)
    require.Len(t, users, 1)
    require.Equal(t, user1.Email, users[0].Email)
    
    // Test 2: Tenant 2 context should only see user2
    ctxTenant2 := plugin.WithTenantID(ctx, tenant2.ID)
    users, err = userRepo.FindByTenant(ctxTenant2, tenant2.ID)
    require.NoError(t, err)
    require.Len(t, users, 1)
    require.Equal(t, user2.Email, users[0].Email)
    
    // Test 3: Query without tenant context should fail (in prod)
    // In test, we allow but verify no cross-tenant leakage
    users, err = userRepo.FindByTenant(ctx, tenant1.ID)
    require.NoError(t, err)
    // Should still respect explicit tenant filter
    require.Len(t, users, 1)
    
    // Test 4: Direct query with wrong tenant should return empty
    users, err = userRepo.FindByTenant(ctxTenant1, tenant2.ID)
    require.NoError(t, err)
    require.Empty(t, users)
    
    // Test 5: Platform admin can see all
    ctxAdmin := plugin.WithPlatformAdmin(ctx)
    allUsers, err := userRepo.FindAll(ctxAdmin)
    require.NoError(t, err)
    require.Len(t, allUsers, 2)
}

func TestRLSPoliciesEnforced(t *testing.T) {
    // This test runs against real PostgreSQL with RLS enabled
    db, cleanup := SetupTestDBWithRLS(t)
    defer cleanup()
    
    // Set up RLS policies
    require.NoError(t, setupRLSPolicies(db))
    
    tenant1 := createTestTenant(db, "RLS Tenant 1")
    tenant2 := createTestTenant(db, "RLS Tenant 2")
    
    // Insert via raw SQL to bypass GORM
    require.NoError(t, execSQL(db, `
        INSERT INTO users (id, email, password_hash, first_name, last_name, tenant_id, is_active)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `, uuid.New(), "rls1@test.com", "hash", "RLS", "User1", tenant1.ID, true))
    
    require.NoError(t, execSQL(db, `
        INSERT INTO users (id, email, password_hash, first_name, last_name, tenant_id, is_active)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `, uuid.New(), "rls2@test.com", "hash", "RLS", "User2", tenant2.ID, true))
    
    // Set tenant context via SET LOCAL
    require.NoError(t, execSQL(db, `SET LOCAL app.current_tenant = $1`, tenant1.ID))
    
    // Query should only return tenant1's user
    var count int
    require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count))
    require.Equal(t, 1, count)
    
    // Switch tenant
    require.NoError(t, execSQL(db, `SET LOCAL app.current_tenant = $1`, tenant2.ID))
    require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count))
    require.Equal(t, 1, count)
}
```

### 7.3 Contract Testing with Pact

```go
// services/identity/test/contract/provider_test.go
package contract

import (
    "testing"
    "github.com/pact-foundation/pact/v2/dsl"
    "github.com/pact-foundation/pact/v2/matchers"
    "github.com/stretchr/testify/require"
)

func TestAuthProviderContract(t *testing.T) {
    // Start mock provider
    provider := dsl.NewProvider(dsl.ProviderConfig{
        ProviderName: "AuthService",
        Port:         9090,
    })
    
    // Define interactions
    provider.AddInteraction().
        Given("a valid user exists").
        UponReceiving("a login request").
        WithRequest("POST", "/api/v1/auth/login", 
            matchers.Map{
                "email":    matchers.String("user@example.com"),
                "password": matchers.String("SecurePass123!"),
            },
            matchers.Header("Content-Type", "application/json")).
        WillRespondWith(200,
            matchers.Header("Content-Type", "application/json"),
            matchers.Map{
                "access_token":  matchers.Regex(`^eyJhbGciOiJSUzI1NiIs`),
                "refresh_token": matchers.Regex(`^eyJhbGciOiJSUzI1NiIs`),
                "expires_in":    matchers.Integer(900),
                "user": matchers.Map{
                    "id":        matchers.UUID(),
                    "email":     matchers.String("user@example.com"),
                    "first_name": matchers.String("John"),
                    "last_name":  matchers.String("Doe"),
                },
            })
    
    // Verify provider
    err := provider.VerifyProvider(t, dsl.VerifyProviderConfig{
        ProviderBaseURL: "http://localhost:8080", // Real service
        PactURLs:        []string{"./pacts/auth_service-consumer.json"},
    })
    require.NoError(t, err)
}
```

---

## 8. Migration Strategy (Zero-Downtime)

### 8.1 Phase 1: Foundation (Weeks 1-2)

| Task | Description | Validation |
|------|-------------|------------|
| Setup Go workspace | `go.work` with all modules | `go build ./...` |
| Protobuf tooling | `buf`, `protoc-gen-go`, `protoc-gen-grpc-gateway` | `buf generate` |
| Wire DI | Google Wire for dependency injection | `go generate ./...` |
| Platform libs | GORM plugin, gRPC interceptors, Redis utils | Unit tests pass |
| CI/CD pipeline | GitHub Actions: lint, test, build, deploy | Green builds |

### 8.2 Phase 2: Auth & Tenant Services (Weeks 3-4)

| Task | Description | Validation |
|------|-------------|------------|
| Auth service rewrite | gRPC + RS256 JWT + JWKS | Contract tests pass |
| Tenant service | Onboarding, domain verification, feature flags | Integration tests |
| RLS migration | Enable RLS on all tables | `multitenant_test.go` passes |
| Data migration | Backfill tenant_id, add indexes | Zero data loss |

### 8.3 Phase 3: Core Services (Weeks 5-8)

| Service | Priority | Key Changes |
|---------|----------|-------------|
| Catalog | High | GORM models, search gRPC, CDC sync |
| Commerce | Critical | Order saga, payment gRPC, delivery |
| Admin | High | Analytics gRPC, billing webhook, metering |

### 8.4 Phase 4: Gateway & Observability (Weeks 9-10)

| Component | Technology | Features |
|-----------|------------|----------|
| API Gateway | Envoy + gRPC-Gateway | Auth, rate limit, routing |
| Service Mesh | Istio | mTLS, AuthZ, circuit breaker |
| Observability | OpenTelemetry + Grafana | Traces, metrics, logs |
| Chaos Engineering | LitmusChaos | Failure injection |

---

## 9. Operational Excellence

### 9.1 SLO Definitions

| Service | SLO | SLI | Error Budget |
|---------|-----|-----|--------------|
| Auth | 99.99% | Successful token validation | 52 min/yr |
| Tenant | 99.95% | CRUD operations success | 4.3 hr/yr |
| Catalog | 99.9% | Search/query latency < 200ms | 8.7 hr/yr |
| Commerce | 99.95% | Order creation success | 4.3 hr/yr |
| Admin | 99.9% | Report generation < 5s | 8.7 hr/yr |

### 9.2 Runbook Templates

```markdown
# Runbook: Tenant Onboarding Failure

## Symptoms
- Onboarding wizard stuck at step 3
- Domain verification timeout
- Feature flags not applying

## Diagnosis
1. Check TenantService logs: `kubectl logs -l app=tenant-service -n bhukkad`
2. Check Maxwell CDC lag: `kafka-consumer-groups.sh --group maxwell --describe`
3. Check Redis metering: `redis-cli KEYS "metering:tenant:*"`

## Resolution
### Domain Verification Timeout
```bash
# Re-trigger verification
kubectl exec -it tenant-service -- tenant-cli verify-domain --tenant-id=<id> --force
```

### Feature Flag Not Applying
```bash
# Clear cache
redis-cli DEL "featureflags:tenant:<id>"
# Restart service to reload
kubectl rollout restart deployment/tenant-service
```

## Escalation
- Page on-call if > 5 tenants affected
- Create incident in PagerDuty
```

---

## 10. Summary: Architecture Hardening Checklist

### Security (MUST HAVE)
- [ ] PostgreSQL RLS on all 47 tenant-scoped tables
- [ ] RS256 JWT with JWKS rotation
- [ ] mTLS via Istio service mesh
- [ ] Vault secret management with auto-rotation
- [ ] Request signing for critical APIs
- [ ] OPA-based authorization policies
- [ ] Audit logging on all mutations

### Performance (MUST HAVE)
- [ ] GORM with prepared statement caching
- [ ] Optimized pgxpool (8x CPU cores)
- [ ] Redis sorted sets for metering (Lua scripts)
- [ ] Worker pools with bounded queues
- [ ] CDC via Maxwell for real-time sync
- [ ] Database partitioning for large tables

### Observability (MUST HAVE)
- [ ] OpenTelemetry traces with tenant/user correlation
- [ ] Structured JSON logs with tenant_id, trace_id
- [ ] Prometheus metrics (RED + USE method)
- [ ] SLO dashboards with error budget alerts
- [ ] Distributed tracing across gRPC boundaries

### Reliability (MUST HAVE)
- [ ] Circuit breakers on all external calls
- [ ] Retry with exponential backoff + jitter
- [ ] Idempotency keys on all mutating operations
- [ ] Outbox pattern for reliable events
- [ ] Chaos engineering test suite

### Developer Experience (SHOULD HAVE)
- [ ] Protobuf-first API development
- [ ] Contract testing in CI
- [ ] Local development with Tilt/Skaffold
- [ ] Automated database migrations
- [ ] Feature flags with per-tenant overrides

---

## 11. Appendix: File Structure (Final)

```
backend-server/
├── api/
│   ├── proto/                    # Protobuf definitions (source of truth)
│   │   ├── common/v1/
│   │   ├── auth/v1/
│   │   ├── tenant/v1/
│   │   ├── catalog/v1/
│   │   ├── commerce/v1/
│   │   ├── admin/v1/
│   │   └── notification/v1/
│   ├── buf.yaml                  # Buf configuration
│   ├── buf.gen.yaml              # Code generation config
│   └── Makefile                  # generate, lint, breaking
│
├── platform/
│   ├── pkg/
│   │   ├── database/
│   │   │   ├── gormx/
│   │   │   │   ├── plugin/
│   │   │   │   │   ├── tenant.go        # Multi-tenant GORM plugin
│   │   │   │   │   ├── soft_delete.go
│   │   │   │   │   ├── audit.go
│   │   │   │   │   └── optimizer.go
│   │   │   │   ├── repository/
│   │   │   │   │   ├── base_repository.go
│   │   │   │   │   └── transaction.go
│   │   │   │   └── migration/
│   │   │   │       └── migrator.go
│   │   │   └── pool.go                # Optimized pgxpool
│   │   ├── grpc/
│   │   │   ├── interceptor/
│   │   │   │   ├── tenant.go            # Tenant context propagation
│   │   │   │   ├── auth.go              # JWT validation
│   │   │   │   ├── logging.go
│   │   │   │   ├── metrics.go
│   │   │   │   ├── retry.go
│   │   │   │   ├── circuitbreaker.go
│   │   │   │   └── signing.go           # Request signing
│   │   │   ├── client/
│   │   │   │   └── pool.go              # gRPC client pool
│   │   │   └── server/
│   │   │       └── options.go           # Server options
│   │   ├── auth/
│   │   │   ├── jwt/
│   │   │   │   ├── jwks.go              # JWKS manager
│   │   │   │   ├── claims.go
│   │   │   │   └── token.go
│   │   │   ├── oauth2/
│   │   │   └── session/
│   │   ├── metering/
│   │   │   └── redis_metering.go        # Rolling window metering
│   │   ├── worker/
│   │   │   └── pool.go                  # Worker pools
│   │   ├── secrets/
│   │   │   └── vault.go                 # Vault integration
│   │   ├── security/
│   │   │   ├── signing.go               # Request signing
│   │   │   ├── encryption.go            # Field encryption
│   │   │   └── rate_limit.go            # Adaptive rate limiting
│   │   ├── observability/
│   │   │   ├── logging/
│   │   │   │   └── zap.go               # Structured logging
│   │   │   ├── metrics/
│   │   │   │   └── prometheus.go        # Standard metrics
│   │   │   └── tracing/
│   │   │       └── otel.go              # OpenTelemetry
│   │   ├── config/
│   │   │   ├── loader.go
│   │   │   ├── validator.go
│   │   │   └── watcher.go
│   │   ├── errors/
│   │   │   ├── error.go
│   │   │   └── codes.go
│   │   └── testutil/
│   │       ├── testcontainers.go
│   │       ├── fixtures.go
│   │       └── assertions.go
│   ├── go.mod
│   └── go.sum
│
├── services/
│   ├── auth/
│   │   ├── cmd/server/
│   │   ├── internal/
│   │   │   ├── config/
│   │   │   ├── domain/
│   │   │   │   ├── entity/
│   │   │   │   ├── repository/
│   │   │   │   ├── service/
│   │   │   │   └── valueobject/
│   │   │   ├── handler/
│   │   │   │   ├── grpc/
│   │   │   │   └── http/
│   │   │   ├── infrastructure/
│   │   │   │   ├── database/
│   │   │   │   ├── cache/
│   │   │   │   ├── messaging/
│   │   │   │   └── grpc/
│   │   │   └── pkg/
│   │   ├── test/
│   │   │   ├── unit/
│   │   │   ├── integration/
│   │   │   ├── contract/
│   │   │   └── e2e/
│   │   ├── docker/
│   │   ├── go.mod
│   │   └── Makefile
│   │
│   ├── tenant/ (similar structure)
│   ├── catalog/
│   ├── commerce/
│   ├── admin/
│   ├── notification/
│   └── gateway/
│
├── deployments/
│   ├── kubernetes/
│   │   ├── base/
│   │   ├── services/
│   │   ├── platform/
│   │   └── overlays/
│   ├── docker-compose.yml
│   └── helm/
│
├── scripts/
│   ├── generate-proto.sh
│   ├── generate-wire.sh
│   ├── migrate.sh
│   ├── test-all.sh
│   └── benchmark.sh
│
├── docs/
│   ├── architecture/
│   │   ├── GO_REDESIGN_ARCHITECTURE_V2.md  # This document
│   │   ├── DATABASE_DESIGN.md
│   │   ├── API_DESIGN.md
│   │   ├── EVENT_CATALOG.md
│   │   ├── SECURITY_MODEL.md
│   │   └── MIGRATION_GUIDE.md
│   ├── api/
│   └── runbooks/
│
├── go.work
├── Makefile
├── buf.yaml
└── README.md
```

---

## 12. AI Implementation Prompts (Per Service & Component)

This section provides detailed, copy-paste ready AI prompts for implementing each architectural component. Each prompt is designed to be used with an AI coding assistant (Claude, GPT-4, Cursor, etc.) to generate production-ready code for specific services.

### 12.1 Platform Library Prompts

#### Prompt 1: GORM Multi-Tenant Plugin
```
TASK: Implement a production-ready GORM plugin for multi-tenancy enforcement

CONTEXT: 
- Platform: Go 1.22+, GORM v2, PostgreSQL 16
- Must enforce tenant isolation at ORM level AND work with PostgreSQL RLS
- Must auto-inject tenant_id on CREATE, filter on READ/UPDATE/DELETE
- Must prevent tenant_id mutation
- Must support exempt tables (platform tables like tenants, roles)
- Must integrate with context-based tenant propagation

REQUIREMENTS:
1. Create file: platform/pkg/database/gormx/plugin/tenant.go
2. Implement gorm.Plugin interface with Initialize()
3. Register callbacks for: Create, Query, Update, Delete, Row, Raw
4. Add tenant filter via clause.Where for all queries
5. Auto-set TenantID field on Create if zero value
6. Prevent TenantID changes on Update (return ErrTenantIDImmutable)
6. Support ExemptTables map for platform tables
7. Provide context helpers: GetTenantID(), WithTenantID(), WithPlatformAdmin()
8. In production mode, return ErrNoTenantContext if tenant missing
9. Add comprehensive unit tests with mock gorm.DB

TESTING:
- Test tenant filter applied on Find(), First(), Where()
- Test tenant_id auto-set on Create()
- Test ErrTenantIDImmutable on Update()
- Test exempt tables bypass filter
- Test platform admin bypass via context
- Test error when no tenant context in production

DEPENDENCIES:
- github.com/google/uuid
- gorm.io/gorm
- gorm.io/gorm/clause
- gorm.io/gorm/schema

INTEGRATION:
- Used by all services via platform-lib
- Works with gRPC tenant interceptor (Prompt 4)
- Compatible with PostgreSQL RLS policies (Prompt 2)
```

#### Prompt 2: PostgreSQL RLS Migration & Policies
```
TASK: Create Flyway/SQL migration for PostgreSQL Row Level Security on all tenant tables

CONTEXT:
- 47 tenant-scoped tables across 6 services
- Must enable RLS and create policies for each table
- Must create SECURITY DEFINER function current_tenant_id()
- Must support platform_admin bypass
- Must create performance indexes for RLS

REQUIREMENTS:
1. Create migration: migrations/V001__enable_rls_policies.sql
2. Enable RLS on ALL tenant tables (list provided in architecture doc)
3. Create current_tenant_id() function reading app.current_tenant setting
4. Create tenant_isolation policy on each table: USING (tenant_id = current_tenant_id())
5. Create platform_admin_access policy: USING (current_setting('app.is_platform_admin')::boolean)
6. Create composite indexes: idx_{table}_tenant_id, idx_{table}_tenant_id_status, etc.
7. Add comments for each policy
8. Include rollback statements

TABLES TO SECURE (47 tables):
- Core: tenants, users, roles, permissions, user_roles
- Catalog: restaurants, menus, menu_items, categories, cuisines
- Commerce: orders, order_items, payments, deliveries, carts, cart_items
- Commerce: coupons, gift_cards, subscriptions, wallets, wallet_transactions
- Commerce: delivery_agents, delivery_assignments, delivery_zones
- Admin: analytics_events, revenue_reports, restaurant_performances
- Engagement: reviews, ratings, favorites, notifications
- Identity: sessions, refresh_tokens, mfa_devices, oauth_clients

TESTING:
- Verify RLS enabled: SELECT * FROM pg_policies WHERE schemaname='public'
- Test cross-tenant isolation with SET LOCAL app.current_tenant
- Test platform admin bypass with SET LOCAL app.is_platform_admin=true
- Verify index usage with EXPLAIN ANALYZE

DEPENDENCIES:
- PostgreSQL 16+
- Flyway or golang-migrate
- Run BEFORE application deployment
```

#### Prompt 3: Optimized pgxpool with Metrics
```
TASK: Implement production-ready PostgreSQL connection pool with auto-tuning and Prometheus metrics

CONTEXT:
- Replace current basic pool in platform-lib/database/database.go
- Must calculate optimal pool size based on CPU cores
- Must support prepared statement caching
- Must export Prometheus metrics for pool health
- Must support connection lifecycle hooks
- Must integrate with OpenTelemetry tracing

REQUIREMENTS:
1. Create file: platform/pkg/database/pool.go
2. Define PoolConfig with all tuning parameters
3. Implement NewOptimizedPool() with auto-sizing formula:
   - max_conns = cpu_cores * 8 (for SSD)
   - min_conns = max_conns / 4
4. Configure prepared statement cache: QueryExecModeCacheDescribe
5. Add BeforeAcquire/AfterRelease hooks for connection validation
6. Implement collectPoolMetrics() goroutine exporting:
   - pgx_pool_acquired_connections (gauge)
   - pgx_pool_idle_connections (gauge)
   - pgx_pool_total_connections (gauge)
   - pgx_pool_max_connections (gauge)
   - pgx_pool_empty_acquire_total (counter)
   - pgx_pool_canceled_acquire_total (counter)
   - pgx_pool_acquire_duration_seconds (histogram)
7. Warm up pool on startup
8. Health check with configurable interval

TESTING:
- Verify pool sizing with runtime.NumCPU()
- Test metrics exported to Prometheus
- Test connection lifecycle hooks
- Load test with pgbench to validate sizing
- Test graceful shutdown

INTEGRATION:
- Used by all services via platform-lib
- Replace current database.NewPool()
- Compatible with GORM: gorm.Open(postgres.New(conn), &gorm.Config{ConnPool: pool})
```

#### Prompt 4: gRPC Tenant Interceptor (Server & Client)
```
TASK: Implement gRPC interceptors for tenant context propagation across service boundaries

CONTEXT:
- Must extract tenant from x-tenant-id header or JWT claims
- Must propagate to GORM plugin context
- Must support platform admin bypass
- Must work for both unary and streaming RPCs
- Must add tenant header to outgoing client calls

REQUIREMENTS:
1. Create file: platform/pkg/grpc/interceptor/tenant.go
2. Define TenantContext struct with TenantID, IsPlatformAdmin, UserID, Roles
3. Implement TenantUnaryInterceptor():
   - Extract metadata from incoming context
   - Parse x-tenant-id header OR get from JWT claims (set by auth interceptor)
   - Validate UUID format
   - Set plugin.WithTenantID() and plugin.WithPlatformAdmin() on context
   - Store TenantContext in context for business logic
   - Return gRPC status codes: Unauthenticated, InvalidArgument
4. Implement TenantStreamInterceptor() for streaming RPCs
5. Implement TenantClientInterceptor() for outgoing calls:
   - Read TenantContext from context
   - Add x-tenant-id and x-platform-admin headers
6. Provide GetTenantContext() helper for handlers

TESTING:
- Test header extraction and validation
- Test JWT claims fallback
- Test platform admin bypass
- Test client interceptor adds headers
- Test streaming interceptor
- Test error cases: missing metadata, invalid UUID, no tenant

INTEGRATION:
- Register in gRPC server: grpc.UnaryInterceptor(TenantUnaryInterceptor())
- Register in gRPC client: grpc.WithUnaryInterceptor(TenantClientInterceptor())
- Works with GORM tenant plugin (Prompt 1)
- Works with JWT auth interceptor (Prompt 5)
```

#### Prompt 5: RS256 JWT with JWKS Rotation
```
TASK: Replace HS256 JWT with RS256 + JWKS auto-rotation for production security

CONTEXT:
- Current: platform-lib/auth/auth.go uses HS256 with static secret
- Target: RS256 with JWKS endpoint, automatic key rotation
- Must validate issuer, audience, expiration, key ID
- Must cache public keys with TTL and background refresh
- Must support multiple key algorithms (RS256, RS384, RS512)

REQUIREMENTS:
1. Create file: platform/pkg/auth/jwt/jwks.go
2. Define JWKSManager struct with jwksURL, issuer, audience
3. Implement Start(ctx) - initial fetch + background refresh (1hr interval)
4. Implement refreshKeys() - HTTP GET JWKS, parse RSA keys, update cache
5. Implement GetPublicKey(kid) - cache lookup with forced refresh on miss
6. Implement ValidateToken() - parse with keyfunc, validate claims
7. Define Claims struct extending jwt.RegisteredClaims with custom fields:
   - UserID, Email, TenantID, Roles, Permissions, Metadata
8. Handle key rotation gracefully (overlap period)
9. Return typed errors for: expired, invalid signature, invalid claims, missing kid

TESTING:
- Test token validation with valid RS256 token
- Test key rotation: add new key to JWKS, verify both work during overlap
- Test expired token rejection
- Test invalid issuer/audience rejection
- Test missing kid header rejection
- Test algorithm confusion attack prevention (reject HS256)
- Benchmark validation latency (< 1ms)

INTEGRATION:
- Replace platform-lib/auth/auth.go Validate() method
- Auth service generates tokens with private key
- Gateway validates via JWKSManager
- gRPC auth interceptor uses ValidateToken()
```

#### Prompt 6: Vault Secret Management
```
TASK: Implement HashiCorp Vault client for dynamic secrets and auto-rotation

CONTEXT:
- Current: Viper reads secrets from YAML/env files
- Target: Vault KV v2 + Database secrets engine
- Must support AppRole authentication
- Must cache secrets with TTL
- Must support database credential rotation
- Must integrate with config loader

REQUIREMENTS:
1. Create file: platform/pkg/secrets/vault.go
2. Define VaultClient with AppRole auth (role_id, secret_id)
3. Implement NewVaultClient() - authenticate, start token renewal goroutine
4. Implement GetSecret(path) - KV v2 read with 5min cache
5. Implement GetSecretMap(path) - multiple key-values
6. Implement GetDatabaseCredentials(role) - dynamic DB creds
7. Implement renewToken() - periodic token renewal
7. Add circuit breaker for Vault unavailability
8. Fallback to env vars for local development

TESTING:
- Test AppRole authentication
- Test secret retrieval and caching
- Test cache expiry and refresh
- Test database credential generation
- Test token renewal
- Test circuit breaker on Vault downtime
- Integration test with Vault dev server

INTEGRATION:
- Replace Viper secret loading in platform-lib/config/config.go
- Services call VaultClient.GetSecret() at startup
- Database pool uses GetDatabaseCredentials()
- Kubernetes: inject role_id/secret_id via Vault Agent Injector
```

#### Prompt 7: Request Signing with Replay Protection
```
TASK: Implement HMAC-SHA256 request signing for critical API endpoints

CONTEXT:
- Protect payment webhooks, admin APIs, inter-service calls
- Must prevent replay attacks with nonce + timestamp
- Must canonicalize request for consistent signing
- Must integrate as gRPC interceptor and HTTP middleware

REQUIREMENTS:
1. Create file: platform/pkg/security/signing.go
2. Define Signer with secret key
3. Implement SignRequest(req, body) - adds X-Signature, X-Timestamp, X-Nonce
4. Implement VerifyRequest(req, body) - validates all three headers
5. Canonicalization: METHOD\nPATH\nSORTED_QUERY_PARAMS\nBODY_HASH\nTIMESTAMP\nNONCE
6. Timestamp validation: reject if > 5min clock skew
7. Nonce replay protection: Redis SET NX with 5min TTL
8. Constant-time signature comparison (hmac.Equal)
9. Provide gRPC interceptor and Fiber middleware variants

TESTING:
- Test valid signature verification
- Test expired timestamp rejection
- Test replay attack detection (same nonce twice)
- Test body tampering detection
- Test query parameter ordering independence
- Test gRPC interceptor integration
- Test Fiber middleware integration
- Benchmark signing/verification latency

INTEGRATION:
- Apply to payment webhook endpoints
- Apply to admin mutation APIs
- Apply to inter-service gRPC calls
- Key rotation: support multiple active keys with key ID in header
```

#### Prompt 8: Redis Sorted Set Metering (Rolling Windows)
```
TASK: Implement atomic tenant metering with Redis sorted sets and Lua scripts

CONTEXT:
- Track API calls, orders, bandwidth per tenant with rolling windows
- Must support quota enforcement (check + increment atomic)
- Must provide usage series for dashboards
- Must be highly performant (single round-trip)

REQUIREMENTS:
1. Create file: platform/pkg/metering/redis_metering.go
2. Define RollingWindowMetering with Redis client
3. Register 3 Lua scripts on init:
   - increment: ZREMRANGEBYSCORE + ZADD + EXPIRE + return total
   - check_and_increment: atomic quota check + increment
   - get_series: bucketized time series for charts
4. Key format: metering:{tenant_id}:{metric}
5. Member format: "{count}:{timestamp}" (score = timestamp)
6. Implement Increment(), CheckQuotaAndIncrement(), GetUsageSeries(), GetCurrentUsage()
7. Export Prometheus metrics:
   - tenant_metering_current{tenant_id,metric} (gauge)
   - tenant_quota_exceeded_total{tenant_id,metric} (counter)
8. Handle Redis cluster (hash tags for tenant isolation)

TESTING:
- Test atomic increment under concurrent load
- Test quota enforcement at boundary
- Test series bucketization accuracy
- Test expiry cleanup
- Test Redis cluster mode
- Load test: 100k ops/sec per tenant
- Verify Prometheus metrics exported

INTEGRATION:
- Used by Admin service for billing metering
- Used by Gateway for rate limiting
- Used by Commerce for order quotas
- Tenant service exposes GetUsage/GetQuota gRPC APIs
```

#### Prompt 9: Bounded Worker Pools with Context Propagation
```
TASK: Implement reusable worker pool for async task processing with tenant context

CONTEXT:
- Replace ad-hoc goroutine spawning in all services
- Must bound queue depth and worker count
- Must propagate tenant context to jobs
- Must provide metrics and graceful shutdown
- Must recover panics without crashing pool

REQUIREMENTS:
1. Create file: platform/pkg/worker/pool.go
2. Define Job func(ctx context.Context) error
3. Define WorkerPool with name, workers, queueDepth
4. Implement Start(ctx) - spawn workers, warm up
5. Implement worker loop with:
   - Context cancellation handling
   - Panic recovery with logging
   - Metrics: active, completed, failed
   - Structured logging with worker ID
6. Implement Submit(), SubmitWait(), SubmitWithTenant()
7. SubmitWithTenant wraps job with plugin.WithTenantID()
8. Implement Stats() for monitoring
9. Implement Stop() - graceful drain

TESTING:
- Test job execution and completion
- Test queue full backpressure
- Test context cancellation stops workers
- Test panic recovery doesn't stop pool
- Test tenant context propagation
- Test graceful shutdown drains queue
- Benchmark throughput vs ad-hoc goroutines

INTEGRATION:
- Services create pools at startup: NewWorkerPool("email", 10, 1000)
- Used for: email sending, webhook delivery, async processing
- SubmitWithTenant for multi-tenant async jobs
```

#### Prompt 10: OpenTelemetry Tracing with Tenant Correlation
```
TASK: Implement distributed tracing with automatic tenant/user correlation

CONTEXT:
- Current: basic OTEL setup in platform-lib/observability/tracing/tracing.go
- Target: Full W3C TraceContext propagation with tenant attributes
- Must work across gRPC, HTTP, Kafka, Redis
- Must add tenant_id, user_id to all spans

REQUIREMENTS:
1. Enhance platform/pkg/observability/tracing/otel.go
2. Configure OTEL SDK with:
   - OTLP HTTP exporter
   - Resource attributes: service.name, service.version, deployment.environment
   - Sampler: TraceIDRatioBased(0.1) for production
3. Create TracingMiddleware for Fiber:
   - Extract W3C traceparent
   - Start span with route name
   - Add tenant_id, user_id from context
   - End span on response
4. Create gRPC interceptors:
   - Client: inject trace context into metadata
   - Server: extract trace context, start span
5. Create Kafka producer/consumer interceptors
6. Create Redis hook for command tracing
7. Define standard span attributes:
   - tenant.id, user.id, http.route, rpc.method, db.statement

TESTING:
- Verify trace propagation across service calls
- Verify tenant_id appears in Jaeger/Tempo
- Test sampling rate
- Test span attributes completeness
- Test gRPC metadata injection/extraction
- Test Kafka trace context propagation

INTEGRATION:
- All services initialize tracing at startup
- Gateway extracts trace from incoming HTTP
- gRPC interceptors auto-propagate
- Logs include trace_id via zerolog hook
```

---

### 12.2 Auth Service Prompts

#### Prompt 11: Auth Service gRPC Implementation
```
TASK: Implement AuthService gRPC server with RS256 JWT, MFA, and session management

CONTEXT:
- Proto: api/proto/auth/v1/auth.proto (defined in architecture doc)
- Must use platform-lib: JWKSManager, VaultClient, WorkerPool, Tracing
- Must implement all RPCs: Register, Login, RefreshToken, Logout, MFA, Sessions
- Must store refresh tokens in PostgreSQL with rotation
- Must publish auth events to Kafka via outbox pattern

REQUIREMENTS:
1. Create service structure:
   services/auth/
   ├── cmd/server/main.go
   ├── internal/
   │   ├── config/config.go
   │   ├── domain/
   │   │   ├── entity/user.go, session.go, mfa_device.go
   │   │   ├── repository/user_repository.go, session_repository.go
   │   │   ├── service/auth_service.go, token_service.go, mfa_service.go
   │   │   └── valueobject/email.go, password.go
   │   ├── handler/grpc/auth_handler.go
   │   ├── infrastructure/database/postgres.go
   │   ├── infrastructure/cache/redis.go
   │   ├── infrastructure/messaging/kafka.go
   │   └── infrastructure/grpc/client.go
   ├── test/unit/, integration/, contract/
   └── go.mod

2. Implement User entity with:
   - UUID, Email, PasswordHash, Names, Phone, Roles, TenantID
   - IsActive, IsVerified, MFAEnabled, MFASecret
   - LastLoginAt, CreatedAt, UpdatedAt, DeletedAt

3. Implement AuthService with:
   - Register: validate, hash password (bcrypt), create user+tenant, send verification email
   - Login: verify credentials, check MFA, generate RS256 token pair, store session
   - RefreshToken: validate refresh token, rotate, issue new access+refresh
   - Logout/RevokeAllSessions: mark sessions revoked
   - MFA: TOTP with QR code, backup codes
   - Session management: list, revoke

4. Token Service:
   - GenerateTokenPair(): RS256 access (15min) + RS256 refresh (7d)
   - ValidateAccessToken(): JWKSManager.ValidateToken()
   - Store refresh token hash in DB with expiry

5. Kafka Events (via outbox):
   - UserRegistered, UserLoggedIn, TokenRefreshed, MFAEnabled

TESTING:
- Unit: mock repositories, test all service methods
- Integration: testcontainers PostgreSQL, Redis, Kafka
- Contract: Pact verification against proto
- Security: test password hashing, MFA, token rotation
- Load: 1000 login/sec with k6

DEPENDENCIES:
- platform-lib: database, auth/jwt, secrets, worker, tracing, metering
- github.com/google/uuid, golang.org/x/crypto/bcrypt
- google.golang.org/grpc, github.com/grpc-ecosystem/grpc-gateway/v2
```

#### Prompt 12: Auth Service Database Migration
```
TASK: Create database migration for Auth service tables with RLS

CONTEXT:
- Tables: users, sessions, refresh_tokens, mfa_devices, oauth_clients
- Must include tenant_id on all except tenants table
- Must have proper indexes for RLS performance
- Must support soft deletes

REQUIREMENTS:
1. Create migration: services/auth/internal/infrastructure/database/migrations/V001__auth_tables.sql
2. Users table:
   - id UUID PK, email UNIQUE, password_hash, first_name, last_name, phone
   - roles TEXT[], scopes TEXT[], tenant_id UUID NOT NULL REFERENCES tenants(id)
   - is_active, is_verified, email_verified, phone_verified
   - mfa_enabled, mfa_secret, last_login_at
   - created_at, updated_at, deleted_at
   - INDEX idx_users_tenant_id, idx_users_email_tenant (partial unique)
3. Sessions table:
   - id UUID PK, user_id, tenant_id, access_token_hash, refresh_token_hash
   - expires_at, user_agent, ip_address, revoked_at
   - INDEX idx_sessions_tenant_user, idx_sessions_refresh_token
4. MFA Devices table:
   - id UUID PK, user_id, tenant_id, name, secret, backup_codes
   - INDEX idx_mfa_user_tenant
5. OAuth Clients table:
   - id UUID PK, client_id UNIQUE, client_secret_hash, name
   - redirect_uris TEXT[], scopes TEXT[], tenant_id
   - INDEX idx_oauth_client_tenant
6. Enable RLS on all tables with tenant_isolation policies
7. Grant SELECT/INSERT/UPDATE/DELETE to app role

TESTING:
- Run migration against test DB
- Verify RLS policies created
- Test insert/query with SET LOCAL app.current_tenant
- Verify indexes used in query plans
```

---

### 12.3 Tenant Service Prompts

#### Prompt 13: Tenant Service with Onboarding Wizard
```
TASK: Implement TenantService gRPC with onboarding wizard, domain verification, feature flags

CONTEXT:
- Proto: api/proto/tenant/v1/tenant.proto (architecture doc)
- Multi-step onboarding: Company Info → Domain → Plan → Features → Complete
- Domain verification: DNS TXT/CNAME or HTTP file
- Per-tenant feature flags with override support
- Metering integration for quotas

REQUIREMENTS:
1. Create service structure (similar to Auth service)
2. Tenant Entity:
   - UUID, Name, Slug (unique), Domain (unique, nullable)
   - Status: PENDING, ACTIVE, SUSPENDED, DELETED
   - Settings JSONB, FeatureFlags JSONB
   - TrialEndsAt, SubscriptionID, OwnerID (user UUID)
   - CreatedAt, UpdatedAt, DeletedAt
3. Onboarding Wizard:
   - StartOnboarding: create tenant PENDING, return session with steps
   - Steps: 1=company_info, 2=domain, 3=plan, 4=features, 5=complete
   - CompleteOnboardingStep: validate step data, advance, persist
   - GetOnboardingStatus: return current step, completed steps
4. Domain Verification:
   - VerifyDomain: check DNS TXT/CNAME or HTTP file with token
   - Generate unique verification token per domain
   - On success: update tenant domain, status ACTIVE
   - RequestDomainVerification: resend token
5. Feature Flags:
   - GetFeatureFlags: merge defaults + tenant overrides
   - UpdateFeatureFlags: bulk update tenant overrides
   - SetFeatureFlagOverride: single flag with targeting rules
   - Support: boolean, string, JSON value types
6. Metering:
   - GetUsage: query Redis metering for metrics
   - GetQuota: return current + limit + utilization
   - SetQuota: update limits in tenant settings

TESTING:
- Unit: onboarding state machine, domain verification logic
- Integration: testcontainers PostgreSQL, Redis, DNS mock
- Contract: Pact against tenant.proto
- E2E: full onboarding flow via gRPC

INTEGRATION:
- Uses platform-lib: database, metering, worker (for DNS checks)
- Publishes TenantCreated, DomainVerified events to Kafka
- Admin service calls GetUsage/GetQuota for billing
- Gateway checks feature flags per request
```

#### Prompt 14: Domain Verification Implementation
```
TASK: Implement domain verification with DNS TXT, CNAME, and HTTP methods

CONTEXT:
- Tenant provides domain during onboarding step 2
- System generates random token
- Tenant adds DNS record or HTTP file
- System verifies and activates tenant

REQUIREMENTS:
1. DomainVerification entity:
   - Domain, Status (PENDING, VERIFIED, FAILED)
   - Method (DNS_TXT, DNS_CNAME, HTTP)
   - Token, VerifiedAt, ExpiresAt (24hr)
2. Verification Service:
   - GenerateToken(): crypto/rand 32 bytes hex
   - VerifyDNS_TXT(): query TXT record for _bhukkad-verify.{domain}
   - VerifyDNS_CNAME(): query CNAME for _bhukkad-verify.{domain} → verify.bhukkad.com
   - VerifyHTTP(): GET http://{domain}/.well-known/bhukkad-verify/{token}
   - On success: update tenant domain, status ACTIVE, emit DomainVerified event
3. Background worker:
   - Periodic re-check for PENDING verifications
   - Expire after 24hr → status FAILED
   - Retry with exponential backoff
4. Admin override: force verify for support

TESTING:
- Unit: mock DNS/HTTP, test all 3 methods
- Integration: testcontainers with mock DNS server (miekg/dns)
- E2E: real domain verification flow
- Security: prevent subdomain takeover, validate domain ownership

DEPENDENCIES:
- github.com/miekg/dns for DNS queries
- net/http for HTTP verification
- platform-lib/worker for background checks
```

---

### 12.4 Catalog Service Prompts

#### Prompt 15: Catalog Service with GORM Models & Search
```
TASK: Implement CatalogService with GORM entities, Elasticsearch sync via Maxwell CDC

CONTEXT:
- Entities: Restaurant, Menu, MenuItem, Category, Cuisine
- All have tenant_id, soft delete, optimistic locking (version)
- Search: Elasticsearch/Typesense sync via Maxwell CDC
- gRPC APIs for CRUD + search

REQUIREMENTS:
1. Entities (separate files):
   - Restaurant: UUID, TenantID, Name, Description, Address, Phone, Email, Timezone
   - Menu: UUID, TenantID, RestaurantID, Name, Description, IsActive
   - MenuItem: UUID, TenantID, RestaurantID, MenuID, CategoryID, Name, Description, Price, Currency, ImageURL, IsAvailable, PrepTime, Tags, NutritionalInfo JSONB
   - Category: UUID, TenantID, RestaurantID, Name, ParentID (hierarchy), SortOrder
   - Cuisine: UUID, TenantID, Name, Description
2. All entities embed: BaseModel (ID, CreatedAt, UpdatedAt, DeletedAt, Version)
3. Repositories: GORM-based with tenant plugin auto-filtering
4. Services: Business logic with validation
5. Search Integration:
   - Maxwell CDC captures INSERT/UPDATE/DELETE
   - Kafka consumer indexes to Elasticsearch
   - SearchService: full-text, filters, geo, facets
6. gRPC Handlers: Implement catalog.proto, search.proto

TESTING:
- Unit: entity validation, repository methods
- Integration: testcontainers PostgreSQL, Elasticsearch
- CDC: test Maxwell → Kafka → Elasticsearch pipeline
- Search: relevance, filters, pagination
- Contract: Pact verification

DEPENDENCIES:
- platform-lib: database/gormx, worker, tracing, metering
- github.com/elastic/go-elasticsearch/v8
- Maxwell CDC (external)
```

---

### 12.5 Commerce Service Prompts

#### Prompt 16: Order Service with Saga Pattern
```
TASK: Implement OrderService with saga-based order processing, idempotency, and outbox

CONTEXT:
- Complex order flow: Create → Payment → Confirm → Prepare → Deliver
- Must handle failures with compensation (saga)
- Idempotency keys for all mutations
- Outbox pattern for reliable events
- Multi-tenant with RLS

REQUIREMENTS:
1. Order Entity:
   - UUID, TenantID, CustomerID, RestaurantID, Status (20 states)
   - Financial: Subtotal, DeliveryFee, Tax, Discount, Tip, Total, Currency
   - Addresses: DeliveryAddressID, BillingAddressID
   - Timing: ScheduledAt, EstimatedDeliveryAt, DeliveredAt
   - Version for optimistic locking
2. Order Items: UUID, OrderID, MenuItemID, Name, Qty, UnitPrice, Total, Customizations JSONB
3. Saga Orchestrator:
   - Steps: CreateOrder → ReserveInventory → ProcessPayment → ConfirmOrder → NotifyRestaurant
   - Compensation: RefundPayment → ReleaseInventory → CancelOrder
   - State machine with persistence
4. Idempotency:
   - IdempotencyKey on all mutation requests
   - Store in Redis with 24hr TTL
   - Return cached response on duplicate
5. Outbox:
   - OrderCreated, OrderConfirmed, OrderCancelled, OrderDelivered
   - Transactional outbox table + relay to Kafka
6. gRPC Handlers: order.proto with all CRUD + saga control

TESTING:
- Unit: saga state machine, compensation logic
- Integration: testcontainers PostgreSQL, Kafka, Redis
- Chaos: kill service mid-saga, verify recovery
- Idempotency: duplicate requests return same result
- Contract: Pact verification

DEPENDENCIES:
- platform-lib: database/gormx, worker, tracing, metering, outbox
- github.com/segmentio/kafka-go
- Payment service gRPC client
```

#### Prompt 17: Payment Service with Webhook Handling
```
TASK: Implement PaymentService with multi-gateway support, webhooks, and settlement

CONTEXT:
- Gateways: Stripe, Razorpay, PayPal (pluggable)
- Webhook processing with signature verification
- Settlement automation with dunning
- PCI compliance considerations

REQUIREMENTS:
1. Payment Entity:
   - UUID, TenantID, OrderID, CustomerID, Amount, Currency
   - Provider, GatewayRef, Status (PENDING, SUCCESS, FAILED, REFUNDED)
   - IdempotencyKey, Metadata JSONB
2. Gateway Abstraction:
   - PaymentGateway interface: Charge, Refund, VerifyWebhook, GetStatus
   - Implementations: StripeGateway, RazorpayGateway
   - Factory: NewGateway(provider)
3. Webhook Handler:
   - Verify signature (platform-lib/security/signing)
   - Idempotent processing (webhook event ID)
   - Update payment status, emit events
4. Settlement:
   - Daily batch: calculate restaurant payouts
   - Commission tiers (from entity.CommissionTierService)
   - Generate settlement records, initiate payouts
5. Dunning:
   - Retry failed payments: 1hr, 6hr, 24hr, 72hr
   - Exponential backoff with jitter
   - Notify customer on each retry
6. gRPC Handlers: payment.proto

TESTING:
- Unit: gateway implementations, webhook verification
- Integration: testcontainers + mock gateway servers
- Contract: Pact for payment.proto
- Security: webhook signature verification, PCI scope reduction
- Load: 500 payments/sec

DEPENDENCIES:
- platform-lib: security/signing, worker, tracing, metering
- github.com/stripe/stripe-go, github.com/razorpay/razorpay-go
```

---

### 12.6 Admin Service Prompts

#### Prompt 18: Admin Analytics with Materialized Views
```
TASK: Implement AdminService analytics with real-time and aggregated queries

CONTEXT:
- Revenue reports, restaurant performance, user analytics
- Must be performant for large datasets
- Use materialized views + CDC for freshness
- gRPC streaming for large exports

REQUIREMENTS:
1. Analytics Repository:
   - RevenueAggregate: time-range queries with GROUP BY
   - RestaurantPerformance: period-based (daily/weekly/monthly)
   - UserMetrics: cohorts, retention, LTV
2. Materialized Views (refreshed via Maxwell CDC consumer):
   - mv_revenue_daily: tenant_id, date, orders, revenue, new_users, active_users
   - mv_restaurant_performance: tenant_id, restaurant_id, period, metrics
   - mv_user_cohorts: tenant_id, cohort_month, period, retained_users
3. gRPC APIs:
   - GetRevenueAggregate(from, to, interval)
   - GetRestaurantPerformance(filter, pagination)
   - GetUserMetrics(tenant_id, cohort)
   - ExportReport(stream): CSV/JSON streaming
4. Metering Integration:
   - GetUsage/GetQuota for billing
   - SetQuota for plan changes

TESTING:
- Unit: query builders, aggregation logic
- Integration: testcontainers PostgreSQL, verify MV refresh
- Performance: EXPLAIN ANALYZE, query < 500ms
- Contract: Pact for admin.proto

DEPENDENCIES:
- platform-lib: database, metering, worker (for MV refresh)
- Maxwell CDC consumer for MV refresh
```

#### Prompt 19: Billing Webhook & Invoice Generation
```
TASK: Implement billing webhook handler and automated invoice generation

CONTEXT:
- Webhooks from Stripe/Razorpay for payment events
- Generate GST-compliant invoices
- Handle subscription lifecycle events
- Metering-based usage billing

REQUIREMENTS:
1. Billing Webhook Handler:
   - Verify signature (platform-lib/security/signing)
   - Handle: invoice.payment_succeeded, invoice.payment_failed
   - Handle: subscription.created, subscription.updated, subscription.cancelled
   - Idempotent processing (event ID)
2. Invoice Generation:
   - GST invoice with CGST/SGST/IGST breakdown
   - PDF generation (gofpdf or similar)
   - Email delivery via worker pool
   - Sequential invoice numbers per tenant
3. Usage Billing:
   - Query metering for: api_calls, orders, bandwidth
   - Apply tiered pricing
   - Generate usage line items
4. Dunning Integration:
   - On payment_failed: schedule retries
   - On subscription.cancelled: prorate, final invoice

TESTING:
- Unit: webhook verification, invoice calculation
- Integration: testcontainers + Stripe mock
- Contract: Stripe webhook payload validation
- Compliance: GST invoice format validation

DEPENDENCIES:
- platform-lib: security/signing, worker, metering, secrets
- github.com/jung-kurt/gofpdf for PDF
```

---

### 12.7 Gateway Service Prompts

#### Prompt 20: API Gateway with gRPC-Gateway & Auth
```
TASK: Implement API Gateway with gRPC-Gateway, JWT validation, rate limiting, and routing

CONTEXT:
- REST to gRPC transcoding via grpc-gateway
- JWT validation via JWKSManager
- Per-tenant rate limiting via Redis metering
- Request/response logging with trace correlation

REQUIREMENTS:
1. Gateway Structure:
   - cmd/server/main.go
   - internal/handler/gateway.go
   - internal/middleware/auth.go, ratelimit.go, logging.go
2. gRPC-Gateway:
   - Generate HTTP handlers from proto annotations
   - Custom marshalers for UUID, Timestamp
   - Error mapping: gRPC codes → HTTP status
3. Auth Middleware:
   - Extract Bearer token
   - Validate via JWKSManager (cached)
   - Extract tenant_id, user_id, roles
   - Set x-tenant-id header for upstream gRPC
4. Rate Limiting:
   - Per-tenant: metering.CheckQuotaAndIncrement()
   - Per-IP: Redis sliding window
   - Configurable limits per endpoint
5. Observability:
   - Structured logging with trace_id, tenant_id
   - Prometheus metrics: request_duration, request_total
   - OpenTelemetry trace propagation

TESTING:
- Unit: middleware logic, error mapping
- Integration: testcontainers + upstream service mocks
- Contract: OpenAPI spec generation from proto
- Load: 10k RPS with k6
- Chaos: upstream failure, circuit breaker

DEPENDENCIES:
- platform-lib: auth/jwt, metering, tracing, security/signing
- github.com/grpc-ecosystem/grpc-gateway/v2
- github.com/gin-gonic/gin or gofiber
```

---

### 12.8 Infrastructure Prompts

#### Prompt 21: Maxwell CDC Configuration
```
TASK: Configure Maxwell for PostgreSQL CDC to Kafka

CONTEXT:
- Capture all tenant table changes
- Output to Kafka with table-based partitioning
- Schema registry integration
- Exactly-once semantics

REQUIREMENTS:
1. Docker Compose: maxwell service with config
2. Maxwell config.properties:
   - host, user, password, database
   - producer=kafka, kafka.bootstrap.servers
   - kafka.topic=maxwell
   - include_tables=*.users,*.orders,*.restaurants,*.menu_items,*.payments,*.deliveries
   - kafka.partition_by=table
   - binlog_format=ROW
3. Kafka Topics:
   - maxwell (raw CDC)
   - Derived: catalog.sync, commerce.events, admin.analytics
4. Schema Registry:
   - Avro schemas for each table
   - Compatibility: BACKWARD
5. Consumer Services:
   - Catalog: index to Elasticsearch
   - Admin: refresh materialized views
   - Cache: invalidate Redis keys
   - Audit: store to audit log

TESTING:
- Verify CDC captures INSERT/UPDATE/DELETE
- Verify Kafka partitioning by table
- Test schema evolution
- Measure latency: DB commit → Kafka → consumer
- Test Maxwell restart recovery

DEPLOYMENT:
- Kubernetes Deployment with 2 replicas
- PersistentVolume for binlog position
- Health check: maxwell status endpoint
```

#### Prompt 22: Kubernetes Deployment with Istio
```
TASK: Create Kubernetes manifests for all services with Istio mTLS and policies

CONTEXT:
- 7 services: gateway, auth, tenant, catalog, commerce, admin, notification
- Istio sidecar injection
- mTLS STRICT mode
- AuthorizationPolicy per service
- Resource limits, HPA, PodDisruptionBudget

REQUIREMENTS:
1. Base manifests (kustomize):
   - namespace.yaml, network-policy.yaml, rbac.yaml
2. Per-service (kustomize overlays):
   - deployment.yaml: resources, probes, envFrom secrets
   - service.yaml: ClusterIP, ports (HTTP, gRPC, metrics)
   - hpa.yaml: CPU/memory/custom metrics scaling
   - pdb.yaml: minAvailable 50%
   - servicemonitor.yaml: Prometheus scraping
3. Istio:
   - peerauthentication.yaml: mtls STRICT
   - authorizationpolicy.yaml: per-service allow rules
   - destinationrule.yaml: traffic policies, circuit breaker
   - virtualservice.yaml: routing, retries, timeouts
   - gateway.yaml: ingress gateway config
4. Secrets:
   - Vault Agent Injector annotations
   - ExternalSecrets operator for Vault sync
5. ConfigMaps:
   - Application config per environment

TESTING:
- kubectl apply --dry-run=client
- kubeval validation
- Istioctl analyze
- Deploy to staging, verify mTLS
- Test AuthZ policies block unauthorized

ENVIRONMENTS:
- dev: single replica, relaxed resources
- staging: production-like, 2 replicas
- prod: 3+ replicas, strict resources, multi-AZ
```

#### Prompt 23: CI/CD Pipeline with GitHub Actions
```
TASK: Create comprehensive CI/CD pipeline for monorepo

CONTEXT:
- Go workspace with 8+ modules
- Protobuf generation, Wire DI
- Unit, integration, contract tests
- Security scanning, container build
- Deploy to Kubernetes

REQUIREMENTS:
1. .github/workflows/
   - ci.yml: lint, test, build, scan
   - cd.yml: deploy to environments
   - proto.yml: buf generate, breaking change detection
2. CI Steps:
   - Setup: Go, buf, protoc, Wire, Task
   - Lint: golangci-lint, buf lint, hadolint
   - Generate: buf generate, wire generate
   - Test: unit (parallel), integration (testcontainers)
   - Contract: Pact verification
   - Security: gosec, trivy, syft
   - Build: multi-arch Docker images
   - Push: GHCR with tags
3. CD Steps:
   - Dev: auto-deploy on main
   - Staging: manual approval
   - Prod: manual approval + tag
   - Helm/Kustomize deploy
   - Smoke tests post-deploy
   - Rollback on failure
4. Caching:
   - Go module cache
   - Docker layer cache
   - Testcontainers reuse

TESTING:
- Run pipeline on PR
- Verify all checks pass
- Test deployment to dev
- Test rollback scenario

SECRETS:
- VAULT_ADDR, VAULT_ROLE_ID, VAULT_SECRET_ID
- REGISTRY_TOKEN
- KUBECONFIG per environment
- SLACK_WEBHOOK for notifications
```

---

### 12.9 Testing Prompts

#### Prompt 24: Cross-Tenant Isolation Test Suite
```
TASK: Implement comprehensive cross-tenant isolation tests for all services

CONTEXT:
- Must verify RLS + GORM plugin + gRPC interceptor work together
- Test all 47 tenant-scoped tables
- Run in CI pipeline

REQUIREMENTS:
1. Shared test package: platform/pkg/testutil/multitenant.go
   - SetupTestTenants() → creates 2+ tenants
   - WithTenantContext() → sets context
   - AssertIsolation() → verifies no cross-tenant leakage
2. Per-service test: services/{svc}/test/integration/multitenant_test.go
   - Test all repositories with tenant context
   - Test gRPC handlers with x-tenant-id header
   - Test platform admin bypass
   - Test direct SQL with SET LOCAL app.current_tenant
3. Test scenarios:
   - Create in tenant A, query from tenant B → empty
   - Update in tenant A, query from tenant B → not found
   - Delete in tenant A, query from tenant B → not found
   - List in tenant A → only tenant A records
   - Platform admin → all records
4. RLS-specific:
   - Raw SQL with SET LOCAL app.current_tenant
   - Verify pg_policies enforced
   - Test index usage with EXPLAIN

CI INTEGRATION:
- Run in GitHub Actions integration test job
- Require PostgreSQL with RLS enabled
- Parallel execution per service
- Fail fast on any isolation breach
```

#### Prompt 25: Chaos Engineering Test Suite
```
TASK: Implement LitmusChaos experiments for resilience validation

CONTEXT:
- Validate circuit breakers, retries, fallback behavior
- Run in staging environment
- Automated in CI/CD

REQUIREMENTS:
1. Experiments (services/{svc}/test/chaos/):
   - db_failure.yaml: kill PostgreSQL pod, verify retry/recovery
   - kafka_failure.yaml: kill Kafka broker, verify producer buffering
   - redis_failure.yaml: kill Redis, verify fallback to DB
   - network_partition.yaml: Istio fault injection, verify timeout/retry
   - dependency_failure.yaml: kill downstream service, verify circuit breaker
   - pod_kill.yaml: kill service pod, verify HPA + graceful shutdown
2. Go test runner: chaos_test.go
   - Install LitmusChaos operator
   - Run experiments sequentially
   - Verify SLO compliance during chaos
   - Generate report
3. Metrics validation:
   - Error rate < 1% during chaos
   - Latency p99 < 2x baseline
   - No data loss
   - Recovery time < 30s

SCHEDULING:
- Nightly in staging
- On-demand via GitHub Actions workflow_dispatch
- Block production deploy if chaos fails
```

---

### 12.10 Usage Guide

#### How to Use These Prompts

1. **Copy the entire prompt block** (including TASK, CONTEXT, REQUIREMENTS, TESTING, DEPENDENCIES)
2. **Paste into your AI coding assistant** (Claude, Cursor, GitHub Copilot Chat, etc.)
3. **Specify the target file path** if not in prompt
4. **Run generated code** and iterate with follow-up prompts:
   - "Add unit tests for X"
   - "Fix compilation error: Y"
   - "Optimize for Z"
   - "Add integration test with testcontainers"

#### Prompt Customization Variables

Replace these placeholders per your environment:
- `github.com/bhukkad` → your module path
- `bhukkad` → your service prefix
- `postgresql://...` → your DB DSN
- `redis://...` → your Redis URL
- `kafka:9092` → your Kafka brokers
- `vault.example.com` → your Vault address
- `istio-system` → your Istio namespace

#### Execution Order (Dependency Graph)

```
Phase 1 (Foundation):
  1. Prompt 1 (GORM Plugin) → 3. Prompt 3 (pgxpool) → 4. Prompt 4 (gRPC Interceptor)
  → 5. Prompt 5 (JWT JWKS) → 6. Prompt 6 (Vault) → 7. Prompt 7 (Signing)
  → 8. Prompt 8 (Metering) → 9. Prompt 9 (Worker Pool) → 10. Prompt 10 (OTEL)

Phase 2 (Core Services):
  11. Prompt 11 (Auth Service) + 12. Prompt 12 (Auth Migration)
  13. Prompt 13 (Tenant Service) + 14. Prompt 14 (Domain Verification)

Phase 3 (Business Services):
  15. Prompt 15 (Catalog) → 16. Prompt 16 (Commerce Orders)
  → 17. Prompt 17 (Commerce Payments) → 18. Prompt 18 (Admin Analytics)
  → 19. Prompt 19 (Admin Billing)

Phase 4 (Gateway & Infra):
  20. Prompt 20 (Gateway) → 21. Prompt 21 (Maxwell CDC)
  → 22. Prompt 22 (K8s/Istio) → 23. Prompt 23 (CI/CD)

Phase 5 (Testing):
  24. Prompt 24 (Isolation Tests) → 25. Prompt 25 (Chaos Tests)
```

---

*Document Version: 2.1*  
*Last Updated: 2026*  
*AI Prompts added for 25 implementation tasks across platform-lib, 6 services, and infrastructure*  
*Author: Platform Engineering Team*