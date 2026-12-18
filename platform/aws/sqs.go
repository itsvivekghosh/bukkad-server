package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// SQSClient defines the interface for AWS SQS operations
type SQSClient interface {
	CreateQueue(ctx context.Context, queueName string) (string, error)
	DeleteQueue(ctx context.Context, queueURL string) error
	GetQueueURL(ctx context.Context, queueName string) (string, error)
	SendMessage(ctx context.Context, queueURL, messageBody string) (string, error)
	ReceiveMessage(ctx context.Context, queueURL string, maxNumberOfMessages int32) ([]types.Message, error)
	DeleteMessage(ctx context.Context, queueURL, receiptHandle string) error
	ListQueues(ctx context.Context, maxResults int32) ([]string, error)
}

// sqsClientImpl implements SQSClient using AWS SDK v2
type sqsClientImpl struct {
	client *sqs.Client
}

// NewSQSClient creates a new SQS client
func NewSQSClient(cfg aws.Config) SQSClient {
	return &sqsClientImpl{
		client: sqs.NewFromConfig(cfg),
	}
}

func (c *sqsClientImpl) CreateQueue(ctx context.Context, queueName string) (string, error) {
	output, err := c.client.CreateQueue(ctx, &sqs.CreateQueueInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return "", err
	}
	return *output.QueueUrl, nil
}

func (c *sqsClientImpl) DeleteQueue(ctx context.Context, queueURL string) error {
	_, err := c.client.DeleteQueue(ctx, &sqs.DeleteQueueInput{
		QueueUrl: aws.String(queueURL),
	})
	return err
}

func (c *sqsClientImpl) GetQueueURL(ctx context.Context, queueName string) (string, error) {
	output, err := c.client.GetQueueUrl(ctx, &sqs.GetQueueUrlInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		return "", err
	}
	return *output.QueueUrl, nil
}

func (c *sqsClientImpl) SendMessage(ctx context.Context, queueURL, messageBody string) (string, error) {
	output, err := c.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(queueURL),
		MessageBody: aws.String(messageBody),
	})
	if err != nil {
		return "", err
	}
	return *output.MessageId, nil
}

func (c *sqsClientImpl) ReceiveMessage(ctx context.Context, queueURL string, maxNumberOfMessages int32) ([]types.Message, error) {
	output, err := c.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(queueURL),
		MaxNumberOfMessages: *aws.Int32(maxNumberOfMessages),
	})
	if err != nil {
		return nil, err
	}
	return output.Messages, nil
}

func (c *sqsClientImpl) DeleteMessage(ctx context.Context, queueURL, receiptHandle string) error {
	_, err := c.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(queueURL),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}

func (c *sqsClientImpl) ListQueues(ctx context.Context, maxResults int32) ([]string, error) {
	var queueURLs []string
	paginator := sqs.NewListQueuesPaginator(c.client, &sqs.ListQueuesInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		queueURLs = append(queueURLs, output.QueueUrls...)
	}
	return queueURLs, nil
}
