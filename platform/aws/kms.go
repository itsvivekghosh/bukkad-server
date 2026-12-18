package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
)

// KMSClient defines the interface for KMS operations
type KMSClient interface {
	ListKeys(ctx context.Context, limit int32) ([]types.KeyListEntry, error)
	CreateKey(ctx context.Context, description string, keyUsage types.KeyUsageType) (*types.KeyMetadata, error)
	DescribeKey(ctx context.Context, keyID string) (*types.KeyMetadata, error)
	DisableKey(ctx context.Context, keyID string) error
	EnableKey(ctx context.Context, keyID string) error
	ScheduleKeyDeletion(ctx context.Context, keyID string, pendingWindowDays int32) error
	CancelKeyDeletion(ctx context.Context, keyID string) error
	Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error)
	Decrypt(ctx context.Context, ciphertextBlob []byte) ([]byte, error)
	ReEncrypt(ctx context.Context, ciphertextBlob []byte, destinationKeyID string) ([]byte, error)
	GenerateDataKey(ctx context.Context, keyID string, keySpec types.DataKeySpec) (plaintext, ciphertext []byte, err error)
	GenerateDataKeyPair(ctx context.Context, keyID string, keyPairSpec types.DataKeyPairSpec) (plaintextPublicKey, plaintextPrivateKey, ciphertextPublicKey, ciphertextPrivateKey []byte, err error)
	Sign(ctx context.Context, keyID string, message []byte, signingAlgorithm types.SigningAlgorithmSpec) ([]byte, error)
	Verify(ctx context.Context, keyID string, message, signature []byte, signingAlgorithm types.SigningAlgorithmSpec) (bool, error)
	ListAliases(ctx context.Context, limit int32) ([]types.AliasListEntry, error)
	CreateAlias(ctx context.Context, aliasName, targetKeyID string) error
	DeleteAlias(ctx context.Context, aliasName string) error
	UpdateAlias(ctx context.Context, aliasName, targetKeyID string) error
	TagResource(ctx context.Context, keyID string, tags []types.Tag) error
	UntagResource(ctx context.Context, keyID string, tagKeys []string) error
	ListResourceTags(ctx context.Context, keyID string) ([]types.Tag, error)
	PutKeyPolicy(ctx context.Context, keyID, policyName, policy string) error
	GetKeyPolicy(ctx context.Context, keyID, policyName string) (string, error)
	ListKeyPolicies(ctx context.Context, keyID string) ([]string, error)
	CreateGrant(ctx context.Context, keyID, granteePrincipal string, operations []types.GrantOperation) (*kms.CreateGrantOutput, error)
	ListGrants(ctx context.Context, keyID string) ([]types.GrantListEntry, error)
	RetireGrant(ctx context.Context, keyID, grantToken string) error
	RevokeGrant(ctx context.Context, keyID, grantID string) error
	EnableKeyRotation(ctx context.Context, keyID string) error
	DisableKeyRotation(ctx context.Context, keyID string) error
	GetKeyRotationStatus(ctx context.Context, keyID string) (bool, error)
}

// kmsClientImpl implements KMSClient using AWS SDK v2
type kmsClientImpl struct {
	client *kms.Client
}

// NewKMSClient creates a new KMS client
func NewKMSClient(cfg aws.Config) KMSClient {
	return &kmsClientImpl{
		client: kms.NewFromConfig(cfg),
	}
}

func (c *kmsClientImpl) ListKeys(ctx context.Context, limit int32) ([]types.KeyListEntry, error) {
	var keys []types.KeyListEntry
	paginator := kms.NewListKeysPaginator(c.client, &kms.ListKeysInput{Limit: aws.Int32(limit)})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		keys = append(keys, output.Keys...)
	}
	return keys, nil
}

func (c *kmsClientImpl) CreateKey(ctx context.Context, description string, keyUsage types.KeyUsageType) (*types.KeyMetadata, error) {
	output, err := c.client.CreateKey(ctx, &kms.CreateKeyInput{
		Description: aws.String(description),
		KeyUsage:    keyUsage,
	})
	if err != nil {
		return nil, err
	}
	return output.KeyMetadata, nil
}

func (c *kmsClientImpl) DescribeKey(ctx context.Context, keyID string) (*types.KeyMetadata, error) {
	output, err := c.client.DescribeKey(ctx, &kms.DescribeKeyInput{
		KeyId: aws.String(keyID),
	})
	if err != nil {
		return nil, err
	}
	return output.KeyMetadata, nil
}

func (c *kmsClientImpl) DisableKey(ctx context.Context, keyID string) error {
	_, err := c.client.DisableKey(ctx, &kms.DisableKeyInput{
		KeyId: aws.String(keyID),
	})
	return err
}

func (c *kmsClientImpl) EnableKey(ctx context.Context, keyID string) error {
	_, err := c.client.EnableKey(ctx, &kms.EnableKeyInput{
		KeyId: aws.String(keyID),
	})
	return err
}

func (c *kmsClientImpl) ScheduleKeyDeletion(ctx context.Context, keyID string, pendingWindowDays int32) error {
	_, err := c.client.ScheduleKeyDeletion(ctx, &kms.ScheduleKeyDeletionInput{
		KeyId:               aws.String(keyID),
		PendingWindowInDays: aws.Int32(pendingWindowDays),
	})
	return err
}

func (c *kmsClientImpl) CancelKeyDeletion(ctx context.Context, keyID string) error {
	_, err := c.client.CancelKeyDeletion(ctx, &kms.CancelKeyDeletionInput{
		KeyId: aws.String(keyID),
	})
	return err
}

func (c *kmsClientImpl) Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error) {
	output, err := c.client.Encrypt(ctx, &kms.EncryptInput{
		KeyId:     aws.String(keyID),
		Plaintext: plaintext,
	})
	if err != nil {
		return nil, err
	}
	return output.CiphertextBlob, nil
}

func (c *kmsClientImpl) Decrypt(ctx context.Context, ciphertextBlob []byte) ([]byte, error) {
	output, err := c.client.Decrypt(ctx, &kms.DecryptInput{
		CiphertextBlob: ciphertextBlob,
	})
	if err != nil {
		return nil, err
	}
	return output.Plaintext, nil
}

func (c *kmsClientImpl) ReEncrypt(ctx context.Context, ciphertextBlob []byte, destinationKeyID string) ([]byte, error) {
	output, err := c.client.ReEncrypt(ctx, &kms.ReEncryptInput{
		CiphertextBlob:        ciphertextBlob,
		DestinationKeyId:      aws.String(destinationKeyID),
		DestinationEncryptionContext: nil,
	})
	if err != nil {
		return nil, err
	}
	return output.CiphertextBlob, nil
}

func (c *kmsClientImpl) GenerateDataKey(ctx context.Context, keyID string, keySpec types.DataKeySpec) (plaintext, ciphertext []byte, err error) {
	output, err := c.client.GenerateDataKey(ctx, &kms.GenerateDataKeyInput{
		KeyId:   aws.String(keyID),
		KeySpec: keySpec,
	})
	if err != nil {
		return nil, nil, err
	}
	return output.Plaintext, output.CiphertextBlob, nil
}

func (c *kmsClientImpl) GenerateDataKeyPair(ctx context.Context, keyID string, keyPairSpec types.DataKeyPairSpec) (plaintextPublicKey, plaintextPrivateKey, ciphertextPublicKey, ciphertextPrivateKey []byte, err error) {
	output, err := c.client.GenerateDataKeyPair(ctx, &kms.GenerateDataKeyPairInput{
		KeyId:        aws.String(keyID),
		KeyPairSpec:  keyPairSpec,
	})
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return output.PublicKey, output.PrivateKeyPlaintext, output.PublicKey, output.PrivateKeyCiphertextBlob, nil
}

func (c *kmsClientImpl) Sign(ctx context.Context, keyID string, message []byte, signingAlgorithm types.SigningAlgorithmSpec) ([]byte, error) {
	output, err := c.client.Sign(ctx, &kms.SignInput{
		KeyId:            aws.String(keyID),
		Message:          message,
		SigningAlgorithm: signingAlgorithm,
	})
	if err != nil {
		return nil, err
	}
	return output.Signature, nil
}

func (c *kmsClientImpl) Verify(ctx context.Context, keyID string, message, signature []byte, signingAlgorithm types.SigningAlgorithmSpec) (bool, error) {
	output, err := c.client.Verify(ctx, &kms.VerifyInput{
		KeyId:            aws.String(keyID),
		Message:          message,
		Signature:        signature,
		SigningAlgorithm: signingAlgorithm,
	})
	if err != nil {
		return false, err
	}
	return output.KeyId != nil, nil
}

func (c *kmsClientImpl) ListAliases(ctx context.Context, limit int32) ([]types.AliasListEntry, error) {
	var aliases []types.AliasListEntry
	paginator := kms.NewListAliasesPaginator(c.client, &kms.ListAliasesInput{Limit: aws.Int32(limit)})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		aliases = append(aliases, output.Aliases...)
	}
	return aliases, nil
}

func (c *kmsClientImpl) CreateAlias(ctx context.Context, aliasName, targetKeyID string) error {
	_, err := c.client.CreateAlias(ctx, &kms.CreateAliasInput{
		AliasName:   aws.String(aliasName),
		TargetKeyId: aws.String(targetKeyID),
	})
	return err
}

func (c *kmsClientImpl) DeleteAlias(ctx context.Context, aliasName string) error {
	_, err := c.client.DeleteAlias(ctx, &kms.DeleteAliasInput{
		AliasName: aws.String(aliasName),
	})
	return err
}

func (c *kmsClientImpl) UpdateAlias(ctx context.Context, aliasName, targetKeyID string) error {
	_, err := c.client.UpdateAlias(ctx, &kms.UpdateAliasInput{
		AliasName:   aws.String(aliasName),
		TargetKeyId: aws.String(targetKeyID),
	})
	return err
}

func (c *kmsClientImpl) TagResource(ctx context.Context, keyID string, tags []types.Tag) error {
	_, err := c.client.TagResource(ctx, &kms.TagResourceInput{
		KeyId: aws.String(keyID),
		Tags:  tags,
	})
	return err
}

func (c *kmsClientImpl) UntagResource(ctx context.Context, keyID string, tagKeys []string) error {
	_, err := c.client.UntagResource(ctx, &kms.UntagResourceInput{
		KeyId:    aws.String(keyID),
		TagKeys:  tagKeys,
	})
	return err
}

func (c *kmsClientImpl) ListResourceTags(ctx context.Context, keyID string) ([]types.Tag, error) {
	output, err := c.client.ListResourceTags(ctx, &kms.ListResourceTagsInput{
		KeyId: aws.String(keyID),
	})
	if err != nil {
		return nil, err
	}
	return output.Tags, nil
}

func (c *kmsClientImpl) PutKeyPolicy(ctx context.Context, keyID, policyName, policy string) error {
	_, err := c.client.PutKeyPolicy(ctx, &kms.PutKeyPolicyInput{
		KeyId:      aws.String(keyID),
		PolicyName: aws.String(policyName),
		Policy:     aws.String(policy),
	})
	return err
}

func (c *kmsClientImpl) GetKeyPolicy(ctx context.Context, keyID, policyName string) (string, error) {
	output, err := c.client.GetKeyPolicy(ctx, &kms.GetKeyPolicyInput{
		KeyId:      aws.String(keyID),
		PolicyName: aws.String(policyName),
	})
	if err != nil {
		return "", err
	}
	return aws.ToString(output.Policy), nil
}

func (c *kmsClientImpl) ListKeyPolicies(ctx context.Context, keyID string) ([]string, error) {
	output, err := c.client.ListKeyPolicies(ctx, &kms.ListKeyPoliciesInput{
		KeyId: aws.String(keyID),
	})
	if err != nil {
		return nil, err
	}
	return output.PolicyNames, nil
}

func (c *kmsClientImpl) CreateGrant(ctx context.Context, keyID, granteePrincipal string, operations []types.GrantOperation) (*kms.CreateGrantOutput, error) {
	return c.client.CreateGrant(ctx, &kms.CreateGrantInput{
		KeyId:             aws.String(keyID),
		GranteePrincipal:  aws.String(granteePrincipal),
		Operations:        operations,
	})
}

func (c *kmsClientImpl) ListGrants(ctx context.Context, keyID string) ([]types.GrantListEntry, error) {
	var grants []types.GrantListEntry
	paginator := kms.NewListGrantsPaginator(c.client, &kms.ListGrantsInput{
		KeyId: aws.String(keyID),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		grants = append(grants, output.Grants...)
	}
	return grants, nil
}

func (c *kmsClientImpl) RetireGrant(ctx context.Context, keyID, grantToken string) error {
	_, err := c.client.RetireGrant(ctx, &kms.RetireGrantInput{
		KeyId:       aws.String(keyID),
		GrantToken:  aws.String(grantToken),
	})
	return err
}

func (c *kmsClientImpl) RevokeGrant(ctx context.Context, keyID, grantID string) error {
	_, err := c.client.RevokeGrant(ctx, &kms.RevokeGrantInput{
		KeyId:    aws.String(keyID),
		GrantId:  aws.String(grantID),
	})
	return err
}

func (c *kmsClientImpl) EnableKeyRotation(ctx context.Context, keyID string) error {
	_, err := c.client.EnableKeyRotation(ctx, &kms.EnableKeyRotationInput{
		KeyId: aws.String(keyID),
	})
	return err
}

func (c *kmsClientImpl) DisableKeyRotation(ctx context.Context, keyID string) error {
	_, err := c.client.DisableKeyRotation(ctx, &kms.DisableKeyRotationInput{
		KeyId: aws.String(keyID),
	})
	return err
}

func (c *kmsClientImpl) GetKeyRotationStatus(ctx context.Context, keyID string) (bool, error) {
	output, err := c.client.GetKeyRotationStatus(ctx, &kms.GetKeyRotationStatusInput{
		KeyId: aws.String(keyID),
	})
	if err != nil {
		return false, err
	}
	return output.KeyRotationEnabled, nil
}
