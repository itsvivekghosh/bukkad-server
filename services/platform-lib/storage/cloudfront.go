package storage

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

// CloudFrontConfig holds CloudFront signing configuration.
type CloudFrontConfig struct {
	DistributionDomain string        `json:"distribution_domain"`
	KeyPairID          string        `json:"key_pair_id"`
	PrivateKeyPEM      string        `json:"private_key_pem"`
	ExpiresIn          time.Duration `json:"expires_in"`
}

// CloudFrontSigner generates signed CloudFront URLs using a key pair.
type CloudFrontSigner struct {
	cfg        CloudFrontConfig
	privateKey *rsa.PrivateKey
}

// NewCloudFrontSigner creates a signer from config.
func NewCloudFrontSigner(cfg CloudFrontConfig) (*CloudFrontSigner, error) {
	if cfg.DistributionDomain == "" || cfg.KeyPairID == "" || cfg.PrivateKeyPEM == "" {
		return nil, errors.New("cloudfront: domain, key pair id and private key are required")
	}
	block, _ := pem.Decode([]byte(cfg.PrivateKeyPEM))
	if block == nil {
		return nil, errors.New("cloudfront: invalid private key PEM")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// try PKCS1
		if k, e2 := x509.ParsePKCS1PrivateKey(block.Bytes); e2 == nil {
			key = k
		} else {
			return nil, fmt.Errorf("cloudfront: parse private key: %w", err)
		}
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("cloudfront: private key is not RSA")
	}
	if cfg.ExpiresIn <= 0 {
		cfg.ExpiresIn = time.Hour
	}
	return &CloudFrontSigner{cfg: cfg, privateKey: rsaKey}, nil
}

// SignURL returns a signed CloudFront URL valid for the configured duration.
func (s *CloudFrontSigner) SignURL(resourcePath string) (string, error) {
	if !strings.HasPrefix(resourcePath, "/") {
		resourcePath = "/" + resourcePath
	}
	expires := time.Now().Add(s.cfg.ExpiresIn).Unix()

	policy := map[string]interface{}{
		"Statement": []map[string]interface{}{
			{
				"Resource":   fmt.Sprintf("%s%s", s.cfg.DistributionDomain, resourcePath),
				"Condition": map[string]interface{}{
					"DateLessThan": map[string]int64{"AWS:EpochTime": expires},
				},
			},
		},
	}
	policyJSON, err := json.Marshal(policy)
	if err != nil {
		return "", err
	}

	// CloudFront canned policy: base64 the policy, then sign SHA1 of the base64 policy.
	b64Policy := base64.StdEncoding.EncodeToString(policyJSON)
	hashed := sha1.Sum([]byte(b64Policy))
	sig, err := rsa.SignPKCS1v15(rand.Reader, s.privateKey, crypto.SHA1, hashed[:])
	if err != nil {
		return "", err
	}
	b64Sig := base64.StdEncoding.EncodeToString(sig)

	sep := "?"
	if strings.Contains(resourcePath, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%s%sPolicy=%s&KeyPairId=%s&Signature=%s",
		s.cfg.DistributionDomain, resourcePath, sep,
		b64Policy, s.cfg.KeyPairID, b64Sig), nil
}