package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
)

// RDSClient defines the interface for AWS RDS operations
type RDSClient interface {
	CreateDBInstance(ctx context.Context, dbInstanceIdentifier, dbInstanceClass, engine, masterUsername, masterUserPassword string, allocatedStorage int32) (string, error)
	DeleteDBInstance(ctx context.Context, dbInstanceIdentifier string) error
	DescribeDBInstances(ctx context.Context) ([]types.DBInstance, error)
	DescribeDBInstance(ctx context.Context, dbInstanceIdentifier string) (*types.DBInstance, error)
	ModifyDBInstance(ctx context.Context, dbInstanceIdentifier string, allocatedStorage *int32) error
	RebootDBInstance(ctx context.Context, dbInstanceIdentifier string) error
}

// rdsClientImpl implements RDSClient using AWS SDK v2
type rdsClientImpl struct {
	client *rds.Client
}

// NewRDSClient creates a new RDS client
func NewRDSClient(cfg aws.Config) RDSClient {
	return &rdsClientImpl{
		client: rds.NewFromConfig(cfg),
	}
}

func (c *rdsClientImpl) CreateDBInstance(ctx context.Context, dbInstanceIdentifier, dbInstanceClass, engine, masterUsername, masterUserPassword string, allocatedStorage int32) (string, error) {
	output, err := c.client.CreateDBInstance(ctx, &rds.CreateDBInstanceInput{
		DBInstanceIdentifier: aws.String(dbInstanceIdentifier),
		DBInstanceClass:      aws.String(dbInstanceClass),
		Engine:               aws.String(engine),
		MasterUsername:       aws.String(masterUsername),
		MasterUserPassword:   aws.String(masterUserPassword),
		AllocatedStorage:     aws.Int32(allocatedStorage),
	})
	if err != nil {
		return "", err
	}
	return *output.DBInstance.DBInstanceIdentifier, nil
}

func (c *rdsClientImpl) DeleteDBInstance(ctx context.Context, dbInstanceIdentifier string) error {
	_, err := c.client.DeleteDBInstance(ctx, &rds.DeleteDBInstanceInput{
		DBInstanceIdentifier: aws.String(dbInstanceIdentifier),
	})
	return err
}

func (c *rdsClientImpl) DescribeDBInstances(ctx context.Context) ([]types.DBInstance, error) {
	var instances []types.DBInstance
	paginator := rds.NewDescribeDBInstancesPaginator(c.client, &rds.DescribeDBInstancesInput{})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		instances = append(instances, output.DBInstances...)
	}
	return instances, nil
}

func (c *rdsClientImpl) DescribeDBInstance(ctx context.Context, dbInstanceIdentifier string) (*types.DBInstance, error) {
	output, err := c.client.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: aws.String(dbInstanceIdentifier),
	})
	if err != nil {
		return nil, err
	}
	if len(output.DBInstances) == 0 {
		return nil, nil
	}
	return &output.DBInstances[0], nil
}

func (c *rdsClientImpl) ModifyDBInstance(ctx context.Context, dbInstanceIdentifier string, allocatedStorage *int32) error {
	input := &rds.ModifyDBInstanceInput{
		DBInstanceIdentifier: aws.String(dbInstanceIdentifier),
	}
	if allocatedStorage != nil {
		input.AllocatedStorage = allocatedStorage
	}
	_, err := c.client.ModifyDBInstance(ctx, input)
	return err
}

func (c *rdsClientImpl) RebootDBInstance(ctx context.Context, dbInstanceIdentifier string) error {
	_, err := c.client.RebootDBInstance(ctx, &rds.RebootDBInstanceInput{
		DBInstanceIdentifier: aws.String(dbInstanceIdentifier),
	})
	return err
}
