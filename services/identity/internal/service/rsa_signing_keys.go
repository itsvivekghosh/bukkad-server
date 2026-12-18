package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"strings"
	"sync"

	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/secrets"
)

type RsaSigningKeys struct {
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	keyID         string
	keyVersion    int
	mu            sync.RWMutex
	secretManager *secrets.SecretsManager
	config        *config.JWTConfig
}

func NewRsaSigningKeys(secretManager *secrets.SecretsManager, cfg *config.JWTConfig) *RsaSigningKeys {
	return &RsaSigningKeys{
		secretManager: secretManager,
		config:        cfg,
		keyID:         "bhukkad-identity-key-1",
		keyVersion:    1,
	}
}

func (k *RsaSigningKeys) Initialize(ctx context.Context) error {
	// Try to load from secret manager first
	privateKeyPEM, err := k.secretManager.GetSecret(ctx, "jwt/private_key")
	if err == nil && privateKeyPEM != "" {
		return k.loadFromPEM(privateKeyPEM)
	}

	// Try to load from environment variable
	privateKeyPEM = os.Getenv("JWT_PRIVATE_KEY")
	if privateKeyPEM != "" {
		return k.loadFromPEM(privateKeyPEM)
	}

	// Try to load from config file
	if k.config != nil && k.config.PrivateKey != "" {
		return k.loadFromPEM(k.config.PrivateKey)
	}

	// Generate new key pair for development
	return k.generateNewKeyPair()
}

func (k *RsaSigningKeys) loadFromPEM(pemStr string) error {
	// Env/config-provided PEMs commonly carry literal \n escapes; normalize.
	pemStr = strings.ReplaceAll(pemStr, "\\n", "\n")
	privateKey, err := parseRSAPrivateKeyFromPEM([]byte(pemStr))
	if err != nil {
		return fmt.Errorf("failed to parse RSA private key: %w", err)
	}

	k.mu.Lock()
	defer k.mu.Unlock()
	k.privateKey = privateKey
	k.publicKey = &privateKey.PublicKey
	return nil
}

func (k *RsaSigningKeys) generateNewKeyPair() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate RSA key pair: %w", err)
	}

	k.mu.Lock()
	defer k.mu.Unlock()
	k.privateKey = privateKey
	k.publicKey = &privateKey.PublicKey
	k.keyVersion++

	return nil
}

func (k *RsaSigningKeys) GetPrivateKey() *rsa.PrivateKey {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.privateKey
}

func (k *RsaSigningKeys) GetPublicKey() *rsa.PublicKey {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.publicKey
}

func (k *RsaSigningKeys) GetKeyID() string {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.keyID
}

func (k *RsaSigningKeys) GetKeyVersion() int {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.keyVersion
}

func (k *RsaSigningKeys) GetPublicKeyPEM() (string, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	if k.publicKey == nil {
		return "", fmt.Errorf("public key not initialized")
	}

	pubKeyBytes, err := x509.MarshalPKIXPublicKey(k.publicKey)
	if err != nil {
		return "", err
	}

	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	}
	return string(pem.EncodeToMemory(pemBlock)), nil
}

func (k *RsaSigningKeys) GetJWKS(ctx context.Context) (map[string]interface{}, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	if k.publicKey == nil {
		return nil, fmt.Errorf("public key not initialized")
	}

	pubKeyBytes, err := x509.MarshalPKIXPublicKey(k.publicKey)
	if err != nil {
		return nil, err
	}

	// RFC 7517 §4.7: x5c values are base64-encoded (standard, not URL)
	// DER-encoded certificates — NOT PEM text. No line breaks.
	x5c := base64.StdEncoding.EncodeToString(pubKeyBytes)

	// Extract modulus and exponent for JWK
	n := k.publicKey.N
	e := k.publicKey.E

	// Base64URL encode n and e
	nBytes := n.Bytes()
	eBytes := big.NewInt(int64(e)).Bytes()

	jwk := map[string]interface{}{
		"kty": "RSA",
		"use": "sig",
		"kid": k.keyID,
		"alg": "RS256",
		"n":   base64.RawURLEncoding.EncodeToString(nBytes),
		"e":   base64.RawURLEncoding.EncodeToString(eBytes),
		"x5c": []string{x5c},
	}

	return map[string]interface{}{
		"keys": []interface{}{jwk},
	}, nil
}

func (k *RsaSigningKeys) RotateKeys(ctx context.Context) error {
	// Generate new key pair
	err := k.generateNewKeyPair()
	if err != nil {
		return err
	}

	// Store new private key in secret manager
	privateKeyPEM, err := k.privateKeyToPEM()
	if err != nil {
		return err
	}

	err = k.secretManager.SetSecret(ctx, "jwt/private_key", privateKeyPEM)
	if err != nil {
		// Log error but don't fail rotation
		fmt.Printf("failed to store new private key in secret manager: %v\n", err)
	}

	// Update key ID with version
	k.mu.Lock()
	k.keyID = fmt.Sprintf("bhukkad-identity-key-%d", k.keyVersion)
	k.mu.Unlock()

	return nil
}

func (k *RsaSigningKeys) privateKeyToPEM() (string, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	if k.privateKey == nil {
		return "", fmt.Errorf("private key not initialized")
	}

	privateKeyBytes := x509.MarshalPKCS1PrivateKey(k.privateKey)
	pemBlock := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	}
	return string(pem.EncodeToMemory(pemBlock)), nil
}

func parseRSAPrivateKeyFromPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8 format
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA private key")
		}
		return rsaKey, nil
	}
	return privateKey, nil
}
