package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	"github.com/aws/aws-sdk-go-v2/service/route53/types"
)

// Route53Client defines the interface for Route53 operations
type Route53Client interface {
	CreateHostedZone(ctx context.Context, name, callerReference string, vpc *types.VPC) (*types.HostedZone, error)
	DescribeHostedZone(ctx context.Context, id string) (*types.HostedZone, error)
	DeleteHostedZone(ctx context.Context, id string) error
	ListHostedZones(ctx context.Context, maxItems int32) ([]types.HostedZone, error)
	ChangeResourceRecordSets(ctx context.Context, hostedZoneId string, changes []types.Change) (*types.ChangeInfo, error)
	ListResourceRecordSets(ctx context.Context, hostedZoneId string, maxItems int32) ([]types.ResourceRecordSet, error)
	CreateHealthCheck(ctx context.Context, callerReference string, healthCheckConfig *types.HealthCheckConfig) (*types.HealthCheck, error)
	DescribeHealthCheck(ctx context.Context, healthCheckId string) (*types.HealthCheck, error)
	DeleteHealthCheck(ctx context.Context, healthCheckId string) error
	ListHealthChecks(ctx context.Context, maxItems int32) ([]types.HealthCheck, error)
	GetChange(ctx context.Context, id string) (*types.ChangeInfo, error)
}

// route53ClientImpl implements Route53Client using AWS SDK v2
type route53ClientImpl struct {
	client *route53.Client
}

// NewRoute53Client creates a new Route53 client
func NewRoute53Client(cfg aws.Config) Route53Client {
	return &route53ClientImpl{
		client: route53.NewFromConfig(cfg),
	}
}

func (c *route53ClientImpl) CreateHostedZone(ctx context.Context, name, callerReference string, vpc *types.VPC) (*types.HostedZone, error) {
	input := &route53.CreateHostedZoneInput{
		Name:            aws.String(name),
		CallerReference: aws.String(callerReference),
	}
	if vpc != nil {
		input.VPC = vpc
	}
	output, err := c.client.CreateHostedZone(ctx, input)
	if err != nil {
		return nil, err
	}
	return output.HostedZone, nil
}

func (c *route53ClientImpl) DescribeHostedZone(ctx context.Context, id string) (*types.HostedZone, error) {
	output, err := c.client.GetHostedZone(ctx, &route53.GetHostedZoneInput{
		Id: aws.String(id),
	})
	if err != nil {
		return nil, err
	}
	return output.HostedZone, nil
}

func (c *route53ClientImpl) DeleteHostedZone(ctx context.Context, id string) error {
	_, err := c.client.DeleteHostedZone(ctx, &route53.DeleteHostedZoneInput{
		Id: aws.String(id),
	})
	return err
}

func (c *route53ClientImpl) ListHostedZones(ctx context.Context, maxItems int32) ([]types.HostedZone, error) {
	var zones []types.HostedZone
	paginator := route53.NewListHostedZonesPaginator(c.client, &route53.ListHostedZonesInput{
		MaxItems: aws.Int32(maxItems),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		zones = append(zones, output.HostedZones...)
	}
	return zones, nil
}

func (c *route53ClientImpl) ChangeResourceRecordSets(ctx context.Context, hostedZoneId string, changes []types.Change) (*types.ChangeInfo, error) {
	output, err := c.client.ChangeResourceRecordSets(ctx, &route53.ChangeResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneId),
		ChangeBatch:  &types.ChangeBatch{Changes: changes},
	})
	if err != nil {
		return nil, err
	}
	return output.ChangeInfo, nil
}

func (c *route53ClientImpl) ListResourceRecordSets(ctx context.Context, hostedZoneId string, maxItems int32) ([]types.ResourceRecordSet, error) {
	var records []types.ResourceRecordSet
	paginator := route53.NewListResourceRecordSetsPaginator(c.client, &route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneId),
		MaxItems:     aws.Int32(maxItems),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		records = append(records, output.ResourceRecordSets...)
	}
	return records, nil
}

func (c *route53ClientImpl) CreateHealthCheck(ctx context.Context, callerReference string, healthCheckConfig *types.HealthCheckConfig) (*types.HealthCheck, error) {
	output, err := c.client.CreateHealthCheck(ctx, &route53.CreateHealthCheckInput{
		CallerReference:  aws.String(callerReference),
		HealthCheckConfig: healthCheckConfig,
	})
	if err != nil {
		return nil, err
	}
	return output.HealthCheck, nil
}

func (c *route53ClientImpl) DescribeHealthCheck(ctx context.Context, healthCheckId string) (*types.HealthCheck, error) {
	output, err := c.client.GetHealthCheck(ctx, &route53.GetHealthCheckInput{
		HealthCheckId: aws.String(healthCheckId),
	})
	if err != nil {
		return nil, err
	}
	return output.HealthCheck, nil
}

func (c *route53ClientImpl) DeleteHealthCheck(ctx context.Context, healthCheckId string) error {
	_, err := c.client.DeleteHealthCheck(ctx, &route53.DeleteHealthCheckInput{
		HealthCheckId: aws.String(healthCheckId),
	})
	return err
}

func (c *route53ClientImpl) ListHealthChecks(ctx context.Context, maxItems int32) ([]types.HealthCheck, error) {
	var checks []types.HealthCheck
	paginator := route53.NewListHealthChecksPaginator(c.client, &route53.ListHealthChecksInput{
		MaxItems: aws.Int32(maxItems),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		checks = append(checks, output.HealthChecks...)
	}
	return checks, nil
}

func (c *route53ClientImpl) GetChange(ctx context.Context, id string) (*types.ChangeInfo, error) {
	output, err := c.client.GetChange(ctx, &route53.GetChangeInput{
		Id: aws.String(id),
	})
	if err != nil {
		return nil, err
	}
	return output.ChangeInfo, nil
}