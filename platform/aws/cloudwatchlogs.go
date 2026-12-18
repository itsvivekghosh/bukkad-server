package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

// CloudWatchLogsClient defines the interface for AWS CloudWatch Logs operations
type CloudWatchLogsClient interface {
	CreateLogGroup(ctx context.Context, logGroupName string) error
	DeleteLogGroup(ctx context.Context, logGroupName string) error
	CreateLogStream(ctx context.Context, logGroupName, logStreamName string) error
	PutLogEvents(ctx context.Context, logGroupName, logStreamName string, events []types.InputLogEvent) error
	FilterLogEvents(ctx context.Context, logGroupName string, maxResults int32) ([]types.FilteredLogEvent, error)
}

// cloudWatchLogsClientImpl implements CloudWatchLogsClient using AWS SDK v2
type cloudWatchLogsClientImpl struct {
	client *cloudwatchlogs.Client
}

// NewCloudWatchLogsClient creates a new CloudWatchLogs client
func NewCloudWatchLogsClient(cfg aws.Config) CloudWatchLogsClient {
	return &cloudWatchLogsClientImpl{
		client: cloudwatchlogs.NewFromConfig(cfg),
	}
}

func (c *cloudWatchLogsClientImpl) CreateLogGroup(ctx context.Context, logGroupName string) error {
	_, err := c.client.CreateLogGroup(ctx, &cloudwatchlogs.CreateLogGroupInput{
		LogGroupName: aws.String(logGroupName),
	})
	return err
}

func (c *cloudWatchLogsClientImpl) DeleteLogGroup(ctx context.Context, logGroupName string) error {
	_, err := c.client.DeleteLogGroup(ctx, &cloudwatchlogs.DeleteLogGroupInput{
		LogGroupName: aws.String(logGroupName),
	})
	return err
}

func (c *cloudWatchLogsClientImpl) CreateLogStream(ctx context.Context, logGroupName, logStreamName string) error {
	_, err := c.client.CreateLogStream(ctx, &cloudwatchlogs.CreateLogStreamInput{
		LogGroupName:  aws.String(logGroupName),
		LogStreamName: aws.String(logStreamName),
	})
	return err
}

func (c *cloudWatchLogsClientImpl) PutLogEvents(ctx context.Context, logGroupName, logStreamName string, events []types.InputLogEvent) error {
	_, err := c.client.PutLogEvents(ctx, &cloudwatchlogs.PutLogEventsInput{
		LogGroupName:  aws.String(logGroupName),
		LogStreamName: aws.String(logStreamName),
		LogEvents:     events,
	})
	return err
}

func (c *cloudWatchLogsClientImpl) FilterLogEvents(ctx context.Context, logGroupName string, maxResults int32) ([]types.FilteredLogEvent, error) {
	var events []types.FilteredLogEvent
	paginator := cloudwatchlogs.NewFilterLogEventsPaginator(c.client, &cloudwatchlogs.FilterLogEventsInput{
		LogGroupName: aws.String(logGroupName),
		Limit:        aws.Int32(maxResults),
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
