package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/aws/aws-sdk-go-v2/service/sfn/types"
)

// StepFunctionsClient defines the interface for Step Functions operations
type StepFunctionsClient interface {
	CreateStateMachine(ctx context.Context, name, definition, roleARN string) (*sfn.CreateStateMachineOutput, error)
	DeleteStateMachine(ctx context.Context, stateMachineARN string) error
	DescribeStateMachine(ctx context.Context, stateMachineARN string) (*sfn.DescribeStateMachineOutput, error)
	UpdateStateMachine(ctx context.Context, stateMachineARN, definition string) (*sfn.UpdateStateMachineOutput, error)
	ListStateMachines(ctx context.Context, maxResults int32) ([]types.StateMachineListItem, error)
	StartExecution(ctx context.Context, stateMachineARN, name, input string) (*sfn.StartExecutionOutput, error)
	DescribeExecution(ctx context.Context, executionARN string) (*sfn.DescribeExecutionOutput, error)
	StopExecution(ctx context.Context, executionARN string) (*sfn.StopExecutionOutput, error)
	ListExecutions(ctx context.Context, stateMachineARN string, maxResults int32) ([]types.ExecutionListItem, error)
}

// stepFunctionsClientImpl implements StepFunctionsClient using AWS SDK v2
type stepFunctionsClientImpl struct {
	client *sfn.Client
}

// NewStepFunctionsClient creates a new Step Functions client
func NewStepFunctionsClient(cfg aws.Config) StepFunctionsClient {
	return &stepFunctionsClientImpl{
		client: sfn.NewFromConfig(cfg),
	}
}

func (c *stepFunctionsClientImpl) CreateStateMachine(ctx context.Context, name, definition, roleARN string) (*sfn.CreateStateMachineOutput, error) {
	return c.client.CreateStateMachine(ctx, &sfn.CreateStateMachineInput{
		Name:         aws.String(name),
		Definition:   aws.String(definition),
		RoleArn:      aws.String(roleARN),
		Type:         types.StateMachineTypeStandard,
	})
}

func (c *stepFunctionsClientImpl) DeleteStateMachine(ctx context.Context, stateMachineARN string) error {
	_, err := c.client.DeleteStateMachine(ctx, &sfn.DeleteStateMachineInput{
		StateMachineArn: aws.String(stateMachineARN),
	})
	return err
}

func (c *stepFunctionsClientImpl) DescribeStateMachine(ctx context.Context, stateMachineARN string) (*sfn.DescribeStateMachineOutput, error) {
	return c.client.DescribeStateMachine(ctx, &sfn.DescribeStateMachineInput{
		StateMachineArn: aws.String(stateMachineARN),
	})
}

func (c *stepFunctionsClientImpl) UpdateStateMachine(ctx context.Context, stateMachineARN, definition string) (*sfn.UpdateStateMachineOutput, error) {
	return c.client.UpdateStateMachine(ctx, &sfn.UpdateStateMachineInput{
		StateMachineArn: aws.String(stateMachineARN),
		Definition:      aws.String(definition),
	})
}

func (c *stepFunctionsClientImpl) ListStateMachines(ctx context.Context, maxResults int32) ([]types.StateMachineListItem, error) {
	var machines []types.StateMachineListItem
	paginator := sfn.NewListStateMachinesPaginator(c.client, &sfn.ListStateMachinesInput{
		MaxResults: maxResults,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		machines = append(machines, output.StateMachines...)
	}
	return machines, nil
}

func (c *stepFunctionsClientImpl) StartExecution(ctx context.Context, stateMachineARN, name, input string) (*sfn.StartExecutionOutput, error) {
	return c.client.StartExecution(ctx, &sfn.StartExecutionInput{
		StateMachineArn: aws.String(stateMachineARN),
		Name:            aws.String(name),
		Input:           aws.String(input),
	})
}

func (c *stepFunctionsClientImpl) DescribeExecution(ctx context.Context, executionARN string) (*sfn.DescribeExecutionOutput, error) {
	return c.client.DescribeExecution(ctx, &sfn.DescribeExecutionInput{
		ExecutionArn: aws.String(executionARN),
	})
}

func (c *stepFunctionsClientImpl) StopExecution(ctx context.Context, executionARN string) (*sfn.StopExecutionOutput, error) {
	return c.client.StopExecution(ctx, &sfn.StopExecutionInput{
		ExecutionArn: aws.String(executionARN),
	})
}

func (c *stepFunctionsClientImpl) ListExecutions(ctx context.Context, stateMachineARN string, maxResults int32) ([]types.ExecutionListItem, error) {
	var executions []types.ExecutionListItem
	paginator := sfn.NewListExecutionsPaginator(c.client, &sfn.ListExecutionsInput{
		StateMachineArn: aws.String(stateMachineARN),
		MaxResults:      maxResults,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		executions = append(executions, output.Executions...)
	}
	return executions, nil
}