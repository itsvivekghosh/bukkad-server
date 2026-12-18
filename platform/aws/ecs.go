package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ecs"
	"github.com/aws/aws-sdk-go-v2/service/ecs/types"
)

// ECSClient defines the interface for AWS ECS operations
type ECSClient interface {
	ListClusters(ctx context.Context) ([]string, error)
	CreateCluster(ctx context.Context, name string) (string, error)
	DeleteCluster(ctx context.Context, clusterName string) error
	DescribeClusters(ctx context.Context, clusterNames []string) ([]types.Cluster, error)
	RegisterTaskDefinition(ctx context.Context, family, cpu, memory, containerName, image string) (string, error)
	RunTask(ctx context.Context, clusterName, taskDefinition string) (string, error)
	ListTasks(ctx context.Context, clusterName string) ([]string, error)
}

// ecsClientImpl implements ECSClient using AWS SDK v2
type ecsClientImpl struct {
	client *ecs.Client
}

// NewECSClient creates a new ECS client
func NewECSClient(cfg aws.Config) ECSClient {
	return &ecsClientImpl{
		client: ecs.NewFromConfig(cfg),
	}
}

func (c *ecsClientImpl) ListClusters(ctx context.Context) ([]string, error) {
	var clusters []string
	paginator := ecs.NewListClustersPaginator(c.client, &ecs.ListClustersInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		clusters = append(clusters, output.ClusterArns...)
	}
	return clusters, nil
}

func (c *ecsClientImpl) CreateCluster(ctx context.Context, name string) (string, error) {
	output, err := c.client.CreateCluster(ctx, &ecs.CreateClusterInput{
		ClusterName: aws.String(name),
	})
	if err != nil {
		return "", err
	}
	return *output.Cluster.ClusterArn, nil
}

func (c *ecsClientImpl) DeleteCluster(ctx context.Context, clusterName string) error {
	_, err := c.client.DeleteCluster(ctx, &ecs.DeleteClusterInput{
		Cluster: aws.String(clusterName),
	})
	return err
}

func (c *ecsClientImpl) DescribeClusters(ctx context.Context, clusterNames []string) ([]types.Cluster, error) {
	output, err := c.client.DescribeClusters(ctx, &ecs.DescribeClustersInput{
		Clusters: clusterNames,
	})
	if err != nil {
		return nil, err
	}
	return output.Clusters, nil
}

func (c *ecsClientImpl) RegisterTaskDefinition(ctx context.Context, family, cpu, memory, containerName, image string) (string, error) {
	output, err := c.client.RegisterTaskDefinition(ctx, &ecs.RegisterTaskDefinitionInput{
		Family:      aws.String(family),
		Cpu:         aws.String(cpu),
		Memory:      aws.String(memory),
		ContainerDefinitions: []types.ContainerDefinition{
			{
				Name:      aws.String(containerName),
				Image:     aws.String(image),
				Essential: aws.Bool(true),
			},
		},
	})
	if err != nil {
		return "", err
	}
	return *output.TaskDefinition.TaskDefinitionArn, nil
}

func (c *ecsClientImpl) RunTask(ctx context.Context, clusterName, taskDefinition string) (string, error) {
	output, err := c.client.RunTask(ctx, &ecs.RunTaskInput{
		Cluster:        aws.String(clusterName),
		TaskDefinition: aws.String(taskDefinition),
	})
	if err != nil {
		return "", err
	}
	return *output.Tasks[0].TaskArn, nil
}

func (c *ecsClientImpl) ListTasks(ctx context.Context, clusterName string) ([]string, error) {
	var tasks []string
	paginator := ecs.NewListTasksPaginator(c.client, &ecs.ListTasksInput{
		Cluster: aws.String(clusterName),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, output.TaskArns...)
	}
	return tasks, nil
}
