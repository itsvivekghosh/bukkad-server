package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail/types"
)

// CloudTrailClient defines the interface for AWS CloudTrail operations
type CloudTrailClient interface {
	CreateTrail(ctx context.Context, name, bucketName string) error
	DeleteTrail(ctx context.Context, name string) error
	DescribeTrails(ctx context.Context) ([]types.Trail, error)
	GetTrailStatus(ctx context.Context, name string) (*cloudtrail.GetTrailStatusOutput, error)
	StartLogging(ctx context.Context, name string) error
	StopLogging(ctx context.Context, name string) error
	LookupEvents(ctx context.Context, maxResults int32) ([]types.Event, error)
	CreateEventSelectors(ctx context.Context, trailName string, selectors []types.EventSelector) error
	PutEventSelectors(ctx context.Context, trailName string, selectors []types.EventSelector) error
}

// cloudTrailClientImpl implements CloudTrailClient using AWS SDK v2
type cloudTrailClientImpl struct {
	client *cloudtrail.Client
}

// NewCloudTrailClient creates a new CloudTrail client
func NewCloudTrailClient(cfg aws.Config) CloudTrailClient {
	return &cloudTrailClientImpl{
		client: cloudtrail.NewFromConfig(cfg),
	}
}

func (c *cloudTrailClientImpl) CreateTrail(ctx context.Context, name, bucketName string) error {
	_, err := c.client.CreateTrail(ctx, &cloudtrail.CreateTrailInput{
		Name:             aws.String(name),
		S3BucketName:     aws.String(bucketName),
		IsMultiRegionTrail: aws.Bool(true),
	})
	return err
}

func (c *cloudTrailClientImpl) DeleteTrail(ctx context.Context, name string) error {
	_, err := c.client.DeleteTrail(ctx, &cloudtrail.DeleteTrailInput{
		Name: aws.String(name),
	})
	return err
}

func (c *cloudTrailClientImpl) DescribeTrails(ctx context.Context) ([]types.Trail, error) {
	output, err := c.client.DescribeTrails(ctx, &cloudtrail.DescribeTrailsInput{})
	if err != nil {
		return nil, err
	}
	return output.TrailList, nil
}

func (c *cloudTrailClientImpl) GetTrailStatus(ctx context.Context, name string) (*cloudtrail.GetTrailStatusOutput, error) {
	output, err := c.client.GetTrailStatus(ctx, &cloudtrail.GetTrailStatusInput{
		Name: aws.String(name),
	})
	if err != nil {
		return nil, err
	}
	return output, nil
}

func (c *cloudTrailClientImpl) StartLogging(ctx context.Context, name string) error {
	_, err := c.client.StartLogging(ctx, &cloudtrail.StartLoggingInput{
		Name: aws.String(name),
	})
	return err
}

func (c *cloudTrailClientImpl) StopLogging(ctx context.Context, name string) error {
	_, err := c.client.StopLogging(ctx, &cloudtrail.StopLoggingInput{
		Name: aws.String(name),
	})
	return err
}

func (c *cloudTrailClientImpl) LookupEvents(ctx context.Context, maxResults int32) ([]types.Event, error) {
	var events []types.Event
	paginator := cloudtrail.NewLookupEventsPaginator(c.client, &cloudtrail.LookupEventsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		events = append(events, output.Events...)
	}
	return events, nil
}

func (c *cloudTrailClientImpl) CreateEventSelectors(ctx context.Context, trailName string, selectors []types.EventSelector) error {
	_, err := c.client.PutEventSelectors(ctx, &cloudtrail.PutEventSelectorsInput{
		TrailName:       aws.String(trailName),
		EventSelectors: selectors,
	})
	return err
}

func (c *cloudTrailClientImpl) PutEventSelectors(ctx context.Context, trailName string, selectors []types.EventSelector) error {
	return c.CreateEventSelectors(ctx, trailName, selectors)
}