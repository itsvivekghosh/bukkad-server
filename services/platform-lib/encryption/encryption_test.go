package encryption

import (
	"testing"
)

func TestEncryptionService_EncryptDecrypt(t *testing.T) {
	key := make([]byte, 32)
	service, err := NewEncryptionService(key)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	plaintext := []byte("test data")
	ciphertext, err := service.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	decrypted, err := service.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("failed to decrypt: %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Fatalf("decrypted data mismatch: expected %s, got %s", plaintext, decrypted)
	}
}

func TestEncryptionService_EmptyData(t *testing.T) {
	key := make([]byte, 32)
	service, err := NewEncryptionService(key)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	ciphertext, err := service.Encrypt([]byte{})
	if err != nil {
		t.Fatalf("failed to encrypt empty: %v", err)
	}

	decrypted, err := service.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("failed to decrypt empty: %v", err)
	}

	if len(decrypted) != 0 {
		t.Fatalf("expected empty decrypted, got %v", decrypted)
	}
}

func TestHashSHA256(t *testing.T) {
	hash := HashSHA256([]byte("test"))
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if hash != HashSHA256([]byte("test")) {
		t.Fatal("hash not deterministic")
	}
}

func TestEncryptionService_InvalidKeySize(t *testing.T) {
	_, err := NewEncryptionService([]byte("short"))
	if err == nil {
		t.Fatal("expected error for invalid key size")
	}
}