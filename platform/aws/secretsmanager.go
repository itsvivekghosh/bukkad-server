package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
)

// SecretsManagerClient defines the interface for AWS Secrets Manager operations
type SecretsManagerClient interface {
	CreateSecret(ctx context.Context, name, secretString string) (string, error)
	GetSecretValue(ctx context.Context, secretID string) (string, error)
	PutSecretValue(ctx context.Context, secretID, secretString string) error
	DeleteSecret(ctx context.Context, secretID string) error
	ListSecrets(ctx context.Context, maxResults int32) ([]types.SecretListEntry, error)
}

// secretsManagerClientImpl implements SecretsManagerClient using AWS SDK v2
type secretsManagerClientImpl struct {
	client *secretsmanager.Client
}

// NewSecretsManagerClient creates a new Secrets Manager client
func NewSecretsManagerClient(cfg aws.Config) SecretsManagerClient {
	return &secretsManagerClientImpl{
		client: secretsmanager.NewFromConfig(cfg),
	}
}

func (c *secretsManagerClientImpl) CreateSecret(ctx context.Context, name, secretString string) (string, error) {
	output, err := c.client.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
		Name:         aws.String(name),
		SecretString: aws.String(secretString),
	})
	if err != nil {
		return "", err
	}
	return *output.ARN, nil
}

func (c *secretsManagerClientImpl) GetSecretValue(ctx context.Context, secretID string) (string, error) {
	output, err := c.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return "", err
	}
	if output.SecretString != nil {
		return *output.SecretString, nil
	}
	return "", nil
}

func (c *secretsManagerClientImpl) PutSecretValue(ctx context.Context, secretID, secretString string) error {
	_, err := c.client.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(secretID),
		SecretString: aws.String(secretString),
	})
	return err
}

func (c *secretsManagerClientImpl) DeleteSecret(ctx context.Context, secretID string) error {
	_, err := c.client.DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{
		SecretId: aws.String(secretID),
	})
	return err
}

func (c *secretsManagerClientImpl) ListSecrets(ctx context.Context, maxResults int32) ([]types.SecretListEntry, error) {
	var secrets []types.SecretListEntry
	paginator := secretsmanager.NewListSecretsPaginator(c.client, &secretsmanager.ListSecretsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		secrets = append(secrets, output.SecretList...)
	}
	return secrets, nil
}
