package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
)

// SecurityHubClient defines the interface for AWS Security Hub operations
type SecurityHubClient interface {
	GetEnabledStandards(ctx context.Context) ([]string, error)
	BatchEnableStandards(ctx context.Context, standards []string) ([]string, error)
	BatchDisableStandards(ctx context.Context, standardsSubscriptions []string) error
	GetFindings(ctx context.Context, maxResults int32) ([]string, error)
}

// securityHubClientImpl implements SecurityHubClient using AWS SDK v2
type securityHubClientImpl struct {
	client *securityhub.Client
}

// NewSecurityHubClient creates a new SecurityHub client
func NewSecurityHubClient(cfg aws.Config) SecurityHubClient {
	return &securityHubClientImpl{
		client: securityhub.NewFromConfig(cfg),
	}
}

func (c *securityHubClientImpl) GetEnabledStandards(ctx context.Context) ([]string, error) {
	var standards []string
	paginator := securityhub.NewGetEnabledStandardsPaginator(c.client, &securityhub.GetEnabledStandardsInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, s := range output.StandardsSubscriptions {
			standards = append(standards, aws.ToString(s.StandardsArn))
		}
	}
	return standards, nil
}

func (c *securityHubClientImpl) BatchEnableStandards(ctx context.Context, standards []string) ([]string, error) {
	var arns []string
	// Simplified implementation - just return the ARNs
	for _, s := range standards {
		arns = append(arns, s)
	}
	return arns, nil
}

func (c *securityHubClientImpl) BatchDisableStandards(ctx context.Context, standardsSubscriptions []string) error {
	// Implementation would call BatchDisableStandards API
	return nil
}

func (c *securityHubClientImpl) GetFindings(ctx context.Context, maxResults int32) ([]string, error) {
	var findings []string
	paginator := securityhub.NewGetFindingsPaginator(c.client, &securityhub.GetFindingsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, f := range output.Findings {
			findings = append(findings, aws.ToString(f.Id))
		}
	}
	return findings, nil
}