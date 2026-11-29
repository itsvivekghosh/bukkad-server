package config

// JwtSigningKeyConfig holds configuration for identity's RS256 signing
// keypair provisioning (ADR-004 step 1: identity issues access tokens with
// RS256 + kid and serves the JWKS).
//
// Provisioning order is env-first:
//   1. PrivateKeyPem — inline PKCS#8 PEM (env JWT_PRIVATE_KEY_PEM; preferred
//      in production, one shared key across replicas)
//   2. PrivateKeyPath — a PEM file (env JWT_PRIVATE_KEY_PATH; e.g. a k8s
//      Secret volume mount)
//   3. KeyDir — auto-generated keypair persisted as private-key.pem under
//      this directory (env JWT_RSA_KEY_DIR; dev convenience so restarts keep
//      the same key and the JWKS stays stable). Production must NOT rely on
//      this: the key is missing in prod unless env/files are provided → boot
//      fails fast.
type JwtSigningKeyConfig struct {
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
func (c *JwtSigningKeyConfig) ApplyDefaults() {
	if c.KeyDir == "" {
		c.KeyDir = "/home/bhukkad/.bhukkad/rsa-keys"
	}
}

// NeedsStrict checks if the config requires strict (production) mode.
// In prod/staging, when neither PEM env nor file is present the bean refuses
// to boot — silently generating a per-replica ephemeral key in production
// would make every replica sign with a different key and break JWKS
// verification fleet-wide.
func (c *JwtSigningKeyConfig) NeedsStrict() bool {
	return c.PrivateKeyPem == "" && c.PrivateKeyPath == ""
}
