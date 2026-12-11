package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sns/types"
)

// SNSClient defines the interface for AWS SNS operations
type SNSClient interface {
	CreateTopic(ctx context.Context, name string) (string, error)
	DeleteTopic(ctx context.Context, topicARN string) error
	Publish(ctx context.Context, topicARN, message string) (string, error)
	Subscribe(ctx context.Context, topicARN, protocol, endpoint string) (string, error)
	Unsubscribe(ctx context.Context, subscriptionARN string) error
	ListTopics(ctx context.Context, maxResults int32) ([]string, error)
	ListSubscriptions(ctx context.Context, topicARN string) ([]types.Subscription, error)
}

// snsClientImpl implements SNSClient using AWS SDK v2
type snsClientImpl struct {
	client *sns.Client
}

// NewSNSClient creates a new SNS client
func NewSNSClient(cfg aws.Config) SNSClient {
	return &snsClientImpl{
		client: sns.NewFromConfig(cfg),
	}
}

func (c *snsClientImpl) CreateTopic(ctx context.Context, name string) (string, error) {
	output, err := c.client.CreateTopic(ctx, &sns.CreateTopicInput{
		Name: aws.String(name),
	})
	if err != nil {
		return "", err
	}
	return *output.TopicArn, nil
}

func (c *snsClientImpl) DeleteTopic(ctx context.Context, topicARN string) error {
	_, err := c.client.DeleteTopic(ctx, &sns.DeleteTopicInput{
		TopicArn: aws.String(topicARN),
	})
	return err
}

func (c *snsClientImpl) Publish(ctx context.Context, topicARN, message string) (string, error) {
	output, err := c.client.Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String(topicARN),
		Message:  aws.String(message),
	})
	if err != nil {
		return "", err
	}
	return *output.MessageId, nil
}

func (c *snsClientImpl) Subscribe(ctx context.Context, topicARN, protocol, endpoint string) (string, error) {
	output, err := c.client.Subscribe(ctx, &sns.SubscribeInput{
		TopicArn:  aws.String(topicARN),
		Protocol:  aws.String(protocol),
		Endpoint:  aws.String(endpoint),
	})
	if err != nil {
		return "", err
	}
	return *output.SubscriptionArn, nil
}

func (c *snsClientImpl) Unsubscribe(ctx context.Context, subscriptionARN string) error {
	_, err := c.client.Unsubscribe(ctx, &sns.UnsubscribeInput{
		SubscriptionArn: aws.String(subscriptionARN),
	})
	return err
}

func (c *snsClientImpl) ListTopics(ctx context.Context, maxResults int32) ([]string, error) {
	var topics []string
	paginator := sns.NewListTopicsPaginator(c.client, &sns.ListTopicsInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, topic := range output.Topics {
			topics = append(topics, *topic.TopicArn)
			if int32(len(topics)) >= maxResults {
				break
			}
		}
		if int32(len(topics)) >= maxResults {
			break
		}
	}
	if int32(len(topics)) > maxResults {
		topics = topics[:maxResults]
	}
	return topics, nil
}

func (c *snsClientImpl) ListSubscriptions(ctx context.Context, topicARN string) ([]types.Subscription, error) {
	var subscriptions []types.Subscription
	paginator := sns.NewListSubscriptionsByTopicPaginator(c.client, &sns.ListSubscriptionsByTopicInput{
		TopicArn: aws.String(topicARN),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, output.Subscriptions...)
	}
	return subscriptions, nil
}