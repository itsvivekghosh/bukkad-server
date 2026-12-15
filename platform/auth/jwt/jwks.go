package jwt

import (
	"context"
	"crypto/rsa"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	jwt "github.com/golang-jwt/jwt/v5"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

type JWKSManager struct {
	jwksURL         string
	client          *http.Client
	cache           map[string]*rsa.PublicKey
	cacheMux        sync.RWMutex
	issuer          string
	audience        string
	refreshInterval time.Duration
}

// JWKSManagerInstance is the global JWKS manager instance for middleware.
var JWKSManagerInstance *JWKSManager

// jwksTransport mirrors platform/http's base tuning. It is local to this
// package on purpose: importing platform/http here creates an import
// cycle (platform/http -> platform/security -> platform/auth/jwt).
var jwksTransport = &http.Transport{
	MaxIdleConns:          100,
	MaxIdleConnsPerHost:   10,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	ForceAttemptHTTP2:     true,
	TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
}

func NewJWKSManager(jwksURL, issuer, audience string) *JWKSManager {
	return &JWKSManager{
		jwksURL:         jwksURL,
		client:          &http.Client{Timeout: 5 * time.Second, Transport: jwksTransport},
		cache:           make(map[string]*rsa.PublicKey),
		issuer:          issuer,
		audience:        audience,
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
	e := big.NewInt(0).SetBytes(eBytes)
	n := big.NewInt(0).SetBytes(nBytes)
	return &rsa.PublicKey{N: n, E: int(e.Int64())}, nil
}

func base64URLDecode(s string) ([]byte, error) {
	if len(s)%4 != 0 {
		s += strings.Repeat("=", 4-len(s)%4)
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

// ValidateToken parses and validates a JWT against the cached JWKS keys,
// enforcing issuer/audience/expiry when configured. The subject claim is
// mirrored into UserID when the token does not carry an explicit user_id
// (identity-issued tokens carry the user id only in `sub`).
func (m *JWKSManager) ValidateToken(tokenString string) (*Claims, error) {
	parserOpts := []jwt.ParserOption{}
	if m.issuer != "" {
		parserOpts = append(parserOpts, jwt.WithIssuer(m.issuer))
	}
	if m.audience != "" {
		parserOpts = append(parserOpts, jwt.WithAudience(m.audience))
	}
	parser := jwt.NewParser(parserOpts...)

	claims := &Claims{}
	_, err := parser.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			m.cacheMux.RLock()
			for _, key := range m.cache {
				m.cacheMux.RUnlock()
				return key, nil
			}
			m.cacheMux.RUnlock()
			return nil, fmt.Errorf("no keys available and token has no kid")
		}
		return m.GetPublicKey(kid)
	})
	if err != nil {
		return nil, err
	}
	if claims.UserID == "" {
		claims.UserID = claims.Subject
	}
	return claims, nil
}

// GetJWKSManager returns the global JWKS manager instance, if set.
func GetJWKSManager() *JWKSManager {
	return JWKSManagerInstance
}
