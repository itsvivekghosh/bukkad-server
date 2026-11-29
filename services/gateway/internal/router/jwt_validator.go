package router

import (
	"fmt"
	"os"
	"strconv"

	"com.bhukkad/platform-lib/security"
)

// realValidator adapts platform-lib security.Validator to the gateway's
// ExtractPrincipal interface.
type realValidator struct {
	inner *security.Validator
}

func (r *realValidator) ExtractPrincipal(token string) (int64, error) {
	claims, err := r.inner.ValidateAndExtract(token)
	if err != nil {
		return 0, err
	}
	sub, ok := claims["sub"]
	if !ok {
		return 0, fmt.Errorf("missing sub claim")
	}
	switch v := sub.(type) {
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("invalid sub claim")
	}
}

// newJWTValidator builds a real validator from env, falling back to a mock
// when no public key is configured (e.g. local dev).
func newJWTValidator() interface{ ExtractPrincipal(string) (int64, error) } {
	issuer := os.Getenv("JWT_ISSUER")
	audience := os.Getenv("JWT_AUDIENCE")
	key := os.Getenv("JWT_PUBLIC_KEY")
	if key == "" {
		if path := os.Getenv("JWT_PUBLIC_KEY_PATH"); path != "" {
			if data, err := os.ReadFile(path); err == nil {
				key = string(data)
			}
		}
	}
	if key == "" {
		return &noopValidator{}
	}
	v, err := security.NewValidator(key, issuer, audience)
	if err != nil {
		return &noopValidator{}
	}
	return &realValidator{inner: v}
}