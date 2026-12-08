package security

import (
	"context"
	"fmt"
	"os"

	platformjwt "github.com/bhukkad/platform/auth/jwt"
)

// Validator validates JWT tokens
type Validator struct {
	jwksManager *platformjwt.JWKSManager
	issuer      string
	audience    string
}

// NewValidator creates a new JWT validator
func NewValidator(publicKey, issuer, audience string) (*Validator, error) {
	// If a JWKS URL is provided, use JWKSManager
	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL != "" {
		jwksManager := platformjwt.NewJWKSManager(jwksURL, issuer, audience)
		if err := jwksManager.Start(context.Background()); err != nil {
			return nil, err
		}
		return &Validator{
			jwksManager: jwksManager,
			issuer:      issuer,
			audience:    audience,
		}, nil
	}

	// Otherwise, use static public key (RS256)
	// Note: For static key validation, we would parse the PEM here
	// For now, we return an error if no JWKS URL is configured
	if publicKey == "" {
		return nil, fmt.Errorf("no JWKS_URL or public key configured")
	}

	return &Validator{
		issuer:   issuer,
		audience: audience,
	}, nil
}

// ValidateAndExtract validates a token and returns the claims as a map
func (v *Validator) ValidateAndExtract(tokenString string) (map[string]interface{}, error) {
	if v.jwksManager != nil {
		// Use JWKSManager
		claims, err := v.jwksManager.ValidateToken(tokenString)
		if err != nil {
			return nil, err
		}

		// Convert claims to map
		claimsMap := make(map[string]interface{})
		claimsMap["sub"] = claims.UserID
		claimsMap["user_id"] = claims.UserID
		claimsMap["email"] = claims.Email
		claimsMap["tenant_id"] = claims.TenantID
		claimsMap["roles"] = claims.Roles
		claimsMap["permissions"] = claims.Permissions
		claimsMap["iss"] = claims.Issuer
		claimsMap["aud"] = claims.Audience
		if claims.ExpiresAt != nil {
			claimsMap["exp"] = claims.ExpiresAt.Unix()
		}
		if claims.IssuedAt != nil {
			claimsMap["iat"] = claims.IssuedAt.Unix()
		}

		return claimsMap, nil
	}

	// Static key validation not implemented - require JWKS
	return nil, fmt.Errorf("static key validation not implemented, configure JWKS_URL")
}