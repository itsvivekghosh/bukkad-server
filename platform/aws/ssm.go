package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

// SSMClient defines the interface for AWS SSM (Systems Manager) operations
type SSMClient interface {
	PutParameter(ctx context.Context, name, value, type_ string) error
	GetParameter(ctx context.Context, name string) (string, error)
	DeleteParameter(ctx context.Context, name string) error
	GetParametersByPath(ctx context.Context, path string, maxResults int32) ([]types.Parameter, error)
}

// ssmClientImpl implements SSMClient using AWS SDK v2
type ssmClientImpl struct {
	client *ssm.Client
}

// NewSSMClient creates a new SSM client
func NewSSMClient(cfg aws.Config) SSMClient {
	return &ssmClientImpl{
		client: ssm.NewFromConfig(cfg),
	}
}

func (c *ssmClientImpl) PutParameter(ctx context.Context, name, value, type_ string) error {
	paramType := types.ParameterTypeString
	if type_ == "SecureString" {
		paramType = types.ParameterTypeSecureString
	}
	_, err := c.client.PutParameter(ctx, &ssm.PutParameterInput{
		Name:      aws.String(name),
		Value:     aws.String(value),
		Type:      paramType,
		Overwrite: aws.Bool(true),
	})
	return err
}

func (c *ssmClientImpl) GetParameter(ctx context.Context, name string) (string, error) {
	output, err := c.client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:   aws.String(name),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return *output.Parameter.Value, nil
}

func (c *ssmClientImpl) DeleteParameter(ctx context.Context, name string) error {
	_, err := c.client.DeleteParameter(ctx, &ssm.DeleteParameterInput{
		Name: aws.String(name),
	})
	return err
}

func (c *ssmClientImpl) GetParametersByPath(ctx context.Context, path string, maxResults int32) ([]types.Parameter, error) {
	var parameters []types.Parameter
	paginator := ssm.NewGetParametersByPathPaginator(c.client, &ssm.GetParametersByPathInput{
		Path:        aws.String(path),
		MaxResults:  aws.Int32(maxResults),
		Recursive:   aws.Bool(true),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		parameters = append(parameters, output.Parameters...)
	}
	return parameters, nil
}
