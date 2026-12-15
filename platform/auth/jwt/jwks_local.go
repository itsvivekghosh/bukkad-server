package jwt

import (
	"crypto/rsa"
	"encoding/base64"
	"math/big"
	"net/http"
	"strings"
	"time"
)

// NewJWKSManagerLocal creates a JWKSManager with a local RSA private key.
// This is useful for the identity service which generates its own keys.
func NewJWKSManagerLocal(keyID string, privateKey *rsa.PrivateKey, issuer, audience string) *JWKSManager {
	m := &JWKSManager{
		jwksURL:         "",
		client:          &http.Client{Timeout: 5 * time.Second, Transport: jwksTransport},
		cache:           make(map[string]*rsa.PublicKey),
		issuer:          issuer,
		audience:        audience,
		refreshInterval: 1 * time.Hour,
	}
	// Set the local key
	m.cache[keyID] = &privateKey.PublicKey
	return m
}

// GetJWKS returns the JWKS JSON representation of the local keys.
func (m *JWKSManager) GetJWKS() map[string]interface{} {
	m.cacheMux.RLock()
	defer m.cacheMux.RUnlock()

	keys := make([]map[string]interface{}, 0, len(m.cache))
	for kid, pubKey := range m.cache {
		n := pubKey.N.Bytes()
		e := big.NewInt(int64(pubKey.E))

		// Convert to base64url encoding
		nB64 := base64.URLEncoding.EncodeToString(n)
		eB64 := base64.URLEncoding.EncodeToString(e.Bytes())

		// Remove padding
		nB64 = strings.TrimRight(nB64, "=")
		eB64 = strings.TrimRight(eB64, "=")

		keys = append(keys, map[string]interface{}{
			"kty": "RSA",
			"kid": kid,
			"n":   nB64,
			"e":   eB64,
			"alg": "RS256",
			"use": "sig",
		})
	}

	return map[string]interface{}{
		"keys": keys,
	}
}

// SetJWKSManager sets the global JWKS manager instance.
func SetJWKSManager(mgr *JWKSManager) {
	JWKSManagerInstance = mgr
}
