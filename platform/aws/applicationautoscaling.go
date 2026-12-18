package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/applicationautoscaling"
	"github.com/aws/aws-sdk-go-v2/service/applicationautoscaling/types"
)

// ApplicationAutoScalingClient defines the interface for ApplicationAutoScaling operations
type ApplicationAutoScalingClient interface {
	RegisterScalableTarget(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, minCapacity, maxCapacity int32, roleArn string) error
	DeregisterScalableTarget(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error
	DescribeScalableTargets(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceIds []string, maxResults int32) ([]types.ScalableTarget, error)
	PutScalingPolicy(ctx context.Context, policyName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, policyType types.PolicyType, stepScalingPolicyConfiguration *types.StepScalingPolicyConfiguration, targetTrackingScalingPolicyConfiguration *types.TargetTrackingScalingPolicyConfiguration) (string, error)
	DescribeScalingPolicies(ctx context.Context, serviceNamespace types.ServiceNamespace, policyNames []string, maxResults int32) ([]types.ScalingPolicy, error)
	DeleteScalingPolicy(ctx context.Context, policyName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error
	PutScheduledAction(ctx context.Context, scheduledActionName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, schedule string, minCapacity, maxCapacity int32) error
	DescribeScheduledActions(ctx context.Context, scheduledActionNames []string, maxResults int32) ([]types.ScheduledAction, error)
	DeleteScheduledAction(ctx context.Context, scheduledActionName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error
}

// applicationAutoScalingClientImpl implements ApplicationAutoScalingClient using AWS SDK v2
type applicationAutoScalingClientImpl struct {
	client *applicationautoscaling.Client
}

// NewApplicationAutoScalingClient creates a new ApplicationAutoScaling client
func NewApplicationAutoScalingClient(cfg aws.Config) ApplicationAutoScalingClient {
	return &applicationAutoScalingClientImpl{
		client: applicationautoscaling.NewFromConfig(cfg),
	}
}

func (c *applicationAutoScalingClientImpl) RegisterScalableTarget(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, minCapacity, maxCapacity int32, roleArn string) error {
	_, err := c.client.RegisterScalableTarget(ctx, &applicationautoscaling.RegisterScalableTargetInput{
		ServiceNamespace:  serviceNamespace,
		ResourceId:        aws.String(resourceId),
		ScalableDimension: scalableDimension,
		MinCapacity:       aws.Int32(minCapacity),
		MaxCapacity:       aws.Int32(maxCapacity),
		RoleARN:           aws.String(roleArn),
	})
	return err
}

func (c *applicationAutoScalingClientImpl) DeregisterScalableTarget(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error {
	_, err := c.client.DeregisterScalableTarget(ctx, &applicationautoscaling.DeregisterScalableTargetInput{
		ServiceNamespace:  serviceNamespace,
		ResourceId:        aws.String(resourceId),
		ScalableDimension: scalableDimension,
	})
	return err
}

func (c *applicationAutoScalingClientImpl) DescribeScalableTargets(ctx context.Context, serviceNamespace types.ServiceNamespace, resourceIds []string, maxResults int32) ([]types.ScalableTarget, error) {
	var targets []types.ScalableTarget
	paginator := applicationautoscaling.NewDescribeScalableTargetsPaginator(c.client, &applicationautoscaling.DescribeScalableTargetsInput{
		ServiceNamespace: serviceNamespace,
		ResourceIds:      resourceIds,
		MaxResults:       aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		targets = append(targets, output.ScalableTargets...)
	}
	return targets, nil
}

func (c *applicationAutoScalingClientImpl) PutScalingPolicy(ctx context.Context, policyName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, policyType types.PolicyType, stepScalingPolicyConfiguration *types.StepScalingPolicyConfiguration, targetTrackingScalingPolicyConfiguration *types.TargetTrackingScalingPolicyConfiguration) (string, error) {
	output, err := c.client.PutScalingPolicy(ctx, &applicationautoscaling.PutScalingPolicyInput{
		PolicyName:                    aws.String(policyName),
		ServiceNamespace:              serviceNamespace,
		ResourceId:                    aws.String(resourceId),
		ScalableDimension:             scalableDimension,
		PolicyType:                    policyType,
		StepScalingPolicyConfiguration: stepScalingPolicyConfiguration,
		TargetTrackingScalingPolicyConfiguration: targetTrackingScalingPolicyConfiguration,
	})
	if err != nil {
		return "", err
	}
	return *output.PolicyARN, nil
}

func (c *applicationAutoScalingClientImpl) DescribeScalingPolicies(ctx context.Context, serviceNamespace types.ServiceNamespace, policyNames []string, maxResults int32) ([]types.ScalingPolicy, error) {
	var policies []types.ScalingPolicy
	paginator := applicationautoscaling.NewDescribeScalingPoliciesPaginator(c.client, &applicationautoscaling.DescribeScalingPoliciesInput{
		ServiceNamespace: serviceNamespace,
		PolicyNames:      policyNames,
		MaxResults:       aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		policies = append(policies, output.ScalingPolicies...)
	}
	return policies, nil
}

func (c *applicationAutoScalingClientImpl) DeleteScalingPolicy(ctx context.Context, policyName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error {
	_, err := c.client.DeleteScalingPolicy(ctx, &applicationautoscaling.DeleteScalingPolicyInput{
		PolicyName:        aws.String(policyName),
		ServiceNamespace:  serviceNamespace,
		ResourceId:        aws.String(resourceId),
		ScalableDimension: scalableDimension,
	})
	return err
}

func (c *applicationAutoScalingClientImpl) PutScheduledAction(ctx context.Context, scheduledActionName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension, schedule string, minCapacity, maxCapacity int32) error {
	_, err := c.client.PutScheduledAction(ctx, &applicationautoscaling.PutScheduledActionInput{
		ScheduledActionName:  aws.String(scheduledActionName),
		ServiceNamespace:    serviceNamespace,
		ResourceId:          aws.String(resourceId),
		ScalableDimension:   scalableDimension,
		Schedule:            aws.String(schedule),
		ScalableTargetAction: &types.ScalableTargetAction{
			MinCapacity: aws.Int32(minCapacity),
			MaxCapacity: aws.Int32(maxCapacity),
		},
	})
	return err
}

func (c *applicationAutoScalingClientImpl) DescribeScheduledActions(ctx context.Context, scheduledActionNames []string, maxResults int32) ([]types.ScheduledAction, error) {
	var actions []types.ScheduledAction
	paginator := applicationautoscaling.NewDescribeScheduledActionsPaginator(c.client, &applicationautoscaling.DescribeScheduledActionsInput{
		ScheduledActionNames: scheduledActionNames,
		MaxResults:           aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		actions = append(actions, output.ScheduledActions...)
	}
	return actions, nil
}

func (c *applicationAutoScalingClientImpl) DeleteScheduledAction(ctx context.Context, scheduledActionName string, serviceNamespace types.ServiceNamespace, resourceId string, scalableDimension types.ScalableDimension) error {
	_, err := c.client.DeleteScheduledAction(ctx, &applicationautoscaling.DeleteScheduledActionInput{
		ScheduledActionName: aws.String(scheduledActionName),
		ServiceNamespace:    serviceNamespace,
		ResourceId:          aws.String(resourceId),
		ScalableDimension:   scalableDimension,
	})
	return err
}