package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
)

// CloudFrontClient defines the interface for CloudFront operations
type CloudFrontClient interface {
	ListDistributions(ctx context.Context, maxItems int32) ([]types.DistributionSummary, error)
	CreateDistribution(ctx context.Context, config *types.DistributionConfig) (*types.Distribution, error)
	GetDistribution(ctx context.Context, id string) (*types.Distribution, error)
	DeleteDistribution(ctx context.Context, id string, ifMatch string) error
	CreateInvalidation(ctx context.Context, distributionId string, paths []string) (*types.Invalidation, error)
	GetInvalidation(ctx context.Context, distributionId string, id string) (*types.Invalidation, error)
	ListInvalidations(ctx context.Context, distributionId string, maxItems int32) ([]types.InvalidationSummary, error)
}

// cloudFrontClientImpl implements CloudFrontClient using AWS SDK v2
type cloudFrontClientImpl struct {
	client *cloudfront.Client
}

// NewCloudFrontClient creates a new CloudFront client
func NewCloudFrontClient(cfg aws.Config) CloudFrontClient {
	return &cloudFrontClientImpl{
		client: cloudfront.NewFromConfig(cfg),
	}
}

func (c *cloudFrontClientImpl) ListDistributions(ctx context.Context, maxItems int32) ([]types.DistributionSummary, error) {
	var distributions []types.DistributionSummary
	paginator := cloudfront.NewListDistributionsPaginator(c.client, &cloudfront.ListDistributionsInput{
		MaxItems: aws.Int32(maxItems),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		if output.DistributionList != nil {
			distributions = append(distributions, output.DistributionList.Items...)
		}
	}
	return distributions, nil
}

func (c *cloudFrontClientImpl) CreateDistribution(ctx context.Context, config *types.DistributionConfig) (*types.Distribution, error) {
	output, err := c.client.CreateDistribution(ctx, &cloudfront.CreateDistributionInput{
		DistributionConfig: config,
	})
	if err != nil {
		return nil, err
	}
	return output.Distribution, nil
}

func (c *cloudFrontClientImpl) GetDistribution(ctx context.Context, id string) (*types.Distribution, error) {
	output, err := c.client.GetDistribution(ctx, &cloudfront.GetDistributionInput{
		Id: aws.String(id),
	})
	if err != nil {
		return nil, err
	}
	return output.Distribution, nil
}

func (c *cloudFrontClientImpl) DeleteDistribution(ctx context.Context, id string, ifMatch string) error {
	_, err := c.client.DeleteDistribution(ctx, &cloudfront.DeleteDistributionInput{
		Id:      aws.String(id),
		IfMatch: aws.String(ifMatch),
	})
	return err
}

func (c *cloudFrontClientImpl) CreateInvalidation(ctx context.Context, distributionId string, paths []string) (*types.Invalidation, error) {
	pathItems := make([]string, len(paths))
	copy(pathItems, paths)
	output, err := c.client.CreateInvalidation(ctx, &cloudfront.CreateInvalidationInput{
		DistributionId: aws.String(distributionId),
		InvalidationBatch: &types.InvalidationBatch{
			Paths: &types.Paths{
				Quantity: aws.Int32(int32(len(pathItems))),
				Items:    pathItems,
			},
			CallerReference: aws.String("invalidation-" + aws.ToString(aws.String("ref"))),
		},
	})
	if err != nil {
		return nil, err
	}
	return output.Invalidation, nil
}

func (c *cloudFrontClientImpl) GetInvalidation(ctx context.Context, distributionId string, id string) (*types.Invalidation, error) {
	output, err := c.client.GetInvalidation(ctx, &cloudfront.GetInvalidationInput{
		DistributionId: aws.String(distributionId),
		Id:             aws.String(id),
	})
	if err != nil {
		return nil, err
	}
	return output.Invalidation, nil
}

func (c *cloudFrontClientImpl) ListInvalidations(ctx context.Context, distributionId string, maxItems int32) ([]types.InvalidationSummary, error) {
	var invalidations []types.InvalidationSummary
	paginator := cloudfront.NewListInvalidationsPaginator(c.client, &cloudfront.ListInvalidationsInput{
		DistributionId: aws.String(distributionId),
		MaxItems:       aws.Int32(maxItems),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		if output.InvalidationList != nil {
			invalidations = append(invalidations, output.InvalidationList.Items...)
		}
	}
	return invalidations, nil
}