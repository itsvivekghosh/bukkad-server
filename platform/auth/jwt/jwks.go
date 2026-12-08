package jwt

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWKSManager struct {
	jwksURL        string
	client         *http.Client
	cache          map[string]*rsa.PublicKey
	cacheMux       sync.RWMutex
	issuer         string
	audience       string
	refreshInterval time.Duration
}

func NewJWKSManager(jwksURL, issuer, audience string) *JWKSManager {
	return &JWKSManager{
		jwksURL:        jwksURL,
		client:         &http.Client{Timeout: 5 * time.Second},
		cache:          make(map[string]*rsa.PublicKey),
		issuer:         issuer,
		audience:       audience,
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

		pubKey, err := parseRSAPublicKey(key.N, key.E)
		if err != nil {
			continue
		}
		newCache[key.Kid] = pubKey
	}

	m.cacheMux.Lock()
	m.cache = newCache
	m.cacheMux.Unlock()
	return nil
}

func parseRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64URLDecode(nStr)
	if err != nil {
		return nil, err
	}
	eBytes, err := base64URLDecode(eStr)
	if err != nil {
		return nil, err
	}

	n := new(big.Int).SetBytes(nBytes)
	e := 0
	for _, b := range eBytes {
		e = e*256 + int(b)
	}

	return &rsa.PublicKey{
		N: n,
		E: e,
	}, nil
}

func base64URLDecode(s string) ([]byte, error) {
	// Add padding if needed
	switch len(s) % 4 {
	case 2:
		s += "=="
	case 3:
		s += "="
	}
	return base64.URLEncoding.DecodeString(s)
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

type Claims struct {
	UserID      string            `json:"user_id,omitempty"`
	Email       string            `json:"email,omitempty"`
	TenantID    string            `json:"tenant_id,omitempty"`
	Roles       []string          `json:"roles,omitempty"`
	Permissions []string          `json:"permissions,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	jwt.RegisteredClaims
}

func (m *JWKSManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		kid, ok := token.Header["kid"].(string)
		if !ok {
			// If there's only one key in the JWKS, allow missing kid header
			if len(m.cache) == 1 {
				for _, key := range m.cache {
					return key, nil
				}
			}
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
	// Check audience - jwt/v5 uses ClaimStrings which is []string
	found := false
	for _, aud := range claims.Audience {
		if aud == m.audience {
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("invalid audience")
	}

	return claims, nil
}