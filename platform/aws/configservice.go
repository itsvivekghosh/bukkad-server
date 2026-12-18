package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/configservice"
	"github.com/aws/aws-sdk-go-v2/service/configservice/types"
)

// ConfigServiceClient defines the interface for AWS Config operations
type ConfigServiceClient interface {
	PutConfigRule(ctx context.Context, rule *types.ConfigRule) error
	DeleteConfigRule(ctx context.Context, ruleName string) error
	DescribeConfigRules(ctx context.Context, ruleNames []string) ([]types.ConfigRule, error)
	ListDiscoveredResources(ctx context.Context, resourceType string) ([]types.ResourceIdentifier, error)
	GetResourceConfigHistory(ctx context.Context, resourceType, resourceID string, limit int32) (*configservice.GetResourceConfigHistoryOutput, error)
	PutConfigurationRecorder(ctx context.Context, recorder *types.ConfigurationRecorder) error
	DescribeConfigurationRecorders(ctx context.Context) ([]types.ConfigurationRecorder, error)
	StartConfigurationRecorder(ctx context.Context, recorderName string) error
	StopConfigurationRecorder(ctx context.Context, recorderName string) error
	PutDeliveryChannel(ctx context.Context, channel *types.DeliveryChannel) error
	DescribeDeliveryChannels(ctx context.Context) ([]types.DeliveryChannel, error)
}

// configServiceClientImpl implements ConfigServiceClient using AWS SDK v2
type configServiceClientImpl struct {
	client *configservice.Client
}

// NewConfigServiceClient creates a new AWS Config client
func NewConfigServiceClient(cfg aws.Config) ConfigServiceClient {
	return &configServiceClientImpl{
		client: configservice.NewFromConfig(cfg),
	}
}

func (c *configServiceClientImpl) PutConfigRule(ctx context.Context, rule *types.ConfigRule) error {
	_, err := c.client.PutConfigRule(ctx, &configservice.PutConfigRuleInput{
		ConfigRule: rule,
	})
	return err
}

func (c *configServiceClientImpl) DeleteConfigRule(ctx context.Context, ruleName string) error {
	_, err := c.client.DeleteConfigRule(ctx, &configservice.DeleteConfigRuleInput{
		ConfigRuleName: aws.String(ruleName),
	})
	return err
}

func (c *configServiceClientImpl) DescribeConfigRules(ctx context.Context, ruleNames []string) ([]types.ConfigRule, error) {
	var rules []types.ConfigRule
	paginator := configservice.NewDescribeConfigRulesPaginator(c.client, &configservice.DescribeConfigRulesInput{
		ConfigRuleNames: ruleNames,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		rules = append(rules, output.ConfigRules...)
	}
	return rules, nil
}

func (c *configServiceClientImpl) ListDiscoveredResources(ctx context.Context, resourceType string) ([]types.ResourceIdentifier, error) {
	var resources []types.ResourceIdentifier
	paginator := configservice.NewListDiscoveredResourcesPaginator(c.client, &configservice.ListDiscoveredResourcesInput{
		ResourceType: types.ResourceType(resourceType),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		resources = append(resources, output.ResourceIdentifiers...)
	}
	return resources, nil
}

func (c *configServiceClientImpl) GetResourceConfigHistory(ctx context.Context, resourceType, resourceID string, limit int32) (*configservice.GetResourceConfigHistoryOutput, error) {
	return c.client.GetResourceConfigHistory(ctx, &configservice.GetResourceConfigHistoryInput{
		ResourceType: types.ResourceType(resourceType),
		ResourceId:   aws.String(resourceID),
		Limit:        limit,
	})
}

func (c *configServiceClientImpl) PutConfigurationRecorder(ctx context.Context, recorder *types.ConfigurationRecorder) error {
	_, err := c.client.PutConfigurationRecorder(ctx, &configservice.PutConfigurationRecorderInput{
		ConfigurationRecorder: recorder,
	})
	return err
}

func (c *configServiceClientImpl) DescribeConfigurationRecorders(ctx context.Context) ([]types.ConfigurationRecorder, error) {
	output, err := c.client.DescribeConfigurationRecorders(ctx, &configservice.DescribeConfigurationRecordersInput{})
	if err != nil {
		return nil, err
	}
	return output.ConfigurationRecorders, nil
}

func (c *configServiceClientImpl) StartConfigurationRecorder(ctx context.Context, recorderName string) error {
	_, err := c.client.StartConfigurationRecorder(ctx, &configservice.StartConfigurationRecorderInput{
		ConfigurationRecorderName: aws.String(recorderName),
	})
	return err
}

func (c *configServiceClientImpl) StopConfigurationRecorder(ctx context.Context, recorderName string) error {
	_, err := c.client.StopConfigurationRecorder(ctx, &configservice.StopConfigurationRecorderInput{
		ConfigurationRecorderName: aws.String(recorderName),
	})
	return err
}

func (c *configServiceClientImpl) PutDeliveryChannel(ctx context.Context, channel *types.DeliveryChannel) error {
	_, err := c.client.PutDeliveryChannel(ctx, &configservice.PutDeliveryChannelInput{
		DeliveryChannel: channel,
	})
	return err
}

func (c *configServiceClientImpl) DescribeDeliveryChannels(ctx context.Context) ([]types.DeliveryChannel, error) {
	output, err := c.client.DescribeDeliveryChannels(ctx, &configservice.DescribeDeliveryChannelsInput{})
	if err != nil {
		return nil, err
	}
	return output.DeliveryChannels, nil
}