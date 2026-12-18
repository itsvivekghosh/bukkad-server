package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/glue"
	"github.com/aws/aws-sdk-go-v2/service/glue/types"
)

// GlueClient defines the interface for AWS Glue operations
type GlueClient interface {
	GetDatabases(ctx context.Context, maxResults int32) ([]types.Database, error)
	CreateDatabase(ctx context.Context, name, description, locationURI string) error
	DeleteDatabase(ctx context.Context, name string) error
	GetDatabase(ctx context.Context, name string) (*types.Database, error)
	GetTables(ctx context.Context, databaseName string, maxResults int32) ([]types.Table, error)
	CreateTable(ctx context.Context, databaseName string, table *types.TableInput) error
	DeleteTable(ctx context.Context, databaseName, tableName string) error
	GetTable(ctx context.Context, databaseName, tableName string) (*types.Table, error)
	GetPartitions(ctx context.Context, databaseName, tableName string, maxResults int32) ([]types.Partition, error)
	CreatePartition(ctx context.Context, databaseName, tableName string, partition *types.PartitionInput) error
	BatchCreatePartition(ctx context.Context, databaseName, tableName string, partitions []types.PartitionInput) error
	GetCrawlers(ctx context.Context, maxResults int32) ([]types.Crawler, error)
	CreateCrawler(ctx context.Context, name, role, databaseName, tablePrefix string, targets *types.CrawlerTargets) error
	StartCrawler(ctx context.Context, name string) error
	StopCrawler(ctx context.Context, name string) error
	GetCrawler(ctx context.Context, name string) (*types.Crawler, error)
	GetJobs(ctx context.Context, maxResults int32) ([]types.Job, error)
	StartJobRun(ctx context.Context, jobName string) (string, error)
	GetJobRun(ctx context.Context, jobName, runID string) (*types.JobRun, error)
}

// glueClientImpl implements GlueClient using AWS SDK v2
type glueClientImpl struct {
	client *glue.Client
}

// NewGlueClient creates a new Glue client
func NewGlueClient(cfg aws.Config) GlueClient {
	return &glueClientImpl{
		client: glue.NewFromConfig(cfg),
	}
}

func (c *glueClientImpl) GetDatabases(ctx context.Context, maxResults int32) ([]types.Database, error) {
	var dbs []types.Database
	paginator := glue.NewGetDatabasesPaginator(c.client, &glue.GetDatabasesInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		dbs = append(dbs, output.DatabaseList...)
	}
	return dbs, nil
}

func (c *glueClientImpl) CreateDatabase(ctx context.Context, name, description, locationURI string) error {
	_, err := c.client.CreateDatabase(ctx, &glue.CreateDatabaseInput{
		DatabaseInput: &types.DatabaseInput{
			Name:        aws.String(name),
			Description: aws.String(description),
			LocationUri: aws.String(locationURI),
		},
	})
	return err
}

func (c *glueClientImpl) DeleteDatabase(ctx context.Context, name string) error {
	_, err := c.client.DeleteDatabase(ctx, &glue.DeleteDatabaseInput{
		Name: aws.String(name),
	})
	return err
}

func (c *glueClientImpl) GetDatabase(ctx context.Context, name string) (*types.Database, error) {
	output, err := c.client.GetDatabase(ctx, &glue.GetDatabaseInput{
		Name: aws.String(name),
	})
	if err != nil {
		return nil, err
	}
	return output.Database, nil
}

func (c *glueClientImpl) GetTables(ctx context.Context, databaseName string, maxResults int32) ([]types.Table, error) {
	var tables []types.Table
	paginator := glue.NewGetTablesPaginator(c.client, &glue.GetTablesInput{
		DatabaseName: aws.String(databaseName),
		MaxResults:   aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		tables = append(tables, output.TableList...)
	}
	return tables, nil
}

func (c *glueClientImpl) CreateTable(ctx context.Context, databaseName string, table *types.TableInput) error {
	_, err := c.client.CreateTable(ctx, &glue.CreateTableInput{
		DatabaseName: aws.String(databaseName),
		TableInput:   table,
	})
	return err
}

func (c *glueClientImpl) DeleteTable(ctx context.Context, databaseName, tableName string) error {
	_, err := c.client.DeleteTable(ctx, &glue.DeleteTableInput{
		DatabaseName: aws.String(databaseName),
		Name:         aws.String(tableName),
	})
	return err
}

func (c *glueClientImpl) GetTable(ctx context.Context, databaseName, tableName string) (*types.Table, error) {
	output, err := c.client.GetTable(ctx, &glue.GetTableInput{
		DatabaseName: aws.String(databaseName),
		Name:         aws.String(tableName),
	})
	if err != nil {
		return nil, err
	}
	return output.Table, nil
}

func (c *glueClientImpl) GetPartitions(ctx context.Context, databaseName, tableName string, maxResults int32) ([]types.Partition, error) {
	var partitions []types.Partition
	paginator := glue.NewGetPartitionsPaginator(c.client, &glue.GetPartitionsInput{
		DatabaseName: aws.String(databaseName),
		TableName:    aws.String(tableName),
		MaxResults:   aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		partitions = append(partitions, output.Partitions...)
	}
	return partitions, nil
}

func (c *glueClientImpl) CreatePartition(ctx context.Context, databaseName, tableName string, partition *types.PartitionInput) error {
	_, err := c.client.CreatePartition(ctx, &glue.CreatePartitionInput{
		DatabaseName: aws.String(databaseName),
		TableName:    aws.String(tableName),
		PartitionInput: partition,
	})
	return err
}

func (c *glueClientImpl) BatchCreatePartition(ctx context.Context, databaseName, tableName string, partitions []types.PartitionInput) error {
	_, err := c.client.BatchCreatePartition(ctx, &glue.BatchCreatePartitionInput{
		DatabaseName:      aws.String(databaseName),
		TableName:         aws.String(tableName),
		PartitionInputList: partitions,
	})
	return err
}

func (c *glueClientImpl) GetCrawlers(ctx context.Context, maxResults int32) ([]types.Crawler, error) {
	var crawlers []types.Crawler
	paginator := glue.NewListCrawlersPaginator(c.client, &glue.ListCrawlersInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, name := range output.CrawlerNames {
			crawlers = append(crawlers, types.Crawler{Name: aws.String(name)})
		}
	}
	return crawlers, nil
}

func (c *glueClientImpl) CreateCrawler(ctx context.Context, name, role, databaseName, tablePrefix string, targets *types.CrawlerTargets) error {
	_, err := c.client.CreateCrawler(ctx, &glue.CreateCrawlerInput{
		Name:        aws.String(name),
		Role:        aws.String(role),
		DatabaseName: aws.String(databaseName),
		TablePrefix: aws.String(tablePrefix),
		Targets:     targets,
	})
	return err
}

func (c *glueClientImpl) StartCrawler(ctx context.Context, name string) error {
	_, err := c.client.StartCrawler(ctx, &glue.StartCrawlerInput{
		Name: aws.String(name),
	})
	return err
}

func (c *glueClientImpl) StopCrawler(ctx context.Context, name string) error {
	_, err := c.client.StopCrawler(ctx, &glue.StopCrawlerInput{
		Name: aws.String(name),
	})
	return err
}

func (c *glueClientImpl) GetCrawler(ctx context.Context, name string) (*types.Crawler, error) {
	output, err := c.client.GetCrawler(ctx, &glue.GetCrawlerInput{
		Name: aws.String(name),
	})
	if err != nil {
		return nil, err
	}
	return output.Crawler, nil
}

func (c *glueClientImpl) GetJobs(ctx context.Context, maxResults int32) ([]types.Job, error) {
	var jobs []types.Job
	paginator := glue.NewListJobsPaginator(c.client, &glue.ListJobsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, name := range output.JobNames {
		jobs = append(jobs, types.Job{Name: aws.String(name)})
	}
	}
	return jobs, nil
}

func (c *glueClientImpl) StartJobRun(ctx context.Context, jobName string) (string, error) {
	output, err := c.client.StartJobRun(ctx, &glue.StartJobRunInput{
		JobName: aws.String(jobName),
	})
	if err != nil {
		return "", err
	}
	return *output.JobRunId, nil
}

func (c *glueClientImpl) GetJobRun(ctx context.Context, jobName, runID string) (*types.JobRun, error) {
	output, err := c.client.GetJobRun(ctx, &glue.GetJobRunInput{
		JobName:   aws.String(jobName),
		RunId:     aws.String(runID),
	})
	if err != nil {
		return nil, err
	}
	return output.JobRun, nil
}
