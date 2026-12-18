package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/guardduty/types"
)

// GuardDutyClient defines the interface for AWS GuardDuty operations
type GuardDutyClient interface {
	ListDetectors(ctx context.Context) ([]string, error)
	CreateDetector(ctx context.Context, enable bool) (string, error)
	DeleteDetector(ctx context.Context, detectorID string) error
	GetDetector(ctx context.Context, detectorID string) (*guardduty.GetDetectorOutput, error)
	ListFindings(ctx context.Context, detectorID string, maxResults int32) ([]string, error)
	GetFindings(ctx context.Context, detectorID string, findingIDs []string) ([]types.Finding, error)
}

// guardDutyClientImpl implements GuardDutyClient using AWS SDK v2
type guardDutyClientImpl struct {
	client *guardduty.Client
}

// NewGuardDutyClient creates a new GuardDuty client
func NewGuardDutyClient(cfg aws.Config) GuardDutyClient {
	return &guardDutyClientImpl{
		client: guardduty.NewFromConfig(cfg),
	}
}

func (c *guardDutyClientImpl) ListDetectors(ctx context.Context) ([]string, error) {
	output, err := c.client.ListDetectors(ctx, &guardduty.ListDetectorsInput{})
	if err != nil {
		return nil, err
	}
	return output.DetectorIds, nil
}

func (c *guardDutyClientImpl) CreateDetector(ctx context.Context, enable bool) (string, error) {
	output, err := c.client.CreateDetector(ctx, &guardduty.CreateDetectorInput{
		Enable: aws.Bool(enable),
	})
	if err != nil {
		return "", err
	}
	return *output.DetectorId, nil
}

func (c *guardDutyClientImpl) DeleteDetector(ctx context.Context, detectorID string) error {
	_, err := c.client.DeleteDetector(ctx, &guardduty.DeleteDetectorInput{
		DetectorId: aws.String(detectorID),
	})
	return err
}

func (c *guardDutyClientImpl) GetDetector(ctx context.Context, detectorID string) (*guardduty.GetDetectorOutput, error) {
	output, err := c.client.GetDetector(ctx, &guardduty.GetDetectorInput{
		DetectorId: aws.String(detectorID),
	})
	if err != nil {
		return nil, err
	}
	return output, nil
}

func (c *guardDutyClientImpl) ListFindings(ctx context.Context, detectorID string, maxResults int32) ([]string, error) {
	var findings []string
	paginator := guardduty.NewListFindingsPaginator(c.client, &guardduty.ListFindingsInput{
		DetectorId:  aws.String(detectorID),
		MaxResults:  aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		findings = append(findings, output.FindingIds...)
	}
	return findings, nil
}

func (c *guardDutyClientImpl) GetFindings(ctx context.Context, detectorID string, findingIDs []string) ([]types.Finding, error) {
	output, err := c.client.GetFindings(ctx, &guardduty.GetFindingsInput{
		DetectorId:  aws.String(detectorID),
		FindingIds:  findingIDs,
	})
	if err != nil {
		return nil, err
	}
	var findings []types.Finding
	for _, f := range output.Findings {
		findings = append(findings, f)
	}
	return findings, nil
}
