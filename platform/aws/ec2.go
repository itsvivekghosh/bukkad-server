package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// EC2Client defines the interface for AWS EC2 operations
type EC2Client interface {
	RunInstances(ctx context.Context, imageID, instanceType, subnetID string, minCount, maxCount int32) ([]string, error)
	TerminateInstances(ctx context.Context, instanceIDs []string) error
	DescribeInstances(ctx context.Context, instanceIDs []string) ([]types.Instance, error)
	CreateSecurityGroup(ctx context.Context, groupName, description, vpcID string) (string, error)
	AuthorizeSecurityGroupIngress(ctx context.Context, groupID string, port int32, cidr string) error
	RunInstancesWithTags(ctx context.Context, imageID, instanceType, subnetID string, minCount, maxCount int32, tags map[string]string) ([]string, error)
}

// ec2ClientImpl implements EC2Client using AWS SDK v2
type ec2ClientImpl struct {
	client *ec2.Client
}

// NewEC2Client creates a new EC2 client
func NewEC2Client(cfg aws.Config) EC2Client {
	return &ec2ClientImpl{
		client: ec2.NewFromConfig(cfg),
	}
}

func (c *ec2ClientImpl) RunInstances(ctx context.Context, imageID, instanceType, subnetID string, minCount, maxCount int32) ([]string, error) {
	output, err := c.client.RunInstances(ctx, &ec2.RunInstancesInput{
		ImageId:      aws.String(imageID),
		InstanceType: types.InstanceType(instanceType),
		SubnetId:     aws.String(subnetID),
		MinCount:     aws.Int32(minCount),
		MaxCount:     aws.Int32(maxCount),
	})
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, inst := range output.Instances {
		ids = append(ids, *inst.InstanceId)
	}
	return ids, nil
}

func (c *ec2ClientImpl) TerminateInstances(ctx context.Context, instanceIDs []string) error {
	var ids []string
	for _, id := range instanceIDs {
		ids = append(ids, id)
	}
	_, err := c.client.TerminateInstances(ctx, &ec2.TerminateInstancesInput{
		InstanceIds: ids,
	})
	return err
}

func (c *ec2ClientImpl) DescribeInstances(ctx context.Context, instanceIDs []string) ([]types.Instance, error) {
	var instances []types.Instance
	paginator := ec2.NewDescribeInstancesPaginator(c.client, &ec2.DescribeInstancesInput{
		InstanceIds: instanceIDs,
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, res := range output.Reservations {
			instances = append(instances, res.Instances...)
		}
	}
	return instances, nil
}

func (c *ec2ClientImpl) CreateSecurityGroup(ctx context.Context, groupName, description, vpcID string) (string, error) {
	output, err := c.client.CreateSecurityGroup(ctx, &ec2.CreateSecurityGroupInput{
		GroupName:   aws.String(groupName),
		Description: aws.String(description),
		VpcId:       aws.String(vpcID),
	})
	if err != nil {
		return "", err
	}
	return *output.GroupId, nil
}

func (c *ec2ClientImpl) AuthorizeSecurityGroupIngress(ctx context.Context, groupID string, port int32, cidr string) error {
	_, err := c.client.AuthorizeSecurityGroupIngress(ctx, &ec2.AuthorizeSecurityGroupIngressInput{
		GroupId: aws.String(groupID),
		IpPermissions: []types.IpPermission{
			{
				IpProtocol: aws.String("tcp"),
				FromPort:   aws.Int32(port),
				ToPort:     aws.Int32(port),
				IpRanges: []types.IpRange{
					{
						CidrIp: aws.String(cidr),
					},
				},
			},
		},
	})
	return err
}

func (c *ec2ClientImpl) RunInstancesWithTags(ctx context.Context, imageID, instanceType, subnetID string, minCount, maxCount int32, tags map[string]string) ([]string, error) {
	tagSpecs := []types.TagSpecification{
		{
			ResourceType: types.ResourceType("instance"),
			Tags:         []types.Tag{},
		},
	}
	for k, v := range tags {
		tagSpecs[0].Tags = append(tagSpecs[0].Tags, types.Tag{
			Key:   aws.String(k),
			Value: aws.String(v),
		})
	}

	output, err := c.client.RunInstances(ctx, &ec2.RunInstancesInput{
		ImageId:      aws.String(imageID),
		InstanceType: types.InstanceType(instanceType),
		SubnetId:     aws.String(subnetID),
		MinCount:     aws.Int32(minCount),
		MaxCount:     aws.Int32(maxCount),
		TagSpecifications: tagSpecs,
	})
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, inst := range output.Instances {
		ids = append(ids, *inst.InstanceId)
	}
	return ids, nil
}
