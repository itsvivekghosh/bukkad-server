package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
)

// EKSClient defines the interface for AWS EKS operations
type EKSClient interface {
	ListClusters(ctx context.Context) ([]string, error)
	CreateCluster(ctx context.Context, name, roleARN, subnetIDs string) (string, error)
	DeleteCluster(ctx context.Context, name string) error
	DescribeCluster(ctx context.Context, name string) (*types.Cluster, error)
	CreateNodegroup(ctx context.Context, clusterName, nodeGroupName, nodeRoleARN, subnetIDs, instanceTypes string, desiredSize int32) (string, error)
	DeleteNodegroup(ctx context.Context, clusterName, nodeGroupName string) error
}

// eksClientImpl implements EKSClient using AWS SDK v2
type eksClientImpl struct {
	client *eks.Client
}

// NewEKSClient creates a new EKS client
func NewEKSClient(cfg aws.Config) EKSClient {
	return &eksClientImpl{
		client: eks.NewFromConfig(cfg),
	}
}

func (c *eksClientImpl) ListClusters(ctx context.Context) ([]string, error) {
	var clusters []string
	paginator := eks.NewListClustersPaginator(c.client, &eks.ListClustersInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		clusters = append(clusters, output.Clusters...)
	}
	return clusters, nil
}

func (c *eksClientImpl) CreateCluster(ctx context.Context, name, roleARN, subnetIDs string) (string, error) {
	subnetList := []string{subnetIDs}
	output, err := c.client.CreateCluster(ctx, &eks.CreateClusterInput{
		Name:   aws.String(name),
		RoleArn: aws.String(roleARN),
		ResourcesVpcConfig: &types.VpcConfigRequest{
			SubnetIds: subnetList,
		},
	})
	if err != nil {
		return "", err
	}
	return *output.Cluster.Arn, nil
}

func (c *eksClientImpl) DeleteCluster(ctx context.Context, name string) error {
	_, err := c.client.DeleteCluster(ctx, &eks.DeleteClusterInput{
		Name: aws.String(name),
	})
	return err
}

func (c *eksClientImpl) DescribeCluster(ctx context.Context, name string) (*types.Cluster, error) {
	output, err := c.client.DescribeCluster(ctx, &eks.DescribeClusterInput{
		Name: aws.String(name),
	})
	if err != nil {
		return nil, err
	}
	return output.Cluster, nil
}

func (c *eksClientImpl) CreateNodegroup(ctx context.Context, clusterName, nodeGroupName, nodeRoleARN, subnetIDs, instanceTypes string, desiredSize int32) (string, error) {
	subnetList := []string{subnetIDs}
	instanceTypesList := []string{instanceTypes}
	output, err := c.client.CreateNodegroup(ctx, &eks.CreateNodegroupInput{
		ClusterName:   aws.String(clusterName),
		NodegroupName: aws.String(nodeGroupName),
		Subnets:       subnetList,
		InstanceTypes: instanceTypesList,
	})
	if err != nil {
		return "", err
	}
	return *output.Nodegroup.NodegroupArn, nil
}

func (c *eksClientImpl) DeleteNodegroup(ctx context.Context, clusterName, nodeGroupName string) error {
	_, err := c.client.DeleteNodegroup(ctx, &eks.DeleteNodegroupInput{
		ClusterName:   aws.String(clusterName),
		NodegroupName: aws.String(nodeGroupName),
	})
	return err
}
