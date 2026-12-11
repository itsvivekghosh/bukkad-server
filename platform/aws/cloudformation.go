package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
)

// CloudFormationClient defines the interface for AWS CloudFormation operations
type CloudFormationClient interface {
	ListStacks(ctx context.Context) ([]types.StackSummary, error)
	CreateStack(ctx context.Context, name, templateBody, templateURL string, parameters []types.Parameter, capabilities []types.Capability) (string, error)
	DeleteStack(ctx context.Context, stackName string) error
	DescribeStacks(ctx context.Context, stackName string) ([]types.Stack, error)
	DescribeStackResources(ctx context.Context, stackName string) ([]types.StackResource, error)
	ListStackResources(ctx context.Context, stackName string, maxResults int32) ([]types.StackResourceSummary, error)
}

// cloudFormationClientImpl implements CloudFormationClient using AWS SDK v2
type cloudFormationClientImpl struct {
	client *cloudformation.Client
}

// NewCloudFormationClient creates a new CloudFormation client
func NewCloudFormationClient(cfg aws.Config) CloudFormationClient {
	return &cloudFormationClientImpl{
		client: cloudformation.NewFromConfig(cfg),
	}
}

func (c *cloudFormationClientImpl) ListStacks(ctx context.Context) ([]types.StackSummary, error) {
	var stacks []types.StackSummary
	paginator := cloudformation.NewListStacksPaginator(c.client, &cloudformation.ListStacksInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		stacks = append(stacks, output.StackSummaries...)
	}
	return stacks, nil
}

func (c *cloudFormationClientImpl) CreateStack(ctx context.Context, name, templateBody, templateURL string, parameters []types.Parameter, capabilities []types.Capability) (string, error) {
	input := &cloudformation.CreateStackInput{
		StackName:    aws.String(name),
		Parameters:   parameters,
		Capabilities: capabilities,
	}
	if templateBody != "" {
		input.TemplateBody = aws.String(templateBody)
	}
	if templateURL != "" {
		input.TemplateURL = aws.String(templateURL)
	}
	output, err := c.client.CreateStack(ctx, input)
	if err != nil {
		return "", err
	}
	return *output.StackId, nil
}

func (c *cloudFormationClientImpl) DeleteStack(ctx context.Context, stackName string) error {
	_, err := c.client.DeleteStack(ctx, &cloudformation.DeleteStackInput{
		StackName: aws.String(stackName),
	})
	return err
}

func (c *cloudFormationClientImpl) DescribeStacks(ctx context.Context, stackName string) ([]types.Stack, error) {
	output, err := c.client.DescribeStacks(ctx, &cloudformation.DescribeStacksInput{
		StackName: aws.String(stackName),
	})
	if err != nil {
		return nil, err
	}
	return output.Stacks, nil
}

func (c *cloudFormationClientImpl) DescribeStackResources(ctx context.Context, stackName string) ([]types.StackResource, error) {
	output, err := c.client.DescribeStackResources(ctx, &cloudformation.DescribeStackResourcesInput{
		StackName: aws.String(stackName),
	})
	if err != nil {
		return nil, err
	}
	return output.StackResources, nil
}

func (c *cloudFormationClientImpl) ListStackResources(ctx context.Context, stackName string, maxResults int32) ([]types.StackResourceSummary, error) {
	var resources []types.StackResourceSummary
	paginator := cloudformation.NewListStackResourcesPaginator(c.client, &cloudformation.ListStackResourcesInput{
		StackName: aws.String(stackName),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		resources = append(resources, output.StackResourceSummaries...)
	}
	return resources, nil
}
