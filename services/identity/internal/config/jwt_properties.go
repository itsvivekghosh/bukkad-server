package config

// JwtProperties holds JWT issuer configuration.
// Identity is the authN source of truth; every other service validates
// the tokens it issues.
type JwtProperties struct {
	Secret         string `yaml:"secret"`
	TtlMinutes     int64  `yaml:"ttlMinutes"`
	AccessTtlMinutes int64  `yaml:"accessTtlMinutes"`
	RefreshTtlDays int64  `yaml:"refreshTtlDays"`
	Audience       string `yaml:"audience"`
}

// Default constants.
const (
	DefaultRefreshTtlDays = 30
	DefaultAudience       = "bhukkad-api"
)

// NewJwtProperties creates a new JwtProperties with validation.
func NewJwtProperties(secret string, ttlMinutes, accessTtlMinutes, refreshTtlDays int64, audience string) (*JwtProperties, error) {
	if secret != "" && len(secret) < 32 {
		return nil, &ErrInvalidConfig{Field: "app.jwt.secret", Message: "must be at least 32 chars"}
	}
	if ttlMinutes <= 0 {
		return nil, &ErrInvalidConfig{Field: "app.jwt.ttlMinutes", Message: "must be positive"}
	}
	if accessTtlMinutes <= 0 {
		accessTtlMinutes = ttlMinutes
	}
	if refreshTtlDays <= 0 {
		refreshTtlDays = DefaultRefreshTtlDays
	}
	if audience == "" {
		audience = DefaultAudience
	}
	return &JwtProperties{
		Secret:          secret,
		TtlMinutes:      ttlMinutes,
		AccessTtlMinutes: accessTtlMinutes,
		RefreshTtlDays:  refreshTtlDays,
		Audience:        audience,
	}, nil
}

// NewJwtPropertiesBackwards creates a JwtProperties with backwards-compatible
// defaults (access TTL follows ttl-minutes).
func NewJwtPropertiesBackwards(secret string, ttlMinutes int64) (*JwtProperties, error) {
	return NewJwtProperties(secret, ttlMinutes, ttlMinutes, DefaultRefreshTtlDays, "")
}

// NewJwtPropertiesWithAccessTtl creates a JwtProperties with a specific access TTL.
func NewJwtPropertiesWithAccessTtl(secret string, ttlMinutes, accessTtlMinutes int64) (*JwtProperties, error) {
	return NewJwtProperties(secret, ttlMinutes, accessTtlMinutes, DefaultRefreshTtlDays, "")
}

// ErrInvalidConfig represents an invalid configuration error.
type ErrInvalidConfig struct {
	Field    string
	Message  string
}

func (e *ErrInvalidConfig) Error() string {
	return e.Field + ": " + e.Message
}
