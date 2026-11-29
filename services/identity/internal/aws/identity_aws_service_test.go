package aws

import (
	"context"
	"errors"
	"testing"
)

// MockS3Client is a mock implementation of S3Client for testing.
type MockS3Client struct {
	objects map[string][]byte
}

func NewMockS3Client() *MockS3Client {
	return &MockS3Client{objects: make(map[string][]byte)}
}

func (m *MockS3Client) PutObject(ctx context.Context, bucket, key string, contentType string, data []byte) error {
	m.objects[key] = data
	return nil
}

func (m *MockS3Client) GetObject(ctx context.Context, bucket, key string) ([]byte, error) {
	data, ok := m.objects[key]
	if !ok {
		return nil, errors.New("object not found")
	}
	return data, nil
}

func (m *MockS3Client) DeleteObject(ctx context.Context, bucket, key string) error {
	delete(m.objects, key)
	return nil
}

// MockSecretsManagerClient is a mock implementation of SecretsManagerClient for testing.
type MockSecretsManagerClient struct {
	secrets map[string]string
}

func NewMockSecretsManagerClient() *MockSecretsManagerClient {
	return &MockSecretsManagerClient{secrets: make(map[string]string)}
}

func (m *MockSecretsManagerClient) GetSecretValue(ctx context.Context, secretName string) (string, error) {
	val, ok := m.secrets[secretName]
	if !ok {
		return "", errors.New("secret not found")
	}
	return val, nil
}

func (m *MockSecretsManagerClient) PutSecretValue(ctx context.Context, secretName, secretValue string) error {
	m.secrets[secretName] = secretValue
	return nil
}

// MockKmsClient is a mock implementation of KmsClient for testing.
type MockKmsClient struct {
	encrypted map[string][]byte
}

func NewMockKmsClient() *MockKmsClient {
	return &MockKmsClient{encrypted: make(map[string][]byte)}
}

func (m *MockKmsClient) Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error) {
	encrypted := append([]byte("encrypted:"), plaintext...)
	m.encrypted[string(plaintext)] = encrypted
	return encrypted, nil
}

func (m *MockKmsClient) Decrypt(ctx context.Context, ciphertext []byte) ([]byte, error) {
	for plaintext, enc := range m.encrypted {
		if string(ciphertext) == string(enc) {
			return []byte(plaintext), nil
		}
	}
	return nil, errors.New("ciphertext not found")
}

var _ = errors.New

func TestIdentityAwsService_UploadGetDeleteProfileImage(t *testing.T) {
	s3Client := NewMockS3Client()
	svc := NewIdentityAwsService(s3Client, nil, nil, "us-east-1")

	ctx := context.Background()

	// Upload
	imageData := []byte("fake-image-data")
	err := svc.UploadProfileImage(ctx, "customer-123", imageData, "image/jpeg")
	if err != nil {
		t.Fatalf("failed to upload profile image: %v", err)
	}

	// Get
	retrieved, err := svc.GetProfileImage(ctx, "customer-123")
	if err != nil {
		t.Fatalf("failed to get profile image: %v", err)
	}
	if string(retrieved) != string(imageData) {
		t.Fatalf("expected %s, got %s", string(imageData), string(retrieved))
	}

	// Delete
	err = svc.DeleteProfileImage(ctx, "customer-123")
	if err != nil {
		t.Fatalf("failed to delete profile image: %v", err)
	}

	// Verify deleted
	_, err = svc.GetProfileImage(ctx, "customer-123")
	if err == nil {
		t.Fatal("expected error for deleted image")
	}
}

func TestIdentityAwsService_SecretManager(t *testing.T) {
	secretsManager := NewMockSecretsManagerClient()
	svc := NewIdentityAwsService(nil, secretsManager, nil, "us-east-1")

	ctx := context.Background()

	// Store
	err := svc.StoreSecret(ctx, "my-secret", "secret-value")
	if err != nil {
		t.Fatalf("failed to store secret: %v", err)
	}

	// Get
	val, err := svc.GetSecret(ctx, "my-secret")
	if err != nil {
		t.Fatalf("failed to get secret: %v", err)
	}
	if val != "secret-value" {
		t.Fatalf("expected secret-value, got %s", val)
	}

	// Get non-existent
	_, err = svc.GetSecret(ctx, "non-existent")
	if err == nil {
		t.Fatal("expected error for non-existent secret")
	}
}

func TestIdentityAwsService_KMS(t *testing.T) {
	kmsClient := NewMockKmsClient()
	svc := NewIdentityAwsService(nil, nil, kmsClient, "us-east-1")

	ctx := context.Background()

	// Encrypt
	plaintext := "my-password"
	encrypted, err := svc.EncryptPassword(ctx, plaintext)
	if err != nil {
		t.Fatalf("failed to encrypt password: %v", err)
	}

	// Decrypt
	decrypted, err := svc.DecryptPassword(ctx, encrypted)
	if err != nil {
		t.Fatalf("failed to decrypt password: %v", err)
	}
	if string(decrypted) != plaintext {
		t.Fatalf("expected %s, got %s", plaintext, string(decrypted))
	}
}
