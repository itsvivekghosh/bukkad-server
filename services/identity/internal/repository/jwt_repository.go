package repository

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"

	"github.com/jackc/pgx/v5/pgxpool"
)

type JWTRepository struct {
	db          *pgxpool.Pool
	privateKey  *rsa.PrivateKey
	publicKey   *rsa.PublicKey
	keyID       string
}

func NewJWTRepository(db *pgxpool.Pool) *JWTRepository {
	return &JWTRepository{db: db}
}

func (r *JWTRepository) InitRSAKeys() error {
	privateKey, err := rsa.GenerateKey(nil, 2048)
	if err != nil {
		return err
	}
	r.privateKey = privateKey
	r.publicKey = &privateKey.PublicKey
	r.keyID = "bhukkad-identity-key-1"
	return nil
}

func (r *JWTRepository) GetPrivateKey() *rsa.PrivateKey {
	return r.privateKey
}

func (r *JWTRepository) GetPublicKey() *rsa.PublicKey {
	return r.publicKey
}

func (r *JWTRepository) GetKeyID() string {
	return r.keyID
}

func (r *JWTRepository) InitializeKeys(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, keyID string) {
	r.privateKey = privateKey
	r.publicKey = publicKey
	r.keyID = keyID
}

func (r *JWTRepository) GetPublicKeyPEM() (string, error) {
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(r.publicKey)
	if err != nil {
		return "", err
	}
	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	}
	return string(pem.EncodeToMemory(pemBlock)), nil
}

func (r *JWTRepository) RotateKeys(ctx context.Context) error {
	return r.InitRSAKeys()
}

func (r *JWTRepository) GetJWKS(ctx context.Context) (map[string]interface{}, error) {
	if r.publicKey == nil {
		return nil, nil
	}

	pubKeyBytes, err := x509.MarshalPKIXPublicKey(r.publicKey)
	if err != nil {
		return nil, err
	}
	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	}
	pemStr := string(pem.EncodeToMemory(pemBlock))

	n := r.publicKey.N
	e := r.publicKey.E

	jwks := map[string]interface{}{
		"keys": []map[string]interface{}{
			{
				"kty": "RSA",
				"use": "sig",
				"kid": r.keyID,
				"alg": "RS256",
				"n":   base64.RawURLEncoding.EncodeToString(n.Bytes()),
				"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(e)).Bytes()),
				"x5c": []string{pemStr},
			},
		},
	}
	return jwks, nil
}