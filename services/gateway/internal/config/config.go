package config

import (
	"time"

	"com.bhukkad/platform-lib/config"
)

// GatewayConfig holds the main gateway configuration.
type GatewayConfig struct {
	Port              string        `mapstructure:"port" env:"GATEWAY_PORT"`
	ReadTimeout       time.Duration `mapstructure:"read-timeout" env:"GATEWAY_READ_TIMEOUT"`
	WriteTimeout      time.Duration `mapstructure:"write-timeout" env:"GATEWAY_WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `mapstructure:"idle-timeout" env:"GATEWAY_IDLE_TIMEOUT"`
	MaxRequestBytes   int64         `mapstructure:"max-request-bytes" env:"GATEWAY_MAX_REQUEST_BYTES"`
	MaxResponseBytes  int64         `mapstructure:"max-response-bytes" env:"GATEWAY_MAX_RESPONSE_BYTES"`
	AuthEnabled       bool          `mapstructure:"auth-enabled" env:"GATEWAY_AUTH_ENABLED"`
	AuthPolicyID      string        `mapstructure:"auth-policy-id" env:"GATEWAY_AUTH_POLICY_ID"`
	AuthResourceType  string        `mapstructure:"auth-resource-type" env:"GATEWAY_AUTH_RESOURCE_TYPE"`
	LockoutEnabled    bool          `mapstructure:"lockout-enabled" env:"GATEWAY_LOCKOUT_ENABLED"`
	LockoutThreshold  int           `mapstructure:"lockout-threshold" env:"GATEWAY_LOCKOUT_THRESHOLD"`
	LockoutWindowSecs int           `mapstructure:"lockout-window-secs" env:"GATEWAY_LOCKOUT_WINDOW_SECS"`
	LockoutLockSecs   int           `mapstructure:"lockout-lock-secs" env:"GATEWAY_LOCKOUT_LOCK_SECS"`
	RateLimitEnabled  bool          `mapstructure:"rate-limit-enabled" env:"GATEWAY_RATE_LIMIT_ENABLED"`
	FailOpenRedis     bool          `mapstructure:"fail-open-redis" env:"GATEWAY_FAIL_OPEN_REDIS"`
	CacheEnabled      bool          `mapstructure:"cache-enabled" env:"GATEWAY_CACHE_ENABLED"`
	CacheTTLSeconds   int64         `mapstructure:"cache-ttl-seconds" env:"GATEWAY_CACHE_TTL_SECONDS"`
	KillSwitchRetryAfter int       `mapstructure:"kill-switch-retry-after" env:"GATEWAY_KILL_SWITCH_RETRY_AFTER"`
	HedgingSecondaryURI string     `mapstructure:"hedging-secondary-uri" env:"GATEWAY_HEDGING_SECONDARY_URI"`
	HedgingProbability float64     `mapstructure:"hedging-probability" env:"GATEWAY_HEDGING_PROBABILITY"`
	CORSAllowedOrigins []string   `mapstructure:"cors-allowed-origins" env:"GATEWAY_CORS_ALLOWED_ORIGINS"`
	MTLSEnabled       bool          `mapstructure:"mtls-enabled" env:"GATEWAY_MTLS_ENABLED"`
	MaintenanceRetryAfter int     `mapstructure:"maintenance-retry-after" env:"GATEWAY_MAINTENANCE_RETRY_AFTER"`
	Routes                []RouteConfig `mapstructure:"routes"`
}

func NewGatewayConfig() *GatewayConfig {
	return &GatewayConfig{
		Port:                "8080",
		ReadTimeout:         30 * time.Second,
		WriteTimeout:        30 * time.Second,
		IdleTimeout:         120 * time.Second,
		MaxRequestBytes:     2 * 1024 * 1024, // 2 MB
		MaxResponseBytes:    10 * 1024 * 1024, // 10 MB
		AuthEnabled:         false,
		AuthPolicyID:        "gateway-default",
		AuthResourceType:    "http",
		LockoutEnabled:      true,
		LockoutThreshold:    5,
		LockoutWindowSecs:   900,
		LockoutLockSecs:     900,
		RateLimitEnabled:    true,
		FailOpenRedis:       true,
		CacheEnabled:        true,
		CacheTTLSeconds:     60,
		KillSwitchRetryAfter: 30,
		HedgingSecondaryURI: "",
		HedgingProbability:  0.02,
		CORSAllowedOrigins:  []string{},
		MTLSEnabled:         false,
		MaintenanceRetryAfter: 30,
	}
}

// Load loads gateway config from YAML file (optional) and env vars.
// Env vars override YAML. If filePath is empty, only env vars are used.
func Load(filePath string) (*GatewayConfig, error) {
	cfg := NewGatewayConfig()
	if err := config.Load(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *GatewayConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

// GatewayRedisPoolProperties holds Redis client-pool sizing configuration.
type GatewayRedisPoolProperties struct {
	Shared   Pool `mapstructure:"shared"`
	SseRelay Pool `mapstructure:"sse-relay"`
}

// Pool holds a single Redis pool configuration.
type Pool struct {
	IoThreads         int `mapstructure:"io-threads"`
	ComputationThreads int `mapstructure:"computation-threads"`
	MaxConnections    int `mapstructure:"max-connections"`
}

func NewGatewayRedisPoolProperties() *GatewayRedisPoolProperties {
	return &GatewayRedisPoolProperties{
		Shared: Pool{
			IoThreads:         4,
			ComputationThreads: 4,
			MaxConnections:    256,
		},
		SseRelay: Pool{
			IoThreads:         2,
			ComputationThreads: 2,
			MaxConnections:    64,
		},
	}
}

// GatewayValidationProperties holds limits for strict JSON request validation.
type GatewayValidationProperties struct {
	MaxDepth    int `mapstructure:"max-depth"`
	MaxKeyCount int `mapstructure:"max-key-count"`
}

func NewGatewayValidationProperties() *GatewayValidationProperties {
	return &GatewayValidationProperties{
		MaxDepth:    10,
		MaxKeyCount: 1000,
	}
}

// SSEConfig holds consistent-hash SSE configuration.
type SSEConfig struct {
	RealtimeInstances []string `mapstructure:"realtime-instances"`
}

func NewSSEConfig() *SSEConfig {
	return &SSEConfig{
		RealtimeInstances: []string{},
	}
}

// RouteConfig holds a single upstream route configuration.
type RouteConfig struct {
	Name      string   `mapstructure:"name"`
	Path      string   `mapstructure:"path"`
	Methods   []string `mapstructure:"methods"`
	URI       string   `mapstructure:"uri"`
	FlagKey   string   `mapstructure:"flag-key"`
	Cacheable bool     `mapstructure:"cacheable"`
}

func NewRouteConfig() *RouteConfig {
	return &RouteConfig{
		Methods:   []string{},
		Cacheable: false,
	}
}
