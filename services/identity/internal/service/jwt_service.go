package service

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"com.bhukkad/identity/internal/entity"
)

// JWTClaims represents the standard JWT claims plus custom claims.
type JWTClaims struct {
	jwt.RegisteredClaims
	Email string `json:"email,omitempty"`
	Scope string `json:"scope,omitempty"`
	Role  string `json:"role,omitempty"`
	Type  string `json:"typ,omitempty"` // "access" or "refresh"
}

// JwtService handles JWT token creation and validation.
type JwtService struct {
	mu         sync.RWMutex
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	hmacSecret []byte
	issuer     string
	audience   string
	accessTTL  time.Duration
	refreshTTL time.Duration
	useHMAC    bool
	keyID      string
}

type JwtConfig struct {
	PrivateKeyPEM string
	PublicKeyPEM  string
	HMACSecret    string
	Issuer        string
	Audience      string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

func NewJwtService(config JwtConfig) (*JwtService, error) {
	var privateKey *rsa.PrivateKey
	var publicKey *rsa.PublicKey
	var hmacSecret []byte
	useHMAC := false

	if config.PrivateKeyPEM != "" && config.PublicKeyPEM != "" {
		privBlock, _ := pem.Decode([]byte(config.PrivateKeyPEM))
		if privBlock == nil {
			return nil, errors.New("failed to decode private key PEM")
		}
		var err error
		privateKey, err = x509.ParsePKCS1PrivateKey(privBlock.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}

		pubBlock, _ := pem.Decode([]byte(config.PublicKeyPEM))
		if pubBlock == nil {
			return nil, errors.New("failed to decode public key PEM")
		}
		publicKey, err = x509.ParsePKCS1PublicKey(pubBlock.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse public key: %w", err)
		}
	} else if config.HMACSecret != "" {
		hmacSecret = []byte(config.HMACSecret)
		useHMAC = true
	} else {
		return nil, errors.New("either RSA keys or HMAC secret must be provided")
	}

	if config.AccessTTL == 0 {
		config.AccessTTL = 15 * time.Minute
	}
	if config.RefreshTTL == 0 {
		config.RefreshTTL = 30 * 24 * time.Hour
	}
	if config.Issuer == "" {
		config.Issuer = "bhukkad-identity"
	}
	if config.Audience == "" {
		config.Audience = "bhukkad-api"
	}

	return &JwtService{
		privateKey: privateKey,
		publicKey:  publicKey,
		hmacSecret: hmacSecret,
		issuer:     config.Issuer,
		audience:   config.Audience,
		accessTTL:  config.AccessTTL,
		refreshTTL: config.RefreshTTL,
		useHMAC:    useHMAC,
		keyID:      fmt.Sprintf("key-%d", time.Now().Unix()),
	}, nil
}

// RotateKeys generates a new RSA key pair and updates the service keys.
func (s *JwtService) RotateKeys() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", fmt.Errorf("failed to generate RSA key: %w", err)
	}

	publicKey := &privateKey.PublicKey
	pubBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", fmt.Errorf("failed to marshal public key: %w", err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})

	s.privateKey = privateKey
	s.publicKey = publicKey
	s.keyID = fmt.Sprintf("key-%d", time.Now().Unix())
	return string(pubPEM), nil
}

// GetPublicKeyPEM returns the current public key in PEM format.
func (s *JwtService) GetPublicKeyPEM() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.publicKey == nil {
		return "", errors.New("no public key available")
	}
	pubBytes, err := x509.MarshalPKIXPublicKey(s.publicKey)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})), nil
}

// GetJWKS returns the JSON Web Key Set for the current active keys.
func (s *JwtService) GetJWKS() (*entity.JWKS, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.publicKey == nil {
		return nil, errors.New("no public key available")
	}
	n := base64.URLEncoding.EncodeToString(s.publicKey.N.Bytes())
	e := base64.URLEncoding.EncodeToString(big.NewInt(int64(s.publicKey.E)).Bytes())
	keys := []entity.JWK{{Kty: "RSA", Kid: s.keyID, Use: "sig", Alg: "RS256", N: n, E: e}}
	return &entity.JWKS{Keys: keys}, nil
}

// IssueAccessToken creates a new JWT access token.
func (s *JwtService) IssueAccessToken(userID int64, email, scope, role string) (string, error) {
	now := time.Now()
	expiry := now.Add(s.accessTTL)
	claims := JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			Issuer:    s.issuer,
			Audience:  []string{s.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiry),
		},
		Email: email,
		Scope: scope,
		Role:  role,
		Type:  "access",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if s.useHMAC {
		token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		return token.SignedString(s.hmacSecret)
	}
	return token.SignedString(s.privateKey)
}

// IssueRefreshToken creates a new refresh token.
func (s *JwtService) IssueRefreshToken(userID int64) (string, error) {
	now := time.Now()
	expiry := now.Add(s.refreshTTL)
	claims := JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			Issuer:    s.issuer,
			Audience:  []string{s.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiry),
		},
		Type: "refresh",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if s.useHMAC {
		token = jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		return token.SignedString(s.hmacSecret)
	}
	return token.SignedString(s.privateKey)
}

// ValidateAndParse validates a JWT token and returns the claims.
func (s *JwtService) ValidateAndParse(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return s.hmacSecret, nil
		}
		if s.publicKey == nil {
			return nil, errors.New("no public key available")
		}
		return s.publicKey, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ExtractUserID extracts the user ID from a JWT token string.
func (s *JwtService) ExtractUserID(tokenString string) (int64, error) {
	claims, err := s.ValidateAndParse(tokenString)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}

// ExtractScope extracts the scope from a JWT token string.
func (s *JwtService) ExtractScope(tokenString string) (string, error) {
	claims, err := s.ValidateAndParse(tokenString)
	if err != nil {
		return "", err
	}
	if claims.Scope != "" {
		return claims.Scope, nil
	}
	return claims.Role, nil
}

// Introspect validates a token and returns introspection info.
func (s *JwtService) Introspect(tokenString string) *IntrospectionResult {
	claims, err := s.ValidateAndParse(tokenString)
	if err != nil {
		return &IntrospectionResult{Valid: false}
	}
	var userID int64
	userID, _ = strconv.ParseInt(claims.Subject, 10, 64)
	var exp *time.Time
	if claims.ExpiresAt != nil {
		t := claims.ExpiresAt.Time
		exp = &t
	}
	return &IntrospectionResult{
		Valid:     true,
		UserID:    userID,
		Email:     claims.Email,
		Scope:     claims.Scope,
		ExpiresAt: exp,
	}
}

// IntrospectionResult holds token introspection data.
type IntrospectionResult struct {
	Valid     bool
	UserID    int64
	Email     string
	Scope     string
	ExpiresAt *time.Time
}

// GetAccessTTL returns the access token TTL.
func (s *JwtService) GetAccessTTL() time.Duration { return s.accessTTL }

// GetRefreshTTL returns the refresh token TTL.
func (s *JwtService) GetRefreshTTL() time.Duration { return s.refreshTTL }

var _ = entity.JWKS{}