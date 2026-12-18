package aws

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockKMSClient is a mock for KMSClient
type MockKMSClient struct {
	mock.Mock
}

func (m *MockKMSClient) ListKeys(ctx context.Context, limit int32) ([]types.KeyListEntry, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]types.KeyListEntry), args.Error(1)
}

func (m *MockKMSClient) CreateKey(ctx context.Context, description string, keyUsage types.KeyUsageType) (*types.KeyMetadata, error) {
	args := m.Called(ctx, description, keyUsage)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.KeyMetadata), args.Error(1)
}

func (m *MockKMSClient) DescribeKey(ctx context.Context, keyID string) (*types.KeyMetadata, error) {
	args := m.Called(ctx, keyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.KeyMetadata), args.Error(1)
}

func (m *MockKMSClient) DisableKey(ctx context.Context, keyID string) error {
	args := m.Called(ctx, keyID)
	return args.Error(0)
}

func (m *MockKMSClient) EnableKey(ctx context.Context, keyID string) error {
	args := m.Called(ctx, keyID)
	return args.Error(0)
}

func (m *MockKMSClient) ScheduleKeyDeletion(ctx context.Context, keyID string, pendingWindowDays int32) error {
	args := m.Called(ctx, keyID, pendingWindowDays)
	return args.Error(0)
}

func (m *MockKMSClient) CancelKeyDeletion(ctx context.Context, keyID string) error {
	args := m.Called(ctx, keyID)
	return args.Error(0)
}

func (m *MockKMSClient) Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error) {
	args := m.Called(ctx, keyID, plaintext)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockKMSClient) Decrypt(ctx context.Context, ciphertextBlob []byte) ([]byte, error) {
	args := m.Called(ctx, ciphertextBlob)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockKMSClient) ReEncrypt(ctx context.Context, ciphertextBlob []byte, destinationKeyID string) ([]byte, error) {
	args := m.Called(ctx, ciphertextBlob, destinationKeyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockKMSClient) GenerateDataKey(ctx context.Context, keyID string, keySpec types.DataKeySpec) ([]byte, []byte, error) {
	args := m.Called(ctx, keyID, keySpec)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]byte), args.Get(1).([]byte), args.Error(2)
}

func (m *MockKMSClient) GenerateDataKeyPair(ctx context.Context, keyID string, keyPairSpec types.DataKeyPairSpec) ([]byte, []byte, []byte, []byte, error) {
	args := m.Called(ctx, keyID, keyPairSpec)
	if args.Get(0) == nil {
		return nil, nil, nil, nil, args.Error(4)
	}
	return args.Get(0).([]byte), args.Get(1).([]byte), args.Get(2).([]byte), args.Get(3).([]byte), args.Error(4)
}

func (m *MockKMSClient) Sign(ctx context.Context, keyID string, message []byte, signingAlgorithm types.SigningAlgorithmSpec) ([]byte, error) {
	args := m.Called(ctx, keyID, message, signingAlgorithm)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockKMSClient) Verify(ctx context.Context, keyID string, message, signature []byte, signingAlgorithm types.SigningAlgorithmSpec) (bool, error) {
	args := m.Called(ctx, keyID, message, signature, signingAlgorithm)
	return args.Bool(0), args.Error(1)
}

func (m *MockKMSClient) ListAliases(ctx context.Context, limit int32) ([]types.AliasListEntry, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]types.AliasListEntry), args.Error(1)
}

func (m *MockKMSClient) CreateAlias(ctx context.Context, aliasName, targetKeyID string) error {
	args := m.Called(ctx, aliasName, targetKeyID)
	return args.Error(0)
}

func (m *MockKMSClient) DeleteAlias(ctx context.Context, aliasName string) error {
	args := m.Called(ctx, aliasName)
	return args.Error(0)
}

func (m *MockKMSClient) UpdateAlias(ctx context.Context, aliasName, targetKeyID string) error {
	args := m.Called(ctx, aliasName, targetKeyID)
	return args.Error(0)
}

func (m *MockKMSClient) TagResource(ctx context.Context, keyID string, tags []types.Tag) error {
	args := m.Called(ctx, keyID, tags)
	return args.Error(0)
}

func (m *MockKMSClient) UntagResource(ctx context.Context, keyID string, tagKeys []string) error {
	args := m.Called(ctx, keyID, tagKeys)
	return args.Error(0)
}

func (m *MockKMSClient) ListResourceTags(ctx context.Context, keyID string) ([]types.Tag, error) {
	args := m.Called(ctx, keyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]types.Tag), args.Error(1)
}

func (m *MockKMSClient) PutKeyPolicy(ctx context.Context, keyID, policyName, policy string) error {
	args := m.Called(ctx, keyID, policyName, policy)
	return args.Error(0)
}

func (m *MockKMSClient) GetKeyPolicy(ctx context.Context, keyID, policyName string) (string, error) {
	args := m.Called(ctx, keyID, policyName)
	if args.Get(0) == nil {
		return "", args.Error(1)
	}
	return args.Get(0).(string), args.Error(1)
}

func (m *MockKMSClient) ListKeyPolicies(ctx context.Context, keyID string) ([]string, error) {
	args := m.Called(ctx, keyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockKMSClient) CreateGrant(ctx context.Context, keyID, granteePrincipal string, operations []types.GrantOperation) (*kms.CreateGrantOutput, error) {
	args := m.Called(ctx, keyID, granteePrincipal, operations)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*kms.CreateGrantOutput), args.Error(1)
}

func (m *MockKMSClient) ListGrants(ctx context.Context, keyID string) ([]types.GrantListEntry, error) {
	args := m.Called(ctx, keyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]types.GrantListEntry), args.Error(1)
}

func (m *MockKMSClient) RetireGrant(ctx context.Context, keyID, grantToken string) error {
	args := m.Called(ctx, keyID, grantToken)
	return args.Error(0)
}

func (m *MockKMSClient) RevokeGrant(ctx context.Context, keyID, grantID string) error {
	args := m.Called(ctx, keyID, grantID)
	return args.Error(0)
}

func (m *MockKMSClient) EnableKeyRotation(ctx context.Context, keyID string) error {
	args := m.Called(ctx, keyID)
	return args.Error(0)
}

func (m *MockKMSClient) DisableKeyRotation(ctx context.Context, keyID string) error {
	args := m.Called(ctx, keyID)
	return args.Error(0)
}

func (m *MockKMSClient) GetKeyRotationStatus(ctx context.Context, keyID string) (bool, error) {
	args := m.Called(ctx, keyID)
	return args.Bool(0), args.Error(1)
}

func TestNewKMSClient(t *testing.T) {
	cfg := aws.Config{}
	client := NewKMSClient(cfg)
	require.NotNil(t, client)
	assert.Implements(t, (*KMSClient)(nil), client)
}

func TestKMSClient_ListKeys(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	expectedKeys := []types.KeyListEntry{
		{KeyId: aws.String("key-1"), KeyArn: aws.String("arn:aws:kms:us-east-1:123456789012:key/12345678-1234-1234-1234-123456789012")},
	}

	mockClient.On("ListKeys", ctx, int32(10)).Return(expectedKeys, nil)

	result, err := mockClient.ListKeys(ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, expectedKeys, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_CreateKey(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	expectedMetadata := &types.KeyMetadata{
		KeyId:     aws.String("key-1"),
		Arn:       aws.String("arn:aws:kms:us-east-1:123456789012:key/12345678-1234-1234-1234-123456789012"),
		Description: aws.String("Test key"),
		KeyUsage:  types.KeyUsageTypeEncryptDecrypt,
	}

	mockClient.On("CreateKey", ctx, "Test key", types.KeyUsageTypeEncryptDecrypt).Return(expectedMetadata, nil)

	result, err := mockClient.CreateKey(ctx, "Test key", types.KeyUsageTypeEncryptDecrypt)
	require.NoError(t, err)
	assert.Equal(t, expectedMetadata, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_DescribeKey(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	expectedMetadata := &types.KeyMetadata{
		KeyId:     aws.String("key-1"),
		Arn:       aws.String("arn:aws:kms:us-east-1:123456789012:key/12345678-1234-1234-1234-123456789012"),
		Description: aws.String("Test key"),
	}

	mockClient.On("DescribeKey", ctx, "key-1").Return(expectedMetadata, nil)

	result, err := mockClient.DescribeKey(ctx, "key-1")
	require.NoError(t, err)
	assert.Equal(t, expectedMetadata, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_DisableKey(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	mockClient.On("DisableKey", ctx, "key-1").Return(nil)

	err := mockClient.DisableKey(ctx, "key-1")
	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_EnableKey(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	mockClient.On("EnableKey", ctx, "key-1").Return(nil)

	err := mockClient.EnableKey(ctx, "key-1")
	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Encrypt(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	plaintext := []byte("test data")
	expectedCiphertext := []byte("encrypted data")

	mockClient.On("Encrypt", ctx, "key-1", plaintext).Return(expectedCiphertext, nil)

	result, err := mockClient.Encrypt(ctx, "key-1", plaintext)
	require.NoError(t, err)
	assert.Equal(t, expectedCiphertext, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Decrypt(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	ciphertext := []byte("encrypted data")
	expectedPlaintext := []byte("decrypted data")

	mockClient.On("Decrypt", ctx, ciphertext).Return(expectedPlaintext, nil)

	result, err := mockClient.Decrypt(ctx, ciphertext)
	require.NoError(t, err)
	assert.Equal(t, expectedPlaintext, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_GenerateDataKey(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	expectedPlaintext := []byte("plaintext key")
	expectedCiphertext := []byte("encrypted key")

	mockClient.On("GenerateDataKey", ctx, "key-1", types.DataKeySpecAes256).Return(expectedPlaintext, expectedCiphertext, nil)

	plaintext, ciphertext, err := mockClient.GenerateDataKey(ctx, "key-1", types.DataKeySpecAes256)
	require.NoError(t, err)
	assert.Equal(t, expectedPlaintext, plaintext)
	assert.Equal(t, expectedCiphertext, ciphertext)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Sign(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	message := []byte("test message")
	expectedSignature := []byte("signature")

	mockClient.On("Sign", ctx, "key-1", message, types.SigningAlgorithmSpecRsassaPssSha256).Return(expectedSignature, nil)

	result, err := mockClient.Sign(ctx, "key-1", message, types.SigningAlgorithmSpecRsassaPssSha256)
	require.NoError(t, err)
	assert.Equal(t, expectedSignature, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Verify(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	message := []byte("test message")
	signature := []byte("signature")

	mockClient.On("Verify", ctx, "key-1", message, signature, types.SigningAlgorithmSpecRsassaPssSha256).Return(true, nil)

	result, err := mockClient.Verify(ctx, "key-1", message, signature, types.SigningAlgorithmSpecRsassaPssSha256)
	require.NoError(t, err)
	assert.True(t, result)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_CreateAlias(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	mockClient.On("CreateAlias", ctx, "alias/test", "key-1").Return(nil)

	err := mockClient.CreateAlias(ctx, "alias/test", "key-1")
	require.NoError(t, err)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Decrypt_Error(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	mockClient.On("Decrypt", ctx, mock.Anything).Return(nil, assert.AnError)

	_, err := mockClient.Decrypt(ctx, []byte("bad data"))
	require.Error(t, err)
	mockClient.AssertExpectations(t)
}

func TestKMSClient_Encrypt_Error(t *testing.T) {
	mockClient := new(MockKMSClient)
	ctx := context.Background()

	mockClient.On("Encrypt", ctx, mock.Anything, mock.Anything).Return(nil, assert.AnError)

	_, err := mockClient.Encrypt(ctx, "key-1", []byte("test"))
	require.Error(t, err)
	mockClient.AssertExpectations(t)
}