package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoDBClient defines the interface for DynamoDB operations
type DynamoDBClient interface {
	PutItem(ctx context.Context, tableName string, item map[string]types.AttributeValue, conditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) error
	GetItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, consistentRead bool) (map[string]types.AttributeValue, error)
	DeleteItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, conditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) error
	UpdateItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, updateExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) (map[string]types.AttributeValue, error)
	Query(ctx context.Context, tableName string, indexName string, keyConditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue, limit int32, scanIndexForward bool) ([]map[string]types.AttributeValue, error)
	Scan(ctx context.Context, tableName string, filterExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue, limit int32) ([]map[string]types.AttributeValue, error)
	BatchGetItem(ctx context.Context, requestItems map[string]types.KeysAndAttributes) (map[string][]map[string]types.AttributeValue, error)
	BatchWriteItem(ctx context.Context, requestItems map[string][]types.WriteRequest) error
	CreateTable(ctx context.Context, tableName string, keySchema []types.KeySchemaElement, attributeDefinitions []types.AttributeDefinition, billingMode types.BillingMode, provisionedThroughput *types.ProvisionedThroughput) (*types.TableDescription, error)
	DeleteTable(ctx context.Context, tableName string) error
	DescribeTable(ctx context.Context, tableName string) (*types.TableDescription, error)
	ListTables(ctx context.Context, limit int32) ([]string, error)
}

// dynamoDBClientImpl implements DynamoDBClient using AWS SDK v2
type dynamoDBClientImpl struct {
	client *dynamodb.Client
}

// NewDynamoDBClient creates a new DynamoDB client
func NewDynamoDBClient(cfg aws.Config) DynamoDBClient {
	return &dynamoDBClientImpl{
		client: dynamodb.NewFromConfig(cfg),
	}
}

func (c *dynamoDBClientImpl) PutItem(ctx context.Context, tableName string, item map[string]types.AttributeValue, conditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) error {
	input := &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	}
	if conditionExpression != "" {
		input.ConditionExpression = aws.String(conditionExpression)
	}
	if expressionAttributeNames != nil {
		input.ExpressionAttributeNames = expressionAttributeNames
	}
	if expressionAttributeValues != nil {
		input.ExpressionAttributeValues = expressionAttributeValues
	}
	_, err := c.client.PutItem(ctx, input)
	return err
}

func (c *dynamoDBClientImpl) GetItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, consistentRead bool) (map[string]types.AttributeValue, error) {
	output, err := c.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(tableName),
		Key:            key,
		ConsistentRead: aws.Bool(consistentRead),
	})
	if err != nil {
		return nil, err
	}
	return output.Item, nil
}

func (c *dynamoDBClientImpl) DeleteItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, conditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) error {
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key:       key,
	}
	if conditionExpression != "" {
		input.ConditionExpression = aws.String(conditionExpression)
	}
	if expressionAttributeNames != nil {
		input.ExpressionAttributeNames = expressionAttributeNames
	}
	if expressionAttributeValues != nil {
		input.ExpressionAttributeValues = expressionAttributeValues
	}
	_, err := c.client.DeleteItem(ctx, input)
	return err
}

func (c *dynamoDBClientImpl) UpdateItem(ctx context.Context, tableName string, key map[string]types.AttributeValue, updateExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue) (map[string]types.AttributeValue, error) {
	output, err := c.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:                 aws.String(tableName),
		Key:                       key,
		UpdateExpression:          aws.String(updateExpression),
		ExpressionAttributeNames:  expressionAttributeNames,
		ExpressionAttributeValues: expressionAttributeValues,
		ReturnValues:              types.ReturnValueAllNew,
	})
	if err != nil {
		return nil, err
	}
	return output.Attributes, nil
}

func (c *dynamoDBClientImpl) Query(ctx context.Context, tableName string, indexName string, keyConditionExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue, limit int32, scanIndexForward bool) ([]map[string]types.AttributeValue, error) {
	input := &dynamodb.QueryInput{
		TableName:                 aws.String(tableName),
		KeyConditionExpression:    aws.String(keyConditionExpression),
		ExpressionAttributeNames:  expressionAttributeNames,
		ExpressionAttributeValues: expressionAttributeValues,
		ScanIndexForward:          aws.Bool(scanIndexForward),
	}
	if indexName != "" {
		input.IndexName = aws.String(indexName)
	}
	if limit > 0 {
		input.Limit = aws.Int32(limit)
	}

	var items []map[string]types.AttributeValue
	paginator := dynamodb.NewQueryPaginator(c.client, input)
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, output.Items...)
		if limit > 0 && int32(len(items)) >= limit {
			break
		}
	}
	if limit > 0 && int32(len(items)) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (c *dynamoDBClientImpl) Scan(ctx context.Context, tableName string, filterExpression string, expressionAttributeNames map[string]string, expressionAttributeValues map[string]types.AttributeValue, limit int32) ([]map[string]types.AttributeValue, error) {
	input := &dynamodb.ScanInput{
		TableName:                 aws.String(tableName),
		FilterExpression:          aws.String(filterExpression),
		ExpressionAttributeNames:  expressionAttributeNames,
		ExpressionAttributeValues: expressionAttributeValues,
	}
	if limit > 0 {
		input.Limit = aws.Int32(limit)
	}

	var items []map[string]types.AttributeValue
	paginator := dynamodb.NewScanPaginator(c.client, input)
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		items = append(items, output.Items...)
		if limit > 0 && int32(len(items)) >= limit {
			break
		}
	}
	if limit > 0 && int32(len(items)) > limit {
		items = items[:limit]
	}
	return items, nil
}

func (c *dynamoDBClientImpl) BatchGetItem(ctx context.Context, requestItems map[string]types.KeysAndAttributes) (map[string][]map[string]types.AttributeValue, error) {
	output, err := c.client.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
		RequestItems: requestItems,
	})
	if err != nil {
		return nil, err
	}
	return output.Responses, nil
}

func (c *dynamoDBClientImpl) BatchWriteItem(ctx context.Context, requestItems map[string][]types.WriteRequest) error {
	_, err := c.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: requestItems,
	})
	return err
}

func (c *dynamoDBClientImpl) CreateTable(ctx context.Context, tableName string, keySchema []types.KeySchemaElement, attributeDefinitions []types.AttributeDefinition, billingMode types.BillingMode, provisionedThroughput *types.ProvisionedThroughput) (*types.TableDescription, error) {
	input := &dynamodb.CreateTableInput{
		TableName:            aws.String(tableName),
		KeySchema:            keySchema,
		AttributeDefinitions: attributeDefinitions,
		BillingMode:          billingMode,
	}
	if provisionedThroughput != nil {
		input.ProvisionedThroughput = provisionedThroughput
	}
	output, err := c.client.CreateTable(ctx, input)
	if err != nil {
		return nil, err
	}
	return output.TableDescription, nil
}

func (c *dynamoDBClientImpl) DeleteTable(ctx context.Context, tableName string) error {
	_, err := c.client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	return err
}

func (c *dynamoDBClientImpl) DescribeTable(ctx context.Context, tableName string) (*types.TableDescription, error) {
	output, err := c.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		return nil, err
	}
	return output.Table, nil
}

func (c *dynamoDBClientImpl) ListTables(ctx context.Context, limit int32) ([]string, error) {
	var tables []string
	paginator := dynamodb.NewListTablesPaginator(c.client, &dynamodb.ListTablesInput{
		Limit: aws.Int32(limit),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		tables = append(tables, output.TableNames...)
	}
	return tables, nil
}