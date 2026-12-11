package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/firehose"
	"github.com/aws/aws-sdk-go-v2/service/firehose/types"
)

// FirehoseClient defines the interface for Kinesis Data Firehose operations
type FirehoseClient interface {
	CreateDeliveryStream(ctx context.Context, streamName, deliveryStreamType string) (*firehose.CreateDeliveryStreamOutput, error)
	DeleteDeliveryStream(ctx context.Context, streamName string) (*firehose.DeleteDeliveryStreamOutput, error)
	DescribeDeliveryStream(ctx context.Context, streamName string) (*firehose.DescribeDeliveryStreamOutput, error)
	ListDeliveryStreams(ctx context.Context, maxResults int32) ([]string, error)
	PutRecord(ctx context.Context, streamName string, record []byte) (*firehose.PutRecordOutput, error)
	PutRecordBatch(ctx context.Context, streamName string, records []types.Record) (*firehose.PutRecordBatchOutput, error)
	UpdateDestination(ctx context.Context, streamName, currentDeliveryStreamVersionId, destinationId string) (*firehose.UpdateDestinationOutput, error)
	StartDeliveryStreamEncryption(ctx context.Context, streamName string) (*firehose.StartDeliveryStreamEncryptionOutput, error)
	StopDeliveryStreamEncryption(ctx context.Context, streamName string) (*firehose.StopDeliveryStreamEncryptionOutput, error)
	TagDeliveryStream(ctx context.Context, streamName string, tags []types.Tag) (*firehose.TagDeliveryStreamOutput, error)
	UntagDeliveryStream(ctx context.Context, streamName string, tagKeys []string) (*firehose.UntagDeliveryStreamOutput, error)
}

// firehoseClientImpl implements FirehoseClient using AWS SDK v2
type firehoseClientImpl struct {
	client *firehose.Client
}

// NewFirehoseClient creates a new Firehose client
func NewFirehoseClient(cfg aws.Config) FirehoseClient {
	return &firehoseClientImpl{
		client: firehose.NewFromConfig(cfg),
	}
}

func (c *firehoseClientImpl) CreateDeliveryStream(ctx context.Context, streamName, deliveryStreamType string) (*firehose.CreateDeliveryStreamOutput, error) {
	return c.client.CreateDeliveryStream(ctx, &firehose.CreateDeliveryStreamInput{
		DeliveryStreamName: aws.String(streamName),
		DeliveryStreamType: types.DeliveryStreamType(deliveryStreamType),
	})
}

func (c *firehoseClientImpl) DeleteDeliveryStream(ctx context.Context, streamName string) (*firehose.DeleteDeliveryStreamOutput, error) {
	return c.client.DeleteDeliveryStream(ctx, &firehose.DeleteDeliveryStreamInput{
		DeliveryStreamName: aws.String(streamName),
	})
}

func (c *firehoseClientImpl) DescribeDeliveryStream(ctx context.Context, streamName string) (*firehose.DescribeDeliveryStreamOutput, error) {
	return c.client.DescribeDeliveryStream(ctx, &firehose.DescribeDeliveryStreamInput{
		DeliveryStreamName: aws.String(streamName),
	})
}

func (c *firehoseClientImpl) ListDeliveryStreams(ctx context.Context, maxResults int32) ([]string, error) {
	var streams []string
	output, err := c.client.ListDeliveryStreams(ctx, &firehose.ListDeliveryStreamsInput{
		Limit: aws.Int32(maxResults),
	})
	if err != nil {
		return nil, err
	}
	streams = append(streams, output.DeliveryStreamNames...)
	return streams, nil
}

func (c *firehoseClientImpl) PutRecord(ctx context.Context, streamName string, record []byte) (*firehose.PutRecordOutput, error) {
	return c.client.PutRecord(ctx, &firehose.PutRecordInput{
		DeliveryStreamName: aws.String(streamName),
		Record:             &types.Record{Data: record},
	})
}

func (c *firehoseClientImpl) PutRecordBatch(ctx context.Context, streamName string, records []types.Record) (*firehose.PutRecordBatchOutput, error) {
	return c.client.PutRecordBatch(ctx, &firehose.PutRecordBatchInput{
		DeliveryStreamName: aws.String(streamName),
		Records:            records,
	})
}

func (c *firehoseClientImpl) UpdateDestination(ctx context.Context, streamName, currentDeliveryStreamVersionId, destinationId string) (*firehose.UpdateDestinationOutput, error) {
	return c.client.UpdateDestination(ctx, &firehose.UpdateDestinationInput{
		DeliveryStreamName:             aws.String(streamName),
		CurrentDeliveryStreamVersionId: aws.String(currentDeliveryStreamVersionId),
		DestinationId:                  aws.String(destinationId),
	})
}

func (c *firehoseClientImpl) StartDeliveryStreamEncryption(ctx context.Context, streamName string) (*firehose.StartDeliveryStreamEncryptionOutput, error) {
	return c.client.StartDeliveryStreamEncryption(ctx, &firehose.StartDeliveryStreamEncryptionInput{
		DeliveryStreamName: aws.String(streamName),
	})
}

func (c *firehoseClientImpl) StopDeliveryStreamEncryption(ctx context.Context, streamName string) (*firehose.StopDeliveryStreamEncryptionOutput, error) {
	return c.client.StopDeliveryStreamEncryption(ctx, &firehose.StopDeliveryStreamEncryptionInput{
		DeliveryStreamName: aws.String(streamName),
	})
}

func (c *firehoseClientImpl) TagDeliveryStream(ctx context.Context, streamName string, tags []types.Tag) (*firehose.TagDeliveryStreamOutput, error) {
	return c.client.TagDeliveryStream(ctx, &firehose.TagDeliveryStreamInput{
		DeliveryStreamName: aws.String(streamName),
		Tags:               tags,
	})
}

func (c *firehoseClientImpl) UntagDeliveryStream(ctx context.Context, streamName string, tagKeys []string) (*firehose.UntagDeliveryStreamOutput, error) {
	return c.client.UntagDeliveryStream(ctx, &firehose.UntagDeliveryStreamInput{
		DeliveryStreamName: aws.String(streamName),
		TagKeys:            tagKeys,
	})
}