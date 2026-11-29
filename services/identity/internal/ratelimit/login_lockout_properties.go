package ratelimit

// LoginLockoutProperties holds brute-force lockout knobs per (email, IP)
// with an exponential lockout window.
//
// Escalation: the lock duration doubles per consecutive lockout episode
// (2^(strikes-1) × baseLockSeconds), capped at maxLockSeconds. A successful
// login clears the failure count, the lock and the escalation counter.
type LoginLockoutProperties struct {
	Threshold          int `yaml:"threshold"`
	FailureWindowSeconds int `yaml:"failureWindowSeconds"`
	BaseLockSeconds    int `yaml:"baseLockSeconds"`
	MaxLockSeconds     int `yaml:"maxLockSeconds"`
	StrikesTtlSeconds  int `yaml:"strikesTtlSeconds"`
}

// NewLoginLockoutProperties creates a new LoginLockoutProperties with defaults.
func NewLoginLockoutProperties() *LoginLockoutProperties {
	return &LoginLockoutProperties{
		Threshold:           5,
		FailureWindowSeconds: 900,
		BaseLockSeconds:     300,
		MaxLockSeconds:      3600,
		StrikesTtlSeconds:   86400,
	}
}

// Defaults returns default lockout properties.
func Defaults() *LoginLockoutProperties {
	return NewLoginLockoutProperties()
}
