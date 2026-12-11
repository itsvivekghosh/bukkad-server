package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/athena"
	"github.com/aws/aws-sdk-go-v2/service/athena/types"
)

// AthenaClient defines the interface for AWS Athena operations
type AthenaClient interface {
	ListWorkGroups(ctx context.Context, maxResults int32) ([]types.WorkGroupSummary, error)
	CreateWorkGroup(ctx context.Context, name, description, resultBucket string) error
	DeleteWorkGroup(ctx context.Context, name string) error
	GetWorkGroup(ctx context.Context, name string) (*types.WorkGroup, error)
	StartQueryExecution(ctx context.Context, query, database, workGroup string) (string, error)
	GetQueryExecution(ctx context.Context, executionID string) (*types.QueryExecution, error)
	GetQueryResults(ctx context.Context, executionID string, maxResults int32) ([]types.Row, error)
	ListNamedQueries(ctx context.Context, maxResults int32) ([]string, error)
	CreateNamedQuery(ctx context.Context, name, description, database, query string) (string, error)
	GetNamedQuery(ctx context.Context, queryID string) (*types.NamedQuery, error)
}

// athenaClientImpl implements AthenaClient using AWS SDK v2
type athenaClientImpl struct {
	client *athena.Client
}

// NewAthenaClient creates a new Athena client
func NewAthenaClient(cfg aws.Config) AthenaClient {
	return &athenaClientImpl{
		client: athena.NewFromConfig(cfg),
	}
}

func (c *athenaClientImpl) ListWorkGroups(ctx context.Context, maxResults int32) ([]types.WorkGroupSummary, error) {
	var groups []types.WorkGroupSummary
	paginator := athena.NewListWorkGroupsPaginator(c.client, &athena.ListWorkGroupsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		groups = append(groups, output.WorkGroups...)
	}
	return groups, nil
}

func (c *athenaClientImpl) CreateWorkGroup(ctx context.Context, name, description, resultBucket string) error {
	_, err := c.client.CreateWorkGroup(ctx, &athena.CreateWorkGroupInput{
		Name:        aws.String(name),
		Description: aws.String(description),
		Configuration: &types.WorkGroupConfiguration{
			ResultConfiguration: &types.ResultConfiguration{
				OutputLocation: aws.String(resultBucket),
			},
		},
	})
	return err
}

func (c *athenaClientImpl) DeleteWorkGroup(ctx context.Context, name string) error {
	_, err := c.client.DeleteWorkGroup(ctx, &athena.DeleteWorkGroupInput{
		WorkGroup: aws.String(name),
	})
	return err
}

func (c *athenaClientImpl) GetWorkGroup(ctx context.Context, name string) (*types.WorkGroup, error) {
	output, err := c.client.GetWorkGroup(ctx, &athena.GetWorkGroupInput{
		WorkGroup: aws.String(name),
	})
	if err != nil {
		return nil, err
	}
	return output.WorkGroup, nil
}

func (c *athenaClientImpl) StartQueryExecution(ctx context.Context, query, database, workGroup string) (string, error) {
	output, err := c.client.StartQueryExecution(ctx, &athena.StartQueryExecutionInput{
		QueryString: aws.String(query),
		QueryExecutionContext: &types.QueryExecutionContext{
			Database: aws.String(database),
		},
		WorkGroup: aws.String(workGroup),
	})
	if err != nil {
		return "", err
	}
	return *output.QueryExecutionId, nil
}

func (c *athenaClientImpl) GetQueryExecution(ctx context.Context, executionID string) (*types.QueryExecution, error) {
	output, err := c.client.GetQueryExecution(ctx, &athena.GetQueryExecutionInput{
		QueryExecutionId: aws.String(executionID),
	})
	if err != nil {
		return nil, err
	}
	return output.QueryExecution, nil
}

func (c *athenaClientImpl) GetQueryResults(ctx context.Context, executionID string, maxResults int32) ([]types.Row, error) {
	var rows []types.Row
	paginator := athena.NewGetQueryResultsPaginator(c.client, &athena.GetQueryResultsInput{
		QueryExecutionId: aws.String(executionID),
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		if output.ResultSet != nil {
			rows = append(rows, output.ResultSet.Rows...)
		}
	}
	return rows, nil
}

func (c *athenaClientImpl) ListNamedQueries(ctx context.Context, maxResults int32) ([]string, error) {
	var ids []string
	paginator := athena.NewListNamedQueriesPaginator(c.client, &athena.ListNamedQueriesInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		ids = append(ids, output.NamedQueryIds...)
	}
	return ids, nil
}

func (c *athenaClientImpl) CreateNamedQuery(ctx context.Context, name, description, database, query string) (string, error) {
	output, err := c.client.CreateNamedQuery(ctx, &athena.CreateNamedQueryInput{
		Name:        aws.String(name),
		Description: aws.String(description),
		Database:    aws.String(database),
		QueryString: aws.String(query),
	})
	if err != nil {
		return "", err
	}
	return *output.NamedQueryId, nil
}

func (c *athenaClientImpl) GetNamedQuery(ctx context.Context, queryID string) (*types.NamedQuery, error) {
	output, err := c.client.GetNamedQuery(ctx, &athena.GetNamedQueryInput{
		NamedQueryId: aws.String(queryID),
	})
	if err != nil {
		return nil, err
	}
	return output.NamedQuery, nil
}
