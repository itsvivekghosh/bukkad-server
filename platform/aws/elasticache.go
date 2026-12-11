package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/aws/aws-sdk-go-v2/service/elasticache/types"
)

// ElastiCacheClient defines the interface for AWS ElastiCache operations
type ElastiCacheClient interface {
	DescribeCacheClusters(ctx context.Context) ([]types.CacheCluster, error)
	CreateCacheCluster(ctx context.Context, clusterID, engine, nodeType string, numCacheNodes int32) (string, error)
	DeleteCacheCluster(ctx context.Context, clusterID string) error
	DescribeCacheCluster(ctx context.Context, clusterID string) (*types.CacheCluster, error)
}

// elasticacheClientImpl implements ElastiCacheClient using AWS SDK v2
type elasticacheClientImpl struct {
	client *elasticache.Client
}

// NewElastiCacheClient creates a new ElastiCache client
func NewElastiCacheClient(cfg aws.Config) ElastiCacheClient {
	return &elasticacheClientImpl{
		client: elasticache.NewFromConfig(cfg),
	}
}

func (c *elasticacheClientImpl) DescribeCacheClusters(ctx context.Context) ([]types.CacheCluster, error) {
	var clusters []types.CacheCluster
	paginator := elasticache.NewDescribeCacheClustersPaginator(c.client, &elasticache.DescribeCacheClustersInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		clusters = append(clusters, output.CacheClusters...)
	}
	return clusters, nil
}

func (c *elasticacheClientImpl) CreateCacheCluster(ctx context.Context, clusterID, engine, nodeType string, numCacheNodes int32) (string, error) {
	output, err := c.client.CreateCacheCluster(ctx, &elasticache.CreateCacheClusterInput{
		CacheClusterId:   aws.String(clusterID),
		Engine:           aws.String(engine),
		CacheNodeType:    aws.String(nodeType),
		NumCacheNodes:    aws.Int32(numCacheNodes),
	})
	if err != nil {
		return "", err
	}
	return *output.CacheCluster.CacheClusterId, nil
}

func (c *elasticacheClientImpl) DeleteCacheCluster(ctx context.Context, clusterID string) error {
	_, err := c.client.DeleteCacheCluster(ctx, &elasticache.DeleteCacheClusterInput{
		CacheClusterId: aws.String(clusterID),
	})
	return err
}

func (c *elasticacheClientImpl) DescribeCacheCluster(ctx context.Context, clusterID string) (*types.CacheCluster, error) {
	output, err := c.client.DescribeCacheClusters(ctx, &elasticache.DescribeCacheClustersInput{
		CacheClusterId: aws.String(clusterID),
	})
	if err != nil {
		return nil, err
	}
	if len(output.CacheClusters) == 0 {
		return nil, nil
	}
	return &output.CacheClusters[0], nil
}
