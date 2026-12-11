package aws

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
)

// CloudWatchClient defines the interface for AWS CloudWatch operations
type CloudWatchClient interface {
	PutMetricData(ctx context.Context, namespace string, metrics []types.MetricDatum) error
	GetMetricData(ctx context.Context, metricName, namespace string, startTime, endTime time.Time) ([]types.MetricDataResult, error)
	ListMetrics(ctx context.Context, namespace string, maxResults int32) ([]types.Metric, error)
}

// cloudWatchClientImpl implements CloudWatchClient using AWS SDK v2
type cloudWatchClientImpl struct {
	client *cloudwatch.Client
}

// NewCloudWatchClient creates a new CloudWatch client
func NewCloudWatchClient(cfg aws.Config) CloudWatchClient {
	return &cloudWatchClientImpl{
		client: cloudwatch.NewFromConfig(cfg),
	}
}

func (c *cloudWatchClientImpl) PutMetricData(ctx context.Context, namespace string, metrics []types.MetricDatum) error {
	_, err := c.client.PutMetricData(ctx, &cloudwatch.PutMetricDataInput{
		Namespace:  aws.String(namespace),
		MetricData: metrics,
	})
	return err
}

func (c *cloudWatchClientImpl) GetMetricData(ctx context.Context, metricName, namespace string, startTime, endTime time.Time) ([]types.MetricDataResult, error) {
	output, err := c.client.GetMetricData(ctx, &cloudwatch.GetMetricDataInput{
		MetricDataQueries: []types.MetricDataQuery{
			{
				Id: aws.String("m1"),
				MetricStat: &types.MetricStat{
					Metric: &types.Metric{
						Namespace: aws.String(namespace),
						MetricName: aws.String(metricName),
					},
					Period: aws.Int32(60),
					Stat:   aws.String("Average"),
				},
				ReturnData: aws.Bool(true),
			},
		},
		StartTime: aws.Time(startTime),
		EndTime:   aws.Time(endTime),
	})
	if err != nil {
		return nil, err
	}
	return output.MetricDataResults, nil
}

func (c *cloudWatchClientImpl) ListMetrics(ctx context.Context, namespace string, maxResults int32) ([]types.Metric, error) {
	var metrics []types.Metric
	paginator := cloudwatch.NewListMetricsPaginator(c.client, &cloudwatch.ListMetricsInput{
		Namespace: aws.String(namespace),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, output.Metrics...)
		if int32(len(metrics)) >= maxResults {
			break
		}
	}
	return metrics[:maxResults], nil
}
