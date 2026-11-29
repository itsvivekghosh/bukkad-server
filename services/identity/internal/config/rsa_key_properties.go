package config

// RsaKeyProperties holds RS256 signing-key provisioning configuration for
// identity (ADR-004 step 1: identity issues access tokens with RS256 + kid
// and serves the JWKS).
type RsaKeyProperties struct {
	// PrivateKeyPem is inline PKCS#8 PEM (highest precedence).
	PrivateKeyPem string `yaml:"privateKeyPem"`
	// PrivateKeyPath is a PEM file path (second precedence).
	PrivateKeyPath string `yaml:"privateKeyPath"`
	// KeyDir is the persistence directory for the dev auto-generated key.
	KeyDir string `yaml:"keyDir"`
	// KeyId is an optional stable kid override; defaults to the RFC 7638
	// thumbprint of the public key (stable per key).
	KeyId string `yaml:"keyId"`
}

// ApplyDefaults applies default values for unset fields.
func (c *RsaKeyProperties) ApplyDefaults() {
	if c.KeyDir == "" {
		c.KeyDir = "/home/bhukkad/.bhukkad/rsa-keys"
	}
}

// NeedsStrict returns true if the config requires strict (production) mode.
// In prod/staging, when neither PEM env nor file is present the bean refuses
// to boot.
func (c *RsaKeyProperties) NeedsStrict() bool {
	return c.PrivateKeyPem == "" && c.PrivateKeyPath == ""
}
