package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/platform-go/v2/config"
	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the gateway service
type Config struct {
	Server   config.ServerConfig
	Database config.DatabaseConfig
	Redis    config.RedisConfig
	Kafka    config.KafkaConfig
	Auth     config.AuthConfig
	Metrics  config.MetricsConfig
	Tracing  config.TracingConfig
	Log      config.LogConfig
	Gateway  GatewayConfig
}

// GatewayConfig holds gateway-specific configuration
type GatewayConfig struct {
	Routes           []RouteConfig
	RateLimit        RateLimitConfig
	CircuitBreaker   CircuitBreakerConfig
	ServiceDiscovery ServiceDiscoveryConfig
	Timeouts         TimeoutConfig
	Security         SecurityHeadersConfig
	Cache            CacheConfig
	Retry            RetryConfig
	Health           HealthCheckConfig
	BodyLimits       BodyLimitConfig
	GRPC             GRPCConfig
	// New middleware configurations
	APIVersioning    APIVersioningConfig
	KillSwitch       KillSwitchConfig
	RequestHedging   RequestHedgingConfig
	SSEConsistentHash SSEConsistentHashConfig
	AccountLockout   AccountLockoutConfig
	RequestValidation RequestValidationConfig
	SecureCookie     SecureCookieConfig
	MTLS             MTLSConfig
	Authorization    AuthorizationConfig
}

// RouteConfig represents a route configuration
type RouteConfig struct {
	Path           string
	Service        string
	Methods        []string
	Timeout        time.Duration
	Retries        int
	RateLimit      *RateLimitConfig
	CircuitBreaker *CircuitBreakerConfig
	Transform      *TransformConfig
	Auth           *AuthConfig
}

// TransformConfig represents request/response transformation
type TransformConfig struct {
	RequestHeaders  map[string]string
	ResponseHeaders map[string]string
	PathRewrite     string
}

// AuthConfig represents authentication configuration for a route
type AuthConfig struct {
	Required   bool
	Roles      []string
	Scopes     []string
	AllowGuest bool
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	Enabled           bool
	RequestsPerSecond int
	Burst             int
	Window            time.Duration
	KeyGenerator      string // "ip", "user", "header:X-API-Key"
}

// CircuitBreakerConfig represents circuit breaker configuration
type CircuitBreakerConfig struct {
	Enabled          bool
	MaxRequests      uint32
	Interval         time.Duration
	Timeout          time.Duration
	FailureThreshold float64
}

// ServiceDiscoveryConfig represents service discovery configuration
type ServiceDiscoveryConfig struct {
	Enabled         bool
	Registry        string // "consul", "etcd", "static"
	Addresses       []string
	RefreshInterval time.Duration
}

// TimeoutConfig represents timeout configuration
type TimeoutConfig struct {
	RequestTimeout      time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	DialTimeout         time.Duration
	TLSHandshakeTimeout time.Duration
}

// SecurityHeadersConfig represents the security response headers the gateway adds.
type SecurityHeadersConfig struct {
	Enabled                 bool
	ContentTypeOptions      string
	FrameOptions            string
	StrictTransportSecurity string
	ContentSecurityPolicy   string
	ReferrerPolicy          string
	PermissionsPolicy       string
}

// CacheConfig represents the edge response cache configuration.
type CacheConfig struct {
	Enabled           bool
	TTL               time.Duration
	CacheablePrefixes []string
	MaxBodyBytes      int64
	MaxEntries        int
}

// RetryConfig represents retry/backoff behaviour for idempotent upstream calls.
type RetryConfig struct {
	Enabled        bool
	MaxRetries     int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Multiplier     float64
}

// HealthCheckConfig represents active upstream health probe configuration.
type HealthCheckConfig struct {
	Enabled            bool
	Interval           time.Duration
	Path               string
	Timeout            time.Duration
	UnhealthyThreshold int
	HealthyThreshold   int
}

// BodyLimitConfig represents request/response body size limits.
type BodyLimitConfig struct {
	MaxRequestBytes  int64
	MaxResponseBytes int64
}

// GRPCConfig represents gRPC / gRPC-Web proxy configuration.
type GRPCConfig struct {
	Enabled bool
}

// APIVersioningConfig represents API versioning configuration
type APIVersioningConfig struct {
	Enabled           bool     `yaml:"enabled"`
	HeaderName        string   `yaml:"header_name"`
	QueryParam        string   `yaml:"query_param"`
	URLPrefix         string   `yaml:"url_prefix"`
	DefaultVersion    string   `yaml:"default_version"`
	SupportedVersions []string `yaml:"supported_versions"`
}

// KillSwitchConfig represents kill switch / feature flag configuration
type KillSwitchConfig struct {
	Enabled       bool     `yaml:"enabled"`
	KillSwitchFlag string  `yaml:"kill_switch_flag"`
	FeatureFlags  []string `yaml:"feature_flags"`
	FailOpen      bool     `yaml:"fail_open"`
}

// RequestHedgingConfig represents request hedging configuration
type RequestHedgingConfig struct {
	Enabled               bool          `yaml:"enabled"`
	MaxConcurrentRequests int           `yaml:"max_concurrent_requests"`
	HedgeDelay            time.Duration `yaml:"hedge_delay"`
	TotalTimeout          time.Duration `yaml:"total_timeout"`
	HedgeHeader           string        `yaml:"hedge_header"`
	CancelOnFirstSuccess  bool          `yaml:"cancel_on_first_success"`
}

// SSEConsistentHashConfig represents SSE consistent hashing configuration
type SSEConsistentHashConfig struct {
	Enabled       bool     `yaml:"enabled"`
	HashHeader    string   `yaml:"hash_header"`
	FallbackToIP  bool     `yaml:"fallback_to_ip"`
	VirtualNodes  int      `yaml:"virtual_nodes"`
	Upstreams     []string `yaml:"upstreams"`
}

// AccountLockoutConfig represents account lockout configuration
type AccountLockoutConfig struct {
	Enabled        bool          `yaml:"enabled"`
	MaxAttempts    int           `yaml:"max_attempts"`
	LockoutDuration time.Duration `yaml:"lockout_duration"`
	AttemptWindow  time.Duration `yaml:"attempt_window"`
	UserIDHeader   string        `yaml:"user_id_header"`
	IPHeader       string        `yaml:"ip_header"`
	ProtectedPaths []string      `yaml:"protected_paths"`
}

// RequestValidationConfig represents request validation configuration
type RequestValidationConfig struct {
	Enabled              bool              `yaml:"enabled"`
	MaxBodySize          int64             `yaml:"max_body_size"`
	AllowedContentTypes  []string          `yaml:"allowed_content_types"`
	RequiredHeaders      []string          `yaml:"required_headers"`
	BlockedUserAgents    []string          `yaml:"blocked_user_agents"`
	AllowedMethods       map[string][]string `yaml:"allowed_methods"`
	SkipPaths            []string          `yaml:"skip_paths"`
}

// SecureCookieConfig represents secure cookie configuration
type SecureCookieConfig struct {
	Enabled               bool     `yaml:"enabled"`
	CookieName            string   `yaml:"cookie_name"`
	Secure                bool     `yaml:"secure"`
	HttpOnly              bool     `yaml:"http_only"`
	SameSite              string   `yaml:"same_site"`
	Domain                string   `yaml:"domain"`
	Path                  string   `yaml:"path"`
	MaxAge                int      `yaml:"max_age"`
	StripUpstreamCookies  bool     `yaml:"strip_upstream_cookies"`
	ProxyCookieHeaders    []string `yaml:"proxy_cookie_headers"`
}

// MTLSConfig represents mutual TLS configuration
type MTLSConfig struct {
	Enabled             bool   `yaml:"enabled"`
	CACertFile          string `yaml:"ca_cert_file"`
	ServerCertFile      string `yaml:"server_cert_file"`
	ServerKeyFile       string `yaml:"server_key_file"`
	RequireClientCert   bool   `yaml:"require_client_cert"`
	ClientCertHeader    string `yaml:"client_cert_header"`
}

// AuthorizationConfig represents gateway authorization configuration
type AuthorizationConfig struct {
	Enabled             bool           `yaml:"enabled"`
	ProtectedPaths      []string       `yaml:"protected_paths"`
	PublicPaths         []string       `yaml:"public_paths"`
	RBACRules           []RBACRuleConfig `yaml:"rbac_rules"`
	PassClaimsToUpstream bool          `yaml:"pass_claims_to_upstream"`
	ClaimsHeaderPrefix  string         `yaml:"claims_header_prefix"`
}

// RBACRuleConfig represents a single RBAC rule
type RBACRuleConfig struct {
	Path    string   `yaml:"path"`
	Methods []string `yaml:"methods"`
	Roles   []string `yaml:"roles"`
	Scopes  []string `yaml:"scopes"`
	AllowAny bool    `yaml:"allow_any"`
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	platformCfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Server:   platformCfg.Server,
		Database: platformCfg.Database,
		Redis:    platformCfg.Redis,
		Kafka:    platformCfg.Kafka,
		Auth:     platformCfg.Auth,
		Metrics:  platformCfg.Metrics,
		Tracing:  platformCfg.Tracing,
		Log:      platformCfg.Log,
		Gateway:  DefaultGatewayConfig(),
	}

	// Overlay gateway-specific YAML (the platform loader ignores the
	// "gateway" subtree) and then environment variables.
	if path := findConfigFile(configPath); path != "" {
		applyGatewayYAML(&cfg.Gateway, path)
	}
	applyGatewayEnv(&cfg.Gateway)

	return cfg, nil
}

// DefaultGatewayConfig returns default gateway configuration
func DefaultGatewayConfig() GatewayConfig {
	return GatewayConfig{
		RateLimit: RateLimitConfig{
			Enabled:           true,
			RequestsPerSecond: 1000,
			Burst:             2000,
			Window:            time.Minute,
			KeyGenerator:      "ip",
		},
		CircuitBreaker: CircuitBreakerConfig{
			Enabled:          true,
			MaxRequests:      3,
			Interval:         10 * time.Second,
			Timeout:          30 * time.Second,
			FailureThreshold: 0.5,
		},
		ServiceDiscovery: ServiceDiscoveryConfig{
			Enabled:         false,
			Registry:        "static",
			RefreshInterval: 30 * time.Second,
		},
		Timeouts: TimeoutConfig{
			RequestTimeout:      30 * time.Second,
			WriteTimeout:        30 * time.Second,
			IdleTimeout:         60 * time.Second,
			DialTimeout:         10 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		},
		Security: SecurityHeadersConfig{
			Enabled:                 true,
			ContentTypeOptions:      "nosniff",
			FrameOptions:            "DENY",
			StrictTransportSecurity: "max-age=31536000; includeSubDomains",
			ContentSecurityPolicy:   "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; connect-src 'self' ws: wss:; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'",
			ReferrerPolicy:          "strict-origin-when-cross-origin",
			PermissionsPolicy:       "geolocation=(), microphone=(), camera=()",
		},
		Cache: CacheConfig{
			Enabled: true,
			TTL:     60 * time.Second,
			CacheablePrefixes: []string{
				"/api/v1/restaurants/public",
				"/api/v1/cuisines",
				"/api/v1/menu/items",
				"/api/v1/reviews",
				"/api/v1/feed",
				"/api/v1/search",
				"/api/v1/home/feed",
				"/api/v1/home/banners",
				"/api/v1/home/trending",
			},
			MaxBodyBytes: 1 << 20,
			MaxEntries:   10000,
		},
		Retry: RetryConfig{
			Enabled:        true,
			MaxRetries:     2,
			InitialBackoff: 100 * time.Millisecond,
			MaxBackoff:     2 * time.Second,
			Multiplier:     2.0,
		},
		Health: HealthCheckConfig{
			Enabled:            false,
			Interval:           10 * time.Second,
			Path:               "/health",
			Timeout:            2 * time.Second,
			UnhealthyThreshold: 3,
			HealthyThreshold:   1,
		},
		BodyLimits: BodyLimitConfig{
			MaxRequestBytes:  2 << 20,
			MaxResponseBytes: 10 << 20,
		},
		GRPC: GRPCConfig{
			Enabled: true,
		},
		APIVersioning: APIVersioningConfig{
			Enabled:        false,
			HeaderName:     "X-API-Version",
			QueryParam:     "version",
			URLPrefix:      "/v1/,/v2/,/api/v",
			DefaultVersion: "v1",
			SupportedVersions: []string{"v1", "v2"},
		},
		KillSwitch: KillSwitchConfig{
			Enabled:        false,
			KillSwitchFlag: "gateway.kill_switch",
			FeatureFlags:   []string{},
			FailOpen:       true,
		},
		RequestHedging: RequestHedgingConfig{
			Enabled:               false,
			MaxConcurrentRequests: 2,
			HedgeDelay:            50 * time.Millisecond,
			TotalTimeout:          5 * time.Second,
			HedgeHeader:           "X-Hedged-Request",
			CancelOnFirstSuccess:  true,
		},
		SSEConsistentHash: SSEConsistentHashConfig{
			Enabled:      false,
			HashHeader:   "X-User-ID",
			FallbackToIP: true,
			VirtualNodes: 150,
			Upstreams:    []string{},
		},
		AccountLockout: AccountLockoutConfig{
			Enabled:         false,
			MaxAttempts:     5,
			LockoutDuration: 15 * time.Minute,
			AttemptWindow:   15 * time.Minute,
			UserIDHeader:    "Authorization",
			IPHeader:        "X-Forwarded-For",
			ProtectedPaths:  []string{"/api/auth/login", "/api/auth/register"},
		},
		RequestValidation: RequestValidationConfig{
			Enabled:            false,
			MaxBodySize:        10 * 1024 * 1024,
			AllowedContentTypes: []string{"application/json", "application/x-www-form-urlencoded", "multipart/form-data"},
			RequiredHeaders:    []string{},
			BlockedUserAgents:  []string{},
			AllowedMethods:     map[string][]string{},
			SkipPaths:          []string{"/health", "/metrics"},
		},
		SecureCookie: SecureCookieConfig{
			Enabled:              false,
			CookieName:           "session",
			Secure:               true,
			HttpOnly:             true,
			SameSite:             "Lax",
			Domain:               "",
			Path:                 "/",
			MaxAge:               3600,
			StripUpstreamCookies: false,
			ProxyCookieHeaders:   []string{},
		},
		MTLS: MTLSConfig{
			Enabled:           false,
			CACertFile:        "",
			ServerCertFile:    "",
			ServerKeyFile:     "",
			RequireClientCert: false,
			ClientCertHeader:  "X-Client-Cert",
		},
		Authorization: AuthorizationConfig{
			Enabled:              false,
			ProtectedPaths:       []string{"/api/"},
			PublicPaths:          []string{"/health", "/metrics", "/api/auth/login", "/api/auth/register"},
			RBACRules:            []RBACRuleConfig{},
			PassClaimsToUpstream: true,
			ClaimsHeaderPrefix:   "X-User",
		},
	}
}

// findConfigFile locates a YAML file to overlay gateway settings from.
func findConfigFile(configPath string) string {
	if configPath != "" {
		if fileExists(configPath) {
			return configPath
		}
		return ""
	}
	for _, candidate := range []string{
		"config.yaml",
		"config.yml",
		"./config/config.yaml",
		"./config/config.yml",
		"/etc/bhukkad/config.yaml",
	} {
		if fileExists(candidate) {
			return candidate
		}
	}
	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// gatewayYAML mirrors the "gateway" subtree of config.yaml using pointers so
// that only explicitly set keys override defaults.
type gatewayYAML struct {
	Security   *securityYAML   `yaml:"security"`
	Cache      *cacheYAML      `yaml:"cache"`
	Retries    *retryYAML      `yaml:"retries"`
	Health     *healthYAML     `yaml:"health"`
	BodyLimits *bodyLimitsYAML `yaml:"body_limits"`
	GRPC       *grpcYAML       `yaml:"grpc"`
	Timeouts   *timeoutsYAML   `yaml:"timeouts"`
}

type securityYAML struct {
	Enabled                 *bool   `yaml:"enabled"`
	ContentTypeOptions      *string `yaml:"content_type_options"`
	FrameOptions            *string `yaml:"frame_options"`
	StrictTransportSecurity *string `yaml:"strict_transport_security"`
	ContentSecurityPolicy   *string `yaml:"content_security_policy"`
	ReferrerPolicy          *string `yaml:"referrer_policy"`
	PermissionsPolicy       *string `yaml:"permissions_policy"`
}

type cacheYAML struct {
	Enabled           *bool     `yaml:"enabled"`
	TTL               *duration `yaml:"ttl"`
	CacheablePrefixes *[]string `yaml:"cacheable_prefixes"`
	MaxBodyBytes      *int64    `yaml:"max_body_bytes"`
	MaxEntries        *int      `yaml:"max_entries"`
}

type retryYAML struct {
	Enabled        *bool     `yaml:"enabled"`
	MaxRetries     *int      `yaml:"max_retries"`
	InitialBackoff *duration `yaml:"initial_backoff"`
	MaxBackoff     *duration `yaml:"max_backoff"`
	Multiplier     *float64  `yaml:"multiplier"`
}

type healthYAML struct {
	Enabled            *bool     `yaml:"enabled"`
	Interval           *duration `yaml:"interval"`
	Path               *string   `yaml:"path"`
	Timeout            *duration `yaml:"timeout"`
	UnhealthyThreshold *int      `yaml:"unhealthy_threshold"`
	HealthyThreshold   *int      `yaml:"healthy_threshold"`
}

type bodyLimitsYAML struct {
	MaxRequestBytes  *int64 `yaml:"max_request_bytes"`
	MaxResponseBytes *int64 `yaml:"max_response_bytes"`
}

type grpcYAML struct {
	Enabled *bool `yaml:"enabled"`
}

type timeoutsYAML struct {
	RequestTimeout      *duration `yaml:"request_timeout"`
	WriteTimeout        *duration `yaml:"write_timeout"`
	IdleTimeout         *duration `yaml:"idle_timeout"`
	DialTimeout         *duration `yaml:"dial_timeout"`
	TLSHandshakeTimeout *duration `yaml:"tls_handshake_timeout"`
}

// duration accepts either a Go duration string ("30s") or a numeric value of
// seconds when unmarshalling from YAML.
type duration time.Duration

func (d *duration) UnmarshalYAML(value *yaml.Node) error {
	var s string
	if err := value.Decode(&s); err == nil {
		parsed, perr := time.ParseDuration(s)
		if perr != nil {
			return perr
		}
		*d = duration(parsed)
		return nil
	}
	var seconds float64
	if err := value.Decode(&seconds); err != nil {
		return err
	}
	*d = duration(time.Duration(seconds * float64(time.Second)))
	return nil
}

func applyGatewayYAML(cfg *GatewayConfig, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var doc struct {
		Gateway gatewayYAML `yaml:"gateway"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return
	}
	g := doc.Gateway

	if s := g.Security; s != nil {
		if s.Enabled != nil {
			cfg.Security.Enabled = *s.Enabled
		}
		if s.ContentTypeOptions != nil {
			cfg.Security.ContentTypeOptions = *s.ContentTypeOptions
		}
		if s.FrameOptions != nil {
			cfg.Security.FrameOptions = *s.FrameOptions
		}
		if s.StrictTransportSecurity != nil {
			cfg.Security.StrictTransportSecurity = *s.StrictTransportSecurity
		}
		if s.ContentSecurityPolicy != nil {
			cfg.Security.ContentSecurityPolicy = *s.ContentSecurityPolicy
		}
		if s.ReferrerPolicy != nil {
			cfg.Security.ReferrerPolicy = *s.ReferrerPolicy
		}
		if s.PermissionsPolicy != nil {
			cfg.Security.PermissionsPolicy = *s.PermissionsPolicy
		}
	}

	if c := g.Cache; c != nil {
		if c.Enabled != nil {
			cfg.Cache.Enabled = *c.Enabled
		}
		if c.TTL != nil {
			cfg.Cache.TTL = time.Duration(*c.TTL)
		}
		if c.CacheablePrefixes != nil {
			cfg.Cache.CacheablePrefixes = *c.CacheablePrefixes
		}
		if c.MaxBodyBytes != nil {
			cfg.Cache.MaxBodyBytes = *c.MaxBodyBytes
		}
		if c.MaxEntries != nil {
			cfg.Cache.MaxEntries = *c.MaxEntries
		}
	}

	if r := g.Retries; r != nil {
		if r.Enabled != nil {
			cfg.Retry.Enabled = *r.Enabled
		}
		if r.MaxRetries != nil {
			cfg.Retry.MaxRetries = *r.MaxRetries
		}
		if r.InitialBackoff != nil {
			cfg.Retry.InitialBackoff = time.Duration(*r.InitialBackoff)
		}
		if r.MaxBackoff != nil {
			cfg.Retry.MaxBackoff = time.Duration(*r.MaxBackoff)
		}
		if r.Multiplier != nil {
			cfg.Retry.Multiplier = *r.Multiplier
		}
	}

	if h := g.Health; h != nil {
		if h.Enabled != nil {
			cfg.Health.Enabled = *h.Enabled
		}
		if h.Interval != nil {
			cfg.Health.Interval = time.Duration(*h.Interval)
		}
		if h.Path != nil {
			cfg.Health.Path = *h.Path
		}
		if h.Timeout != nil {
			cfg.Health.Timeout = time.Duration(*h.Timeout)
		}
		if h.UnhealthyThreshold != nil {
			cfg.Health.UnhealthyThreshold = *h.UnhealthyThreshold
		}
		if h.HealthyThreshold != nil {
			cfg.Health.HealthyThreshold = *h.HealthyThreshold
		}
	}

	if b := g.BodyLimits; b != nil {
		if b.MaxRequestBytes != nil {
			cfg.BodyLimits.MaxRequestBytes = *b.MaxRequestBytes
		}
		if b.MaxResponseBytes != nil {
			cfg.BodyLimits.MaxResponseBytes = *b.MaxResponseBytes
		}
	}

	if gr := g.GRPC; gr != nil && gr.Enabled != nil {
		cfg.GRPC.Enabled = *gr.Enabled
	}

	if t := g.Timeouts; t != nil {
		if t.RequestTimeout != nil {
			cfg.Timeouts.RequestTimeout = time.Duration(*t.RequestTimeout)
		}
		if t.WriteTimeout != nil {
			cfg.Timeouts.WriteTimeout = time.Duration(*t.WriteTimeout)
		}
		if t.IdleTimeout != nil {
			cfg.Timeouts.IdleTimeout = time.Duration(*t.IdleTimeout)
		}
		if t.DialTimeout != nil {
			cfg.Timeouts.DialTimeout = time.Duration(*t.DialTimeout)
		}
		if t.TLSHandshakeTimeout != nil {
			cfg.Timeouts.TLSHandshakeTimeout = time.Duration(*t.TLSHandshakeTimeout)
		}
	}
}

func applyGatewayEnv(cfg *GatewayConfig) {
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_ENABLED"); ok {
		cfg.Security.Enabled = envBool(v, cfg.Security.Enabled)
	}
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_HSTS"); ok {
		cfg.Security.StrictTransportSecurity = v
	}
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_FRAME_OPTIONS"); ok {
		cfg.Security.FrameOptions = v
	}
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_REFERRER_POLICY"); ok {
		cfg.Security.ReferrerPolicy = v
	}
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_PERMISSIONS_POLICY"); ok {
		cfg.Security.PermissionsPolicy = v
	}
	if v, ok := os.LookupEnv("GATEWAY_SECURITY_CSP"); ok {
		cfg.Security.ContentSecurityPolicy = v
	}

	if v, ok := os.LookupEnv("GATEWAY_CACHE_ENABLED"); ok {
		cfg.Cache.Enabled = envBool(v, cfg.Cache.Enabled)
	}
	if v, ok := os.LookupEnv("GATEWAY_CACHE_TTL"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Cache.TTL = d
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_CACHE_MAX_BODY_BYTES"); ok {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.Cache.MaxBodyBytes = n
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_CACHE_MAX_ENTRIES"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Cache.MaxEntries = n
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_CACHE_PREFIXES"); ok {
		parts := strings.Split(v, ",")
		prefixes := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				prefixes = append(prefixes, p)
			}
		}
		cfg.Cache.CacheablePrefixes = prefixes
	}

	if v, ok := os.LookupEnv("GATEWAY_RETRY_ENABLED"); ok {
		cfg.Retry.Enabled = envBool(v, cfg.Retry.Enabled)
	}
	if v, ok := os.LookupEnv("GATEWAY_RETRY_MAX_RETRIES"); ok {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Retry.MaxRetries = n
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_RETRY_INITIAL_BACKOFF"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Retry.InitialBackoff = d
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_RETRY_MAX_BACKOFF"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Retry.MaxBackoff = d
		}
	}

	if v, ok := os.LookupEnv("GATEWAY_HEALTH_ENABLED"); ok {
		cfg.Health.Enabled = envBool(v, cfg.Health.Enabled)
	}
	if v, ok := os.LookupEnv("GATEWAY_HEALTH_INTERVAL"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Health.Interval = d
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_HEALTH_PATH"); ok {
		cfg.Health.Path = v
	}

	if v, ok := os.LookupEnv("GATEWAY_BODY_LIMIT_MAX_REQUEST_BYTES"); ok {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.BodyLimits.MaxRequestBytes = n
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_BODY_LIMIT_MAX_RESPONSE_BYTES"); ok {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.BodyLimits.MaxResponseBytes = n
		}
	}

	if v, ok := os.LookupEnv("GATEWAY_GRPC_ENABLED"); ok {
		cfg.GRPC.Enabled = envBool(v, cfg.GRPC.Enabled)
	}
	if v, ok := os.LookupEnv("GATEWAY_TIMEOUTS_REQUEST_TIMEOUT"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Timeouts.RequestTimeout = d
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_TIMEOUTS_WRITE_TIMEOUT"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Timeouts.WriteTimeout = d
		}
	}
	if v, ok := os.LookupEnv("GATEWAY_TIMEOUTS_IDLE_TIMEOUT"); ok {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Timeouts.IdleTimeout = d
		}
	}
}

func envBool(v string, def bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}