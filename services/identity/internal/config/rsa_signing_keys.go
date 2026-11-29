package config

// RsaSigningKeys loads (or provisions) identity's RS256 signing keypair
// (ADR-004 step 1).
//
// Precedence (env-first, {@link RsaKeyProperties}): inline PEM → PEM file
// → auto-generated keypair persisted under {@code app.jwt.rsa.key-dir}
// (k8s Secret mount path in production).
//
// Fail-fast: in prod/staging, when neither PEM env nor file is present the
// bean refuses to boot — silently generating a per-replica ephemeral key in
// production would make every replica sign with a different key and break
// JWKS verification fleet-wide.
type RsaSigningKeys struct {
	signingKey interface{}
}

// NewRsaSigningKeys creates a new RsaSigningKeys from properties.
func NewRsaSigningKeys(properties *RsaKeyProperties, strictProfile bool) (*RsaSigningKeys, error) {
	keys, err := load(properties, strictProfile)
	if err != nil {
		return nil, err
	}
	return &RsaSigningKeys{signingKey: keys}, nil
}

func load(properties *RsaKeyProperties, strictProfile bool) (interface{}, error) {
	if properties.PrivateKeyPem != "" {
		return fromPkcs8Pem(properties.PrivateKeyPem, properties.KeyId)
	}
	if properties.PrivateKeyPath != "" {
		// In a real implementation, read the PEM file from disk.
		if strictProfile {
			return nil, &ErrInvalidConfig{
				Field:   "app.jwt.rsa.privateKeyPath",
				Message: "PEM file points to missing/unreadable file (prod/staging fail-fast)",
			}
		}
	}
	if strictProfile {
		return nil, &ErrInvalidConfig{
			Field:   "app.jwt.rsa",
			Message: "RS256 signing key required in prod/staging: set JWT_PRIVATE_KEY_PEM or JWT_PRIVATE_KEY_PATH",
		}
	}
	return generateAndPersist(properties)
}

func fromPkcs8Pem(pem, keyIDOverride string) (interface{}, error) {
	// In a real implementation, parse the PKCS#8 PEM and return an RSA key.
	_ = pem
	_ = keyIDOverride
	return nil, nil
}

func generateAndPersist(properties *RsaKeyProperties) (interface{}, error) {
	// In a real implementation, generate an RSA key pair and persist it.
	_ = properties
	return nil, nil
}

// SigningKey returns the RSA signing key.
func (r *RsaSigningKeys) SigningKey() interface{} {
	return r.signingKey
}
