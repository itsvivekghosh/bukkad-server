package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pipes"
	"github.com/aws/aws-sdk-go-v2/service/pipes/types"
)

// PipesClient defines the interface for EventBridge Pipes operations
type PipesClient interface {
	CreatePipe(ctx context.Context, name, roleARN, sourceARN, targetARN string) (*pipes.CreatePipeOutput, error)
	DeletePipe(ctx context.Context, name string) (*pipes.DeletePipeOutput, error)
	DescribePipe(ctx context.Context, name string) (*pipes.DescribePipeOutput, error)
	ListPipes(ctx context.Context, limit int32) ([]types.Pipe, error)
	StartPipe(ctx context.Context, name string) (*pipes.StartPipeOutput, error)
	StopPipe(ctx context.Context, name string) (*pipes.StopPipeOutput, error)
	TagResource(ctx context.Context, resourceARN string, tags map[string]string) (*pipes.TagResourceOutput, error)
	UntagResource(ctx context.Context, resourceARN string, tagKeys []string) (*pipes.UntagResourceOutput, error)
}

// pipesClientImpl implements PipesClient using AWS SDK v2
type pipesClientImpl struct {
	client *pipes.Client
}

// NewPipesClient creates a new EventBridge Pipes client
func NewPipesClient(cfg aws.Config) PipesClient {
	return &pipesClientImpl{
		client: pipes.NewFromConfig(cfg),
	}
}

func (c *pipesClientImpl) CreatePipe(ctx context.Context, name, roleARN, sourceARN, targetARN string) (*pipes.CreatePipeOutput, error) {
	return c.client.CreatePipe(ctx, &pipes.CreatePipeInput{
		Name:        aws.String(name),
		RoleArn:     aws.String(roleARN),
		Source:      aws.String(sourceARN),
		Target:      aws.String(targetARN),
		DesiredState: types.RequestedPipeStateRunning,
	})
}

func (c *pipesClientImpl) DeletePipe(ctx context.Context, name string) (*pipes.DeletePipeOutput, error) {
	return c.client.DeletePipe(ctx, &pipes.DeletePipeInput{
		Name: aws.String(name),
	})
}

func (c *pipesClientImpl) DescribePipe(ctx context.Context, name string) (*pipes.DescribePipeOutput, error) {
	return c.client.DescribePipe(ctx, &pipes.DescribePipeInput{
		Name: aws.String(name),
	})
}

func (c *pipesClientImpl) ListPipes(ctx context.Context, limit int32) ([]types.Pipe, error) {
	var pipesList []types.Pipe
	paginator := pipes.NewListPipesPaginator(c.client, &pipes.ListPipesInput{
		Limit: aws.Int32(limit),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		pipesList = append(pipesList, output.Pipes...)
	}
	return pipesList, nil
}

func (c *pipesClientImpl) StartPipe(ctx context.Context, name string) (*pipes.StartPipeOutput, error) {
	return c.client.StartPipe(ctx, &pipes.StartPipeInput{
		Name: aws.String(name),
	})
}

func (c *pipesClientImpl) StopPipe(ctx context.Context, name string) (*pipes.StopPipeOutput, error) {
	return c.client.StopPipe(ctx, &pipes.StopPipeInput{
		Name: aws.String(name),
	})
}

func (c *pipesClientImpl) TagResource(ctx context.Context, resourceARN string, tags map[string]string) (*pipes.TagResourceOutput, error) {
	return c.client.TagResource(ctx, &pipes.TagResourceInput{
		ResourceArn: aws.String(resourceARN),
		Tags:        tags,
	})
}

func (c *pipesClientImpl) UntagResource(ctx context.Context, resourceARN string, tagKeys []string) (*pipes.UntagResourceOutput, error) {
	return c.client.UntagResource(ctx, &pipes.UntagResourceInput{
		ResourceArn: aws.String(resourceARN),
		TagKeys:     tagKeys,
	})
}