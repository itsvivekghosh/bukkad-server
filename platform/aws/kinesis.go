package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	"github.com/aws/aws-sdk-go-v2/service/kinesis/types"
)

// KinesisClient defines the interface for AWS Kinesis operations
type KinesisClient interface {
	CreateStream(ctx context.Context, streamName string, shardCount int32) error
	DeleteStream(ctx context.Context, streamName string) error
	DescribeStream(ctx context.Context, streamName string) (*types.StreamDescription, error)
	PutRecord(ctx context.Context, streamName, data string, partitionKey string) (string, error)
	GetRecords(ctx context.Context, shardIterator string, maxResults int32) ([]types.Record, error)
}

// kinesisClientImpl implements KinesisClient using AWS SDK v2
type kinesisClientImpl struct {
	client *kinesis.Client
}

// NewKinesisClient creates a new Kinesis client
func NewKinesisClient(cfg aws.Config) KinesisClient {
	return &kinesisClientImpl{
		client: kinesis.NewFromConfig(cfg),
	}
}

func (c *kinesisClientImpl) CreateStream(ctx context.Context, streamName string, shardCount int32) error {
	_, err := c.client.CreateStream(ctx, &kinesis.CreateStreamInput{
		StreamName: aws.String(streamName),
		ShardCount: aws.Int32(shardCount),
	})
	return err
}

func (c *kinesisClientImpl) DeleteStream(ctx context.Context, streamName string) error {
	_, err := c.client.DeleteStream(ctx, &kinesis.DeleteStreamInput{
		StreamName: aws.String(streamName),
	})
	return err
}

func (c *kinesisClientImpl) DescribeStream(ctx context.Context, streamName string) (*types.StreamDescription, error) {
	output, err := c.client.DescribeStream(ctx, &kinesis.DescribeStreamInput{
		StreamName: aws.String(streamName),
	})
	if err != nil {
		return nil, err
	}
	return output.StreamDescription, nil
}

func (c *kinesisClientImpl) PutRecord(ctx context.Context, streamName, data string, partitionKey string) (string, error) {
	output, err := c.client.PutRecord(ctx, &kinesis.PutRecordInput{
		StreamName:    aws.String(streamName),
		Data:          []byte(data),
		PartitionKey:  aws.String(partitionKey),
	})
	if err != nil {
		return "", err
	}
	return *output.ShardId, nil
}

func (c *kinesisClientImpl) GetRecords(ctx context.Context, shardIterator string, maxResults int32) ([]types.Record, error) {
	output, err := c.client.GetRecords(ctx, &kinesis.GetRecordsInput{
		ShardIterator: aws.String(shardIterator),
		Limit:         aws.Int32(maxResults),
	})
	if err != nil {
		return nil, err
	}
	return output.Records, nil
}
