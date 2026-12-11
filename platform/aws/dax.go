package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dax"
	"github.com/aws/aws-sdk-go-v2/service/dax/types"
)

// DAXClient defines the interface for DAX operations
type DAXClient interface {
	CreateCluster(ctx context.Context, clusterName, nodeType string, replicationFactor int32) (*dax.CreateClusterOutput, error)
	DeleteCluster(ctx context.Context, clusterName string) (*dax.DeleteClusterOutput, error)
	DescribeClusters(ctx context.Context) ([]types.Cluster, error)
	IncreaseReplicationFactor(ctx context.Context, clusterName string, newReplicationFactor int32) (*dax.IncreaseReplicationFactorOutput, error)
	DecreaseReplicationFactor(ctx context.Context, clusterName string, newReplicationFactor int32) (*dax.DecreaseReplicationFactorOutput, error)
	CreateParameterGroup(ctx context.Context, parameterGroupName, description string) (*dax.CreateParameterGroupOutput, error)
	DeleteParameterGroup(ctx context.Context, parameterGroupName string) (*dax.DeleteParameterGroupOutput, error)
	DescribeParameterGroups(ctx context.Context) ([]types.ParameterGroup, error)
	CreateSubnetGroup(ctx context.Context, subnetGroupName, description string, subnetIDs []string) (*dax.CreateSubnetGroupOutput, error)
	DeleteSubnetGroup(ctx context.Context, subnetGroupName string) (*dax.DeleteSubnetGroupOutput, error)
	DescribeSubnetGroups(ctx context.Context) ([]types.SubnetGroup, error)
}

// daxClientImpl implements DAXClient using AWS SDK v2
type daxClientImpl struct {
	client *dax.Client
}

// NewDAXClient creates a new DAX client
func NewDAXClient(cfg aws.Config) DAXClient {
	return &daxClientImpl{
		client: dax.NewFromConfig(cfg),
	}
}

func (c *daxClientImpl) CreateCluster(ctx context.Context, clusterName, nodeType string, replicationFactor int32) (*dax.CreateClusterOutput, error) {
	return c.client.CreateCluster(ctx, &dax.CreateClusterInput{
		ClusterName:       aws.String(clusterName),
		NodeType:          aws.String(nodeType),
		ReplicationFactor: replicationFactor,
	})
}

func (c *daxClientImpl) DeleteCluster(ctx context.Context, clusterName string) (*dax.DeleteClusterOutput, error) {
	return c.client.DeleteCluster(ctx, &dax.DeleteClusterInput{
		ClusterName: aws.String(clusterName),
	})
}

func (c *daxClientImpl) DescribeClusters(ctx context.Context) ([]types.Cluster, error) {
	output, err := c.client.DescribeClusters(ctx, &dax.DescribeClustersInput{})
	if err != nil {
		return nil, err
	}
	return output.Clusters, nil
}

func (c *daxClientImpl) IncreaseReplicationFactor(ctx context.Context, clusterName string, newReplicationFactor int32) (*dax.IncreaseReplicationFactorOutput, error) {
	return c.client.IncreaseReplicationFactor(ctx, &dax.IncreaseReplicationFactorInput{
		ClusterName:           aws.String(clusterName),
		NewReplicationFactor:  newReplicationFactor,
	})
}

func (c *daxClientImpl) DecreaseReplicationFactor(ctx context.Context, clusterName string, newReplicationFactor int32) (*dax.DecreaseReplicationFactorOutput, error) {
	return c.client.DecreaseReplicationFactor(ctx, &dax.DecreaseReplicationFactorInput{
		ClusterName:           aws.String(clusterName),
		NewReplicationFactor:  newReplicationFactor,
	})
}

func (c *daxClientImpl) CreateParameterGroup(ctx context.Context, parameterGroupName, description string) (*dax.CreateParameterGroupOutput, error) {
	return c.client.CreateParameterGroup(ctx, &dax.CreateParameterGroupInput{
		ParameterGroupName: aws.String(parameterGroupName),
		Description:        aws.String(description),
	})
}

func (c *daxClientImpl) DeleteParameterGroup(ctx context.Context, parameterGroupName string) (*dax.DeleteParameterGroupOutput, error) {
	return c.client.DeleteParameterGroup(ctx, &dax.DeleteParameterGroupInput{
		ParameterGroupName: aws.String(parameterGroupName),
	})
}

func (c *daxClientImpl) DescribeParameterGroups(ctx context.Context) ([]types.ParameterGroup, error) {
	output, err := c.client.DescribeParameterGroups(ctx, &dax.DescribeParameterGroupsInput{})
	if err != nil {
		return nil, err
	}
	return output.ParameterGroups, nil
}

func (c *daxClientImpl) CreateSubnetGroup(ctx context.Context, subnetGroupName, description string, subnetIDs []string) (*dax.CreateSubnetGroupOutput, error) {
	return c.client.CreateSubnetGroup(ctx, &dax.CreateSubnetGroupInput{
		SubnetGroupName: aws.String(subnetGroupName),
		Description:     aws.String(description),
		SubnetIds:       subnetIDs,
	})
}

func (c *daxClientImpl) DeleteSubnetGroup(ctx context.Context, subnetGroupName string) (*dax.DeleteSubnetGroupOutput, error) {
	return c.client.DeleteSubnetGroup(ctx, &dax.DeleteSubnetGroupInput{
		SubnetGroupName: aws.String(subnetGroupName),
	})
}

func (c *daxClientImpl) DescribeSubnetGroups(ctx context.Context) ([]types.SubnetGroup, error) {
	output, err := c.client.DescribeSubnetGroups(ctx, &dax.DescribeSubnetGroupsInput{})
	if err != nil {
		return nil, err
	}
	return output.SubnetGroups, nil
}