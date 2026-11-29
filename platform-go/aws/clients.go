package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	"github.com/aws/aws-sdk-go-v2/service/cloudtrail"
	"github.com/aws/aws-sdk-go-v2/service/guardduty"
	"github.com/aws/aws-sdk-go-v2/service/securityhub"
	"github.com/aws/aws-sdk-go-v2/service/wafv2"
)

// CloudFrontTypedClient wraps CloudFront operations.
type CloudFrontTypedClient struct {
	client *cloudfront.Client
}

// NewCloudFrontTypedClient creates a new CloudFront typed client.
func NewCloudFrontTypedClient(svc *AwsService) *CloudFrontTypedClient {
	return &CloudFrontTypedClient{client: cloudfront.NewFromConfig(svc.Client())}
}

// CreateInvalidation creates a CloudFront invalidation.
func (c *CloudFrontTypedClient) CreateInvalidation(ctx context.Context, distributionId string, paths []string) (string, error) {
	input := &cloudfront.CreateInvalidationInput{
		DistributionId: &distributionId,
		InvalidationBatch: &types.InvalidationBatch{
			Paths: &types.Paths{
				Quantity: aws.Int32(int32(len(paths))),
				Items:    paths,
			},
			CallerReference: aws.String(time.Now().Format("20060102150405")),
		},
	}
	out, err := c.client.CreateInvalidation(ctx, input)
	if err != nil {
		return "", err
	}
	return *out.Invalidation.Id, nil
}

// GetDistribution gets a CloudFront distribution.
func (c *CloudFrontTypedClient) GetDistribution(ctx context.Context, distributionId string) (*types.Distribution, error) {
	out, err := c.client.GetDistribution(ctx, &cloudfront.GetDistributionInput{
		Id: aws.String(distributionId),
	})
	if err != nil {
		return nil, err
	}
	return out.Distribution, nil
}

// CloudTrailTypedClient wraps CloudTrail operations.
type CloudTrailTypedClient struct {
	client *cloudtrail.Client
}

func NewCloudTrailTypedClient(svc *AwsService) *CloudTrailTypedClient {
	return &CloudTrailTypedClient{client: cloudtrail.NewFromConfig(svc.Client())}
}

// LookupEvents looks up CloudTrail events.
func (c *CloudTrailTypedClient) LookupEvents(ctx context.Context, maxResults int32) ([]types.Event, error) {
	out, err := c.client.LookupEvents(ctx, &cloudtrail.LookupEventsInput{
		MaxResults: aws.Int32(maxResults),
	})
	if err != nil {
		return nil, err
	}
	return out.Events, nil
}

// GuardDutyTypedClient wraps GuardDuty operations.
type GuardDutyTypedClient struct {
	client *guardduty.Client
}

func NewGuardDutyTypedClient(svc *AwsService) *GuardDutyTypedClient {
	return &GuardDutyTypedClient{client: guardduty.NewFromConfig(svc.Client())}
}

// ListDetectors lists GuardDuty detectors.
func (c *GuardDutyTypedClient) ListDetectors(ctx context.Context) ([]string, error) {
	out, err := c.client.ListDetectors(ctx, &guardduty.ListDetectorsInput{})
	if err != nil {
		return nil, err
	}
	return out.DetectorIds, nil
}

// SecurityHubTypedClient wraps SecurityHub operations.
type SecurityHubTypedClient struct {
	client *securityhub.Client
}

func NewSecurityHubTypedClient(svc *AwsService) *SecurityHubTypedClient {
	return &SecurityHubTypedClient{client: securityhub.NewFromConfig(svc.Client())}
}

// ListEnabledProducts returns enabled product ARNs.
func (c *SecurityHubTypedClient) ListEnabledProducts(ctx context.Context) ([]string, error) {
	out, err := c.client.ListEnabledProducts(ctx, &securityhub.ListEnabledProductsInput{})
	if err != nil {
		return nil, err
	}
	arns := make([]string, len(out.ProductSubscriptions))
	for i, p := range out.ProductSubscriptions {
		arns[i] = *p.ProductArn
	}
	return arns, nil
}

// WafV2TypedClient wraps WAFv2 operations.
type WafV2TypedClient struct {
	client *wafv2.Client
}

func NewWafV2TypedClient(svc *AwsService) *WafV2TypedClient {
	return &WafV2TypedClient{client: wafv2.NewFromConfig(svc.Client())}
}

// GetWebACL returns a WebACL by name.
func (c *WafV2TypedClient) GetWebAcl(ctx context.Context, name, scope string) (*types.WebACL, error) {
	out, err := c.client.GetWebACL(ctx, &wafv2.GetWebACLInput{
		Name:  aws.String(name),
		Scope: types.Scope(scope),
	})
	if err != nil {
		return nil, err
	}
	return out.WebACL, nil
}