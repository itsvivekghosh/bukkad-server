package aws

import (
	"bytes"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	"github.com/aws/aws-sdk-go-v2/service/lambda/types"
)

// LambdaClient defines the interface for AWS Lambda operations
type LambdaClient interface {
	Invoke(ctx context.Context, functionName, payload string) (string, error)
	ListFunctions(ctx context.Context, maxResults int32) ([]types.FunctionConfiguration, error)
	CreateFunction(ctx context.Context, functionName, runtime, role, handler, codeS3Bucket, codeS3Key string) (string, error)
	DeleteFunction(ctx context.Context, functionName string) error
	InvokeAsync(ctx context.Context, functionName, payload string) error
}

// lambdaClientImpl implements LambdaClient using AWS SDK v2
type lambdaClientImpl struct {
	client *lambda.Client
}

// NewLambdaClient creates a new Lambda client
func NewLambdaClient(cfg aws.Config) LambdaClient {
	return &lambdaClientImpl{
		client: lambda.NewFromConfig(cfg),
	}
}

func (c *lambdaClientImpl) Invoke(ctx context.Context, functionName, payload string) (string, error) {
	payloadBytes := []byte(payload)
	output, err := c.client.Invoke(ctx, &lambda.InvokeInput{
		FunctionName: aws.String(functionName),
		Payload:      payloadBytes,
	})
	if err != nil {
		return "", err
	}
	return string(output.Payload), nil
}

func (c *lambdaClientImpl) ListFunctions(ctx context.Context, maxResults int32) ([]types.FunctionConfiguration, error) {
	var functions []types.FunctionConfiguration
	paginator := lambda.NewListFunctionsPaginator(c.client, &lambda.ListFunctionsInput{
		MaxItems: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		functions = append(functions, output.Functions...)
	}
	return functions, nil
}

func (c *lambdaClientImpl) CreateFunction(ctx context.Context, functionName, runtime, role, handler, codeS3Bucket, codeS3Key string) (string, error) {
	input := &lambda.CreateFunctionInput{
		FunctionName: aws.String(functionName),
		Runtime:      types.Runtime(runtime),
		Role:         aws.String(role),
		Handler:      aws.String(handler),
	}
	output, err := c.client.CreateFunction(ctx, input)
	if err != nil {
		return "", err
	}
	return *output.FunctionArn, nil
}

func (c *lambdaClientImpl) DeleteFunction(ctx context.Context, functionName string) error {
	_, err := c.client.DeleteFunction(ctx, &lambda.DeleteFunctionInput{
		FunctionName: aws.String(functionName),
	})
	return err
}

func (c *lambdaClientImpl) InvokeAsync(ctx context.Context, functionName, payload string) error {
	payloadBytes := []byte(payload)
	_, err := c.client.InvokeAsync(ctx, &lambda.InvokeAsyncInput{
		FunctionName: aws.String(functionName),
		InvokeArgs:   bytes.NewReader(payloadBytes),
	})
	return err
}
