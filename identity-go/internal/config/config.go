package config

import (
	"time"

	platformconfig "github.com/bhukkad/platform-go/v2/config"
)

// Config is the identity service configuration. It embeds the shared
// platform configuration and adds identity-specific settings.
type Config struct {
	*platformconfig.Config

	// Identity-specific configuration
	MFA          MFAConfig          `mapstructure:"mfa"`
	OAuth2       OAuth2Config       `mapstructure:"oauth2"`
	Lockout      LockoutConfig      `mapstructure:"lockout"`
	PasswordReset PasswordResetConfig `mapstructure:"password_reset"`
	APIKey       APIKeyConfig       `mapstructure:"api_key"`
	Device       DeviceConfig       `mapstructure:"device"`
	Consent      ConsentConfig      `mapstructure:"consent"`
	Tenant       TenantConfig       `mapstructure:"tenant"`
}

// MFAConfig holds MFA configuration
type MFAConfig struct {
	Enabled              bool          `mapstructure:"enabled"`
	Issuer               string        `mapstructure:"issuer"`
	BackupCodeCount      int           `mapstructure:"backup_code_count"`
	BackupCodeLength     int           `mapstructure:"backup_code_length"`
	TOTPWindow           int           `mapstructure:"totp_window"`
}

// OAuth2Config holds OAuth2 configuration
type OAuth2Config struct {
	AuthorizationCodeTTL time.Duration `mapstructure:"authorization_code_ttl"`
	AccessTokenTTL       time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL      time.Duration `mapstructure:"refresh_token_ttl"`
	EnablePKCE           bool          `mapstructure:"enable_pkce"`
	Providers            map[string]OAuth2ProviderConfig `mapstructure:"providers"`
}

// OAuth2ProviderConfig holds OAuth2 provider configuration
type OAuth2ProviderConfig struct {
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	RedirectURL  string   `mapstructure:"redirect_url"`
	Scopes       []string `mapstructure:"scopes"`
	AuthURL      string   `mapstructure:"auth_url"`
	TokenURL     string   `mapstructure:"token_url"`
	UserInfoURL  string   `mapstructure:"user_info_url"`
}

// LockoutConfig holds account lockout configuration
type LockoutConfig struct {
	Enabled           bool          `mapstructure:"enabled"`
	MaxFailedAttempts int           `mapstructure:"max_failed_attempts"`
	LockoutDuration   time.Duration `mapstructure:"lockout_duration"`
	ResetAfter        time.Duration `mapstructure:"reset_after"`
}

// PasswordResetConfig holds password reset configuration
type PasswordResetConfig struct {
	TokenTTL     time.Duration `mapstructure:"token_ttl"`
	RateLimit    int           `mapstructure:"rate_limit"`
	RateLimitTTL time.Duration `mapstructure:"rate_limit_ttl"`
}

// APIKeyConfig holds API key configuration
type APIKeyConfig struct {
	PrefixLength    int           `mapstructure:"prefix_length"`
	KeyLength       int           `mapstructure:"key_length"`
	DefaultTTL      time.Duration `mapstructure:"default_ttl"`
	MaxKeysPerUser  int           `mapstructure:"max_keys_per_user"`
}

// DeviceConfig holds device configuration
type DeviceConfig struct {
	MaxDevicesPerUser int           `mapstructure:"max_devices_per_user"`
	DeviceTTL         time.Duration `mapstructure:"device_ttl"`
	TrustTTL          time.Duration `mapstructure:"trust_ttl"`
}

// ConsentConfig holds consent configuration
type ConsentConfig struct {
	Version      string        `mapstructure:"version"`
	RequiredTypes []string     `mapstructure:"required_types"`
	RetentionTTL time.Duration `mapstructure:"retention_ttl"`
}

// TenantConfig holds tenant configuration
type TenantConfig struct {
	EnableDomainVerification bool          `mapstructure:"enable_domain_verification"`
	DefaultSettings          map[string]interface{} `mapstructure:"default_settings"`
}

// Load loads configuration from the given path (empty means search defaults)
// and applies identity-service specific overrides.
func Load(configPath string) (*Config, error) {
	platformCfg, err := platformconfig.Load(configPath)
	if err != nil {
		return nil, err
	}

	// Override with identity-specific defaults
	if platformCfg.Server.Port == 8080 {
		platformCfg.Server.Port = 8081
	}
	if platformCfg.App.Name == "" || platformCfg.App.Name == "bhukkad-service" {
		platformCfg.App.Name = "identity-service"
	}
	if platformCfg.Metrics.Subsystem == "" || platformCfg.Metrics.Subsystem == "service" {
		platformCfg.Metrics.Subsystem = "identity"
	}

	// Set identity-specific defaults
	identityCfg := &Config{
		Config: platformCfg,
		MFA: MFAConfig{
			Enabled:         true,
			Issuer:          "Bhukkad",
			BackupCodeCount: 10,
			BackupCodeLength: 8,
			TOTPWindow:      1,
		},
		OAuth2: OAuth2Config{
			AuthorizationCodeTTL: 10 * time.Minute,
			AccessTokenTTL:       1 * time.Hour,
			RefreshTokenTTL:      30 * 24 * time.Hour,
			EnablePKCE:           true,
			Providers:            make(map[string]OAuth2ProviderConfig),
		},
		Lockout: LockoutConfig{
			Enabled:           true,
			MaxFailedAttempts: 5,
			LockoutDuration:   15 * time.Minute,
			ResetAfter:        1 * time.Hour,
		},
		PasswordReset: PasswordResetConfig{
			TokenTTL:     1 * time.Hour,
			RateLimit:    5,
			RateLimitTTL: 1 * time.Hour,
		},
		APIKey: APIKeyConfig{
			PrefixLength:   8,
			KeyLength:      32,
			DefaultTTL:     365 * 24 * time.Hour,
			MaxKeysPerUser: 10,
		},
		Device: DeviceConfig{
			MaxDevicesPerUser: 10,
			DeviceTTL:         90 * 24 * time.Hour,
			TrustTTL:          30 * 24 * time.Hour,
		},
		Consent: ConsentConfig{
			Version:       "1.0",
			RequiredTypes: []string{"necessary", "marketing", "analytics"},
			RetentionTTL:  365 * 24 * time.Hour,
		},
		Tenant: TenantConfig{
			EnableDomainVerification: true,
			DefaultSettings:          make(map[string]interface{}),
		},
	}

	return identityCfg, nil
}