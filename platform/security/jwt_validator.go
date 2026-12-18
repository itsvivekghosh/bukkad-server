package security

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"

	platformjwt "github.com/bhukkad/platform/auth/jwt"
	"github.com/golang-jwt/jwt/v5"
)

// Validator validates JWT tokens
type Validator struct {
	jwksManager *platformjwt.JWKSManager
	issuer      string
	audience    string
	publicKey   crypto.PublicKey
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

	// Otherwise, use the static PEM public key (RS256/ES256).
	if publicKey == "" {
		if envKey := os.Getenv("JWT_PUBLIC_KEY"); envKey != "" {
			publicKey = envKey
		}
	}
	if publicKey == "" {
		return nil, fmt.Errorf("no JWKS_URL or public key configured")
	}
	parsedKey, err := parsePublicKeyPEM(publicKey)
	if err != nil {
		return nil, fmt.Errorf("parse static public key: %w", err)
	}

	return &Validator{
		issuer:    issuer,
		audience:  audience,
		publicKey: parsedKey,
	}, nil
}

func parsePublicKeyPEM(publicKey string) (crypto.PublicKey, error) {
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		// Bare base64 DER body without PEM headers.
		der := publicKey
		pub, err := x509.ParsePKIXPublicKey([]byte(der))
		if err == nil {
			return pub, nil
		}
		return nil, fmt.Errorf("invalid PEM public key")
	}
	if pub, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		switch pub.(type) {
		case *rsa.PublicKey, *ecdsa.PublicKey:
			return pub, nil
		default:
			return nil, fmt.Errorf("unsupported public key type %T", pub)
		}
	}
	if pub, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return pub, nil
	}
	return nil, fmt.Errorf("unsupported public key format")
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

	if v.publicKey == nil {
		return nil, fmt.Errorf("static key validation not configured, configure JWKS_URL or JWT_PUBLIC_KEY")
	}
	options := []jwt.ParserOption{jwt.WithValidMethods([]string{"RS256", "ES256"})}
	if v.issuer != "" {
		options = append(options, jwt.WithIssuer(v.issuer))
	}
	if v.audience != "" {
		options = append(options, jwt.WithAudience(v.audience))
	}
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return v.publicKey, nil
	}, options...)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}
	result := make(map[string]interface{}, len(claims))
	for key, value := range claims {
		result[key] = value
	}
	if sub, ok := claims["sub"]; ok {
		result["user_id"] = sub
	}
	return result, nil
}