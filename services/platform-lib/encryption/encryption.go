package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

// EncryptionService provides encryption utilities.
type EncryptionService struct {
	aesKey []byte
	rsaKey *rsa.PrivateKey
}

// NewEncryptionService creates a new EncryptionService.
func NewEncryptionService(aesKey []byte) (*EncryptionService, error) {
	if len(aesKey) != 16 && len(aesKey) != 24 && len(aesKey) != 32 {
		return nil, fmt.Errorf("AES key must be 16, 24, or 32 bytes")
	}
	return &EncryptionService{aesKey: aesKey}, nil
}

// NewEncryptionServiceWithRSA creates an encryption service with RSA key.
func NewEncryptionServiceWithRSA(rsaKey *rsa.PrivateKey) *EncryptionService {
	return &EncryptionService{rsaKey: rsaKey}
}

// Encrypt encrypts data using AES-GCM.
func (s *EncryptionService) Encrypt(plaintext []byte) (string, error) {
	block, err := aes.NewCipher(s.aesKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts data using AES-GCM.
func (s *EncryptionService) Decrypt(ciphertext string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(s.aesKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// EncryptRSA encrypts data using RSA-OAEP.
func (s *EncryptionService) EncryptRSA(plaintext []byte) (string, error) {
	if s.rsaKey == nil {
		return "", fmt.Errorf("RSA key not configured")
	}
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, &s.rsaKey.PublicKey, plaintext, nil)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptRSA decrypts data using RSA-OAEP.
func (s *EncryptionService) DecryptRSA(ciphertext string) ([]byte, error) {
	if s.rsaKey == nil {
		return nil, fmt.Errorf("RSA key not configured")
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, err
	}
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, s.rsaKey, data, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

// HashSHA256 computes SHA256 hash.
func HashSHA256(data []byte) string {
	hash := sha256.Sum256(data)
	return base64.StdEncoding.EncodeToString(hash[:])
}

// GenerateKeyPair generates an RSA key pair.
func GenerateKeyPair(bits int) (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, bits)
}