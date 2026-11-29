package aws

import (
	"context"
	"fmt"
)


// IdentityAwsService provides AWS integrations for the identity service.
// It provides S3 for customer profile images, Secrets Manager for JWT/API
// secrets, and KMS for password/token encryption.
type IdentityAwsService struct {
	s3Client       S3Client
	secretsManager SecretsManagerClient
	kmsClient      KmsClient
	awsRegion      string
}

// NewIdentityAwsService creates a new IdentityAwsService.
func NewIdentityAwsService(s3Client S3Client, secretsManager SecretsManagerClient, kmsClient KmsClient, awsRegion string) *IdentityAwsService {
	return &IdentityAwsService{
		s3Client:       s3Client,
		secretsManager: secretsManager,
		kmsClient:      kmsClient,
		awsRegion:      awsRegion,
	}
}

// S3Client is an interface for AWS S3 operations.
type S3Client interface {
	PutObject(ctx context.Context, bucket, key string, contentType string, data []byte) error
	GetObject(ctx context.Context, bucket, key string) ([]byte, error)
	DeleteObject(ctx context.Context, bucket, key string) error
}

// SecretsManagerClient is an interface for AWS Secrets Manager operations.
type SecretsManagerClient interface {
	GetSecretValue(ctx context.Context, secretName string) (string, error)
	PutSecretValue(ctx context.Context, secretName, secretValue string) error
}

// KmsClient is an interface for AWS KMS operations.
type KmsClient interface {
	Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error)
	Decrypt(ctx context.Context, ciphertext []byte) ([]byte, error)
}

// UploadProfileImage uploads a customer profile image to S3.
func (s *IdentityAwsService) UploadProfileImage(ctx context.Context, customerID string, imageData []byte, contentType string) error {
	key := fmt.Sprintf("customer-avatars/%s.jpg", customerID)
	return s.s3Client.PutObject(ctx, s.awsRegion, key, contentType, imageData)
}

// GetProfileImage retrieves a customer profile image from S3.
func (s *IdentityAwsService) GetProfileImage(ctx context.Context, customerID string) ([]byte, error) {
	key := fmt.Sprintf("customer-avatars/%s.jpg", customerID)
	return s.s3Client.GetObject(ctx, s.awsRegion, key)
}

// DeleteProfileImage deletes a customer profile image from S3.
func (s *IdentityAwsService) DeleteProfileImage(ctx context.Context, customerID string) error {
	key := fmt.Sprintf("customer-avatars/%s.jpg", customerID)
	return s.s3Client.DeleteObject(ctx, s.awsRegion, key)
}

// GetSecret retrieves a secret from AWS Secrets Manager.
func (s *IdentityAwsService) GetSecret(ctx context.Context, secretName string) (string, error) {
	return s.secretsManager.GetSecretValue(ctx, secretName)
}

// StoreSecret stores a secret in AWS Secrets Manager.
func (s *IdentityAwsService) StoreSecret(ctx context.Context, secretName, secretValue string) error {
	return s.secretsManager.PutSecretValue(ctx, secretName, secretValue)
}

// EncryptPassword encrypts a plaintext password using AWS KMS.
func (s *IdentityAwsService) EncryptPassword(ctx context.Context, plaintextPassword string) ([]byte, error) {
	return s.kmsClient.Encrypt(ctx, s.awsRegion, []byte(plaintextPassword))
}

// DecryptPassword decrypts a ciphertext password using AWS KMS.
func (s *IdentityAwsService) DecryptPassword(ctx context.Context, ciphertext []byte) ([]byte, error) {
	return s.kmsClient.Decrypt(ctx, ciphertext)
}
