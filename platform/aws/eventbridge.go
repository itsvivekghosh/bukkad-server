package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
)

// EventBridgeClient defines the interface for AWS EventBridge operations
type EventBridgeClient interface {
	PutEvents(ctx context.Context, entries []types.PutEventsRequestEntry) ([]types.PutEventsResultEntry, error)
	ListRules(ctx context.Context, maxResults int32) ([]types.Rule, error)
	CreateRule(ctx context.Context, name, eventPattern string) (string, error)
	DeleteRule(ctx context.Context, name string) error
}

// eventBridgeClientImpl implements EventBridgeClient using AWS SDK v2
type eventBridgeClientImpl struct {
	client *eventbridge.Client
}

// NewEventBridgeClient creates a new EventBridge client
func NewEventBridgeClient(cfg aws.Config) EventBridgeClient {
	return &eventBridgeClientImpl{
		client: eventbridge.NewFromConfig(cfg),
	}
}

func (c *eventBridgeClientImpl) PutEvents(ctx context.Context, entries []types.PutEventsRequestEntry) ([]types.PutEventsResultEntry, error) {
	output, err := c.client.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: entries,
	})
	if err != nil {
		return nil, err
	}
	return output.Entries, nil
}

func (c *eventBridgeClientImpl) ListRules(ctx context.Context, maxResults int32) ([]types.Rule, error) {
	output, err := c.client.ListRules(ctx, &eventbridge.ListRulesInput{
		NextToken: aws.String(""),
	})
	if err != nil {
		return nil, err
	}
	return output.Rules, nil
}

func (c *eventBridgeClientImpl) CreateRule(ctx context.Context, name, eventPattern string) (string, error) {
	output, err := c.client.PutRule(ctx, &eventbridge.PutRuleInput{
		Name:         aws.String(name),
		EventPattern: aws.String(eventPattern),
	})
	if err != nil {
		return "", err
	}
	return *output.RuleArn, nil
}

func (c *eventBridgeClientImpl) DeleteRule(ctx context.Context, name string) error {
	_, err := c.client.DeleteRule(ctx, &eventbridge.DeleteRuleInput{
		Name: aws.String(name),
	})
	return err
}
