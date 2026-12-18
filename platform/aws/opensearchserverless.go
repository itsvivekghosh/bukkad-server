package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/opensearchserverless"
	"github.com/aws/aws-sdk-go-v2/service/opensearchserverless/types"
)

// OpenSearchServerlessClient defines the interface for OpenSearch Serverless operations
type OpenSearchServerlessClient interface {
	CreateCollection(ctx context.Context, name, type_ string) (*opensearchserverless.CreateCollectionOutput, error)
	DeleteCollection(ctx context.Context, id string) (*opensearchserverless.DeleteCollectionOutput, error)
	BatchGetCollection(ctx context.Context, ids []string) (*opensearchserverless.BatchGetCollectionOutput, error)
	ListCollections(ctx context.Context, maxResults int32) ([]types.CollectionSummary, error)
	CreateSecurityConfig(ctx context.Context, name, type_, description string) (*opensearchserverless.CreateSecurityConfigOutput, error)
	DeleteSecurityConfig(ctx context.Context, id string) (*opensearchserverless.DeleteSecurityConfigOutput, error)
	GetSecurityConfig(ctx context.Context, id string) (*opensearchserverless.GetSecurityConfigOutput, error)
	ListSecurityConfigs(ctx context.Context, maxResults int32) ([]types.SecurityConfigSummary, error)
	CreateAccessPolicy(ctx context.Context, name, type_, policy string) (*opensearchserverless.CreateAccessPolicyOutput, error)
	DeleteAccessPolicy(ctx context.Context, name, type_ string) (*opensearchserverless.DeleteAccessPolicyOutput, error)
	GetAccessPolicy(ctx context.Context, name, type_ string) (*opensearchserverless.GetAccessPolicyOutput, error)
	ListAccessPolicies(ctx context.Context, maxResults int32) ([]types.AccessPolicySummary, error)
}

// openSearchServerlessClientImpl implements OpenSearchServerlessClient using AWS SDK v2
type openSearchServerlessClientImpl struct {
	client *opensearchserverless.Client
}

// NewOpenSearchServerlessClient creates a new OpenSearch Serverless client
func NewOpenSearchServerlessClient(cfg aws.Config) OpenSearchServerlessClient {
	return &openSearchServerlessClientImpl{
		client: opensearchserverless.NewFromConfig(cfg),
	}
}

func (c *openSearchServerlessClientImpl) CreateCollection(ctx context.Context, name, type_ string) (*opensearchserverless.CreateCollectionOutput, error) {
	return c.client.CreateCollection(ctx, &opensearchserverless.CreateCollectionInput{
		Name: aws.String(name),
		Type: types.CollectionType(type_),
	})
}

func (c *openSearchServerlessClientImpl) DeleteCollection(ctx context.Context, id string) (*opensearchserverless.DeleteCollectionOutput, error) {
	return c.client.DeleteCollection(ctx, &opensearchserverless.DeleteCollectionInput{
		Id: aws.String(id),
	})
}

func (c *openSearchServerlessClientImpl) BatchGetCollection(ctx context.Context, ids []string) (*opensearchserverless.BatchGetCollectionOutput, error) {
	return c.client.BatchGetCollection(ctx, &opensearchserverless.BatchGetCollectionInput{
		Ids: ids,
	})
}

func (c *openSearchServerlessClientImpl) ListCollections(ctx context.Context, maxResults int32) ([]types.CollectionSummary, error) {
	var collections []types.CollectionSummary
	paginator := opensearchserverless.NewListCollectionsPaginator(c.client, &opensearchserverless.ListCollectionsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		collections = append(collections, output.CollectionSummaries...)
	}
	return collections, nil
}

func (c *openSearchServerlessClientImpl) CreateSecurityConfig(ctx context.Context, name, type_, description string) (*opensearchserverless.CreateSecurityConfigOutput, error) {
	return c.client.CreateSecurityConfig(ctx, &opensearchserverless.CreateSecurityConfigInput{
		Name:        aws.String(name),
		Type:        types.SecurityConfigType(type_),
		Description: aws.String(description),
	})
}

func (c *openSearchServerlessClientImpl) DeleteSecurityConfig(ctx context.Context, id string) (*opensearchserverless.DeleteSecurityConfigOutput, error) {
	return c.client.DeleteSecurityConfig(ctx, &opensearchserverless.DeleteSecurityConfigInput{
		Id: aws.String(id),
	})
}

func (c *openSearchServerlessClientImpl) GetSecurityConfig(ctx context.Context, id string) (*opensearchserverless.GetSecurityConfigOutput, error) {
	return c.client.GetSecurityConfig(ctx, &opensearchserverless.GetSecurityConfigInput{
		Id: aws.String(id),
	})
}

func (c *openSearchServerlessClientImpl) ListSecurityConfigs(ctx context.Context, maxResults int32) ([]types.SecurityConfigSummary, error) {
	var configs []types.SecurityConfigSummary
	paginator := opensearchserverless.NewListSecurityConfigsPaginator(c.client, &opensearchserverless.ListSecurityConfigsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		configs = append(configs, output.SecurityConfigSummaries...)
	}
	return configs, nil
}

func (c *openSearchServerlessClientImpl) CreateAccessPolicy(ctx context.Context, name, type_, policy string) (*opensearchserverless.CreateAccessPolicyOutput, error) {
	return c.client.CreateAccessPolicy(ctx, &opensearchserverless.CreateAccessPolicyInput{
		Name:   aws.String(name),
		Type:   types.AccessPolicyType(type_),
		Policy: aws.String(policy),
	})
}

func (c *openSearchServerlessClientImpl) DeleteAccessPolicy(ctx context.Context, name, type_ string) (*opensearchserverless.DeleteAccessPolicyOutput, error) {
	return c.client.DeleteAccessPolicy(ctx, &opensearchserverless.DeleteAccessPolicyInput{
		Name: aws.String(name),
		Type: types.AccessPolicyType(type_),
	})
}

func (c *openSearchServerlessClientImpl) GetAccessPolicy(ctx context.Context, name, type_ string) (*opensearchserverless.GetAccessPolicyOutput, error) {
	return c.client.GetAccessPolicy(ctx, &opensearchserverless.GetAccessPolicyInput{
		Name: aws.String(name),
		Type: types.AccessPolicyType(type_),
	})
}

func (c *openSearchServerlessClientImpl) ListAccessPolicies(ctx context.Context, maxResults int32) ([]types.AccessPolicySummary, error) {
	var policies []types.AccessPolicySummary
	paginator := opensearchserverless.NewListAccessPoliciesPaginator(c.client, &opensearchserverless.ListAccessPoliciesInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		policies = append(policies, output.AccessPolicySummaries...)
	}
	return policies, nil
}