package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/iam/types"
)

// IAMClient defines the interface for IAM operations
type IAMClient interface {
	ListUsers(ctx context.Context, maxItems int32) ([]types.User, error)
	CreateUser(ctx context.Context, userName string) (*types.User, error)
	DeleteUser(ctx context.Context, userName string) error
	GetUser(ctx context.Context, userName string) (*types.User, error)
	UpdateUser(ctx context.Context, userName, newUserName string) error
	ListAccessKeys(ctx context.Context, userName string) ([]types.AccessKeyMetadata, error)
	CreateAccessKey(ctx context.Context, userName string) (*types.AccessKey, error)
	DeleteAccessKey(ctx context.Context, userName, accessKeyID string) error
	UpdateAccessKey(ctx context.Context, userName, accessKeyID string, status types.StatusType) error
	ListRoles(ctx context.Context, maxItems int32) ([]types.Role, error)
	CreateRole(ctx context.Context, roleName, assumeRolePolicyDocument string) (*types.Role, error)
	DeleteRole(ctx context.Context, roleName string) error
	AttachRolePolicy(ctx context.Context, roleName, policyARN string) error
	DetachRolePolicy(ctx context.Context, roleName, policyARN string) error
	ListAttachedRolePolicies(ctx context.Context, roleName string) ([]types.AttachedPolicy, error)
	ListPolicies(ctx context.Context, scope types.PolicyScopeType) ([]types.Policy, error)
	CreatePolicy(ctx context.Context, policyName, policyDocument string) (*types.Policy, error)
	DeletePolicy(ctx context.Context, policyARN string) error
	GetPolicy(ctx context.Context, policyARN string) (*types.Policy, error)
	ListPolicyVersions(ctx context.Context, policyARN string) ([]types.PolicyVersion, error)
	CreatePolicyVersion(ctx context.Context, policyARN, policyDocument string, setAsDefault bool) (*types.PolicyVersion, error)
	DeletePolicyVersion(ctx context.Context, policyARN, versionID string) error
	SetDefaultPolicyVersion(ctx context.Context, policyARN, versionID string) error
	TagUser(ctx context.Context, userName string, tags []types.Tag) error
	UntagUser(ctx context.Context, userName string, tagKeys []string) error
	ListUserTags(ctx context.Context, userName string) ([]types.Tag, error)
}

// iamClientImpl implements IAMClient using AWS SDK v2
type iamClientImpl struct {
	client *iam.Client
}

// NewIAMClient creates a new IAM client
func NewIAMClient(cfg aws.Config) IAMClient {
	return &iamClientImpl{
		client: iam.NewFromConfig(cfg),
	}
}

func (c *iamClientImpl) ListUsers(ctx context.Context, maxItems int32) ([]types.User, error) {
	var users []types.User
	paginator := iam.NewListUsersPaginator(c.client, &iam.ListUsersInput{MaxItems: aws.Int32(maxItems)})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		users = append(users, output.Users...)
	}
	return users, nil
}

func (c *iamClientImpl) CreateUser(ctx context.Context, userName string) (*types.User, error) {
	output, err := c.client.CreateUser(ctx, &iam.CreateUserInput{
		UserName: aws.String(userName),
	})
	if err != nil {
		return nil, err
	}
	return output.User, nil
}

func (c *iamClientImpl) DeleteUser(ctx context.Context, userName string) error {
	_, err := c.client.DeleteUser(ctx, &iam.DeleteUserInput{
		UserName: aws.String(userName),
	})
	return err
}

func (c *iamClientImpl) GetUser(ctx context.Context, userName string) (*types.User, error) {
	output, err := c.client.GetUser(ctx, &iam.GetUserInput{
		UserName: aws.String(userName),
	})
	if err != nil {
		return nil, err
	}
	return output.User, nil
}

func (c *iamClientImpl) UpdateUser(ctx context.Context, userName, newUserName string) error {
	_, err := c.client.UpdateUser(ctx, &iam.UpdateUserInput{
		UserName:    aws.String(userName),
		NewUserName: aws.String(newUserName),
	})
	return err
}

func (c *iamClientImpl) ListAccessKeys(ctx context.Context, userName string) ([]types.AccessKeyMetadata, error) {
	var keys []types.AccessKeyMetadata
	paginator := iam.NewListAccessKeysPaginator(c.client, &iam.ListAccessKeysInput{
		UserName: aws.String(userName),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		keys = append(keys, output.AccessKeyMetadata...)
	}
	return keys, nil
}

func (c *iamClientImpl) CreateAccessKey(ctx context.Context, userName string) (*types.AccessKey, error) {
	output, err := c.client.CreateAccessKey(ctx, &iam.CreateAccessKeyInput{
		UserName: aws.String(userName),
	})
	if err != nil {
		return nil, err
	}
	return output.AccessKey, nil
}

func (c *iamClientImpl) DeleteAccessKey(ctx context.Context, userName, accessKeyID string) error {
	_, err := c.client.DeleteAccessKey(ctx, &iam.DeleteAccessKeyInput{
		UserName:    aws.String(userName),
		AccessKeyId: aws.String(accessKeyID),
	})
	return err
}

func (c *iamClientImpl) UpdateAccessKey(ctx context.Context, userName, accessKeyID string, status types.StatusType) error {
	_, err := c.client.UpdateAccessKey(ctx, &iam.UpdateAccessKeyInput{
		UserName:    aws.String(userName),
		AccessKeyId: aws.String(accessKeyID),
		Status:      status,
	})
	return err
}

func (c *iamClientImpl) ListRoles(ctx context.Context, maxItems int32) ([]types.Role, error) {
	var roles []types.Role
	paginator := iam.NewListRolesPaginator(c.client, &iam.ListRolesInput{MaxItems: aws.Int32(maxItems)})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		roles = append(roles, output.Roles...)
	}
	return roles, nil
}

func (c *iamClientImpl) CreateRole(ctx context.Context, roleName, assumeRolePolicyDocument string) (*types.Role, error) {
	output, err := c.client.CreateRole(ctx, &iam.CreateRoleInput{
		RoleName:                 aws.String(roleName),
		AssumeRolePolicyDocument: aws.String(assumeRolePolicyDocument),
	})
	if err != nil {
		return nil, err
	}
	return output.Role, nil
}

func (c *iamClientImpl) DeleteRole(ctx context.Context, roleName string) error {
	_, err := c.client.DeleteRole(ctx, &iam.DeleteRoleInput{
		RoleName: aws.String(roleName),
	})
	return err
}

func (c *iamClientImpl) AttachRolePolicy(ctx context.Context, roleName, policyARN string) error {
	_, err := c.client.AttachRolePolicy(ctx, &iam.AttachRolePolicyInput{
		RoleName:  aws.String(roleName),
		PolicyArn: aws.String(policyARN),
	})
	return err
}

func (c *iamClientImpl) DetachRolePolicy(ctx context.Context, roleName, policyARN string) error {
	_, err := c.client.DetachRolePolicy(ctx, &iam.DetachRolePolicyInput{
		RoleName:  aws.String(roleName),
		PolicyArn: aws.String(policyARN),
	})
	return err
}

func (c *iamClientImpl) ListAttachedRolePolicies(ctx context.Context, roleName string) ([]types.AttachedPolicy, error) {
	var policies []types.AttachedPolicy
	paginator := iam.NewListAttachedRolePoliciesPaginator(c.client, &iam.ListAttachedRolePoliciesInput{
		RoleName: aws.String(roleName),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		policies = append(policies, output.AttachedPolicies...)
	}
	return policies, nil
}

func (c *iamClientImpl) ListPolicies(ctx context.Context, scope types.PolicyScopeType) ([]types.Policy, error) {
	var policies []types.Policy
	paginator := iam.NewListPoliciesPaginator(c.client, &iam.ListPoliciesInput{Scope: scope})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		policies = append(policies, output.Policies...)
	}
	return policies, nil
}

func (c *iamClientImpl) CreatePolicy(ctx context.Context, policyName, policyDocument string) (*types.Policy, error) {
	output, err := c.client.CreatePolicy(ctx, &iam.CreatePolicyInput{
		PolicyName:     aws.String(policyName),
		PolicyDocument: aws.String(policyDocument),
	})
	if err != nil {
		return nil, err
	}
	return output.Policy, nil
}

func (c *iamClientImpl) DeletePolicy(ctx context.Context, policyARN string) error {
	_, err := c.client.DeletePolicy(ctx, &iam.DeletePolicyInput{
		PolicyArn: aws.String(policyARN),
	})
	return err
}

func (c *iamClientImpl) GetPolicy(ctx context.Context, policyARN string) (*types.Policy, error) {
	output, err := c.client.GetPolicy(ctx, &iam.GetPolicyInput{
		PolicyArn: aws.String(policyARN),
	})
	if err != nil {
		return nil, err
	}
	return output.Policy, nil
}

func (c *iamClientImpl) ListPolicyVersions(ctx context.Context, policyARN string) ([]types.PolicyVersion, error) {
	output, err := c.client.ListPolicyVersions(ctx, &iam.ListPolicyVersionsInput{
		PolicyArn: aws.String(policyARN),
	})
	if err != nil {
		return nil, err
	}
	return output.Versions, nil
}

func (c *iamClientImpl) CreatePolicyVersion(ctx context.Context, policyARN, policyDocument string, setAsDefault bool) (*types.PolicyVersion, error) {
	output, err := c.client.CreatePolicyVersion(ctx, &iam.CreatePolicyVersionInput{
		PolicyArn:      aws.String(policyARN),
		PolicyDocument: aws.String(policyDocument),
		SetAsDefault:   setAsDefault,
	})
	if err != nil {
		return nil, err
	}
	return output.PolicyVersion, nil
}

func (c *iamClientImpl) DeletePolicyVersion(ctx context.Context, policyARN, versionID string) error {
	_, err := c.client.DeletePolicyVersion(ctx, &iam.DeletePolicyVersionInput{
		PolicyArn: aws.String(policyARN),
		VersionId: aws.String(versionID),
	})
	return err
}

func (c *iamClientImpl) SetDefaultPolicyVersion(ctx context.Context, policyARN, versionID string) error {
	_, err := c.client.SetDefaultPolicyVersion(ctx, &iam.SetDefaultPolicyVersionInput{
		PolicyArn: aws.String(policyARN),
		VersionId: aws.String(versionID),
	})
	return err
}

func (c *iamClientImpl) TagUser(ctx context.Context, userName string, tags []types.Tag) error {
	_, err := c.client.TagUser(ctx, &iam.TagUserInput{
		UserName: aws.String(userName),
		Tags:     tags,
	})
	return err
}

func (c *iamClientImpl) UntagUser(ctx context.Context, userName string, tagKeys []string) error {
	_, err := c.client.UntagUser(ctx, &iam.UntagUserInput{
		UserName: aws.String(userName),
		TagKeys:  tagKeys,
	})
	return err
}

func (c *iamClientImpl) ListUserTags(ctx context.Context, userName string) ([]types.Tag, error) {
	output, err := c.client.ListUserTags(ctx, &iam.ListUserTagsInput{
		UserName: aws.String(userName),
	})
	if err != nil {
		return nil, err
	}
	return output.Tags, nil
}
