package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/backup"
	"github.com/aws/aws-sdk-go-v2/service/backup/types"
)

// BackupClient defines the interface for AWS Backup operations
type BackupClient interface {
	CreateBackupPlan(ctx context.Context, planName string, rules []types.BackupRuleInput) (*backup.CreateBackupPlanOutput, error)
	DeleteBackupPlan(ctx context.Context, planID string) (*backup.DeleteBackupPlanOutput, error)
	GetBackupPlan(ctx context.Context, planID string) (*backup.GetBackupPlanOutput, error)
	ListBackupPlans(ctx context.Context, maxResults int32) ([]types.BackupPlansListMember, error)
	CreateBackupVault(ctx context.Context, vaultName string) (*backup.CreateBackupVaultOutput, error)
	DeleteBackupVault(ctx context.Context, vaultName string) (*backup.DeleteBackupVaultOutput, error)
	DescribeBackupVault(ctx context.Context, vaultName string) (*backup.DescribeBackupVaultOutput, error)
	ListBackupVaults(ctx context.Context, maxResults int32) ([]types.BackupVaultListMember, error)
	StartBackupJob(ctx context.Context, resourceARN, vaultName, iamRoleARN string) (*backup.StartBackupJobOutput, error)
	ListBackupJobs(ctx context.Context, maxResults int32) ([]types.BackupJob, error)
	ListRestoreJobs(ctx context.Context, maxResults int32) ([]types.RestoreJobsListMember, error)
	DeleteRecoveryPoint(ctx context.Context, vaultName, recoveryPointARN string) (*backup.DeleteRecoveryPointOutput, error)
}

// backupClientImpl implements BackupClient using AWS SDK v2
type backupClientImpl struct {
	client *backup.Client
}

// NewBackupClient creates a new AWS Backup client
func NewBackupClient(cfg aws.Config) BackupClient {
	return &backupClientImpl{
		client: backup.NewFromConfig(cfg),
	}
}

func (c *backupClientImpl) CreateBackupPlan(ctx context.Context, planName string, rules []types.BackupRuleInput) (*backup.CreateBackupPlanOutput, error) {
	return c.client.CreateBackupPlan(ctx, &backup.CreateBackupPlanInput{
		BackupPlan: &types.BackupPlanInput{
			BackupPlanName: aws.String(planName),
			Rules:          rules,
		},
	})
}

func (c *backupClientImpl) DeleteBackupPlan(ctx context.Context, planID string) (*backup.DeleteBackupPlanOutput, error) {
	return c.client.DeleteBackupPlan(ctx, &backup.DeleteBackupPlanInput{
		BackupPlanId: aws.String(planID),
	})
}

func (c *backupClientImpl) GetBackupPlan(ctx context.Context, planID string) (*backup.GetBackupPlanOutput, error) {
	return c.client.GetBackupPlan(ctx, &backup.GetBackupPlanInput{
		BackupPlanId: aws.String(planID),
	})
}

func (c *backupClientImpl) ListBackupPlans(ctx context.Context, maxResults int32) ([]types.BackupPlansListMember, error) {
	var plans []types.BackupPlansListMember
	paginator := backup.NewListBackupPlansPaginator(c.client, &backup.ListBackupPlansInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		plans = append(plans, output.BackupPlansList...)
	}
	return plans, nil
}

func (c *backupClientImpl) CreateBackupVault(ctx context.Context, vaultName string) (*backup.CreateBackupVaultOutput, error) {
	return c.client.CreateBackupVault(ctx, &backup.CreateBackupVaultInput{
		BackupVaultName: aws.String(vaultName),
	})
}

func (c *backupClientImpl) DeleteBackupVault(ctx context.Context, vaultName string) (*backup.DeleteBackupVaultOutput, error) {
	return c.client.DeleteBackupVault(ctx, &backup.DeleteBackupVaultInput{
		BackupVaultName: aws.String(vaultName),
	})
}

func (c *backupClientImpl) DescribeBackupVault(ctx context.Context, vaultName string) (*backup.DescribeBackupVaultOutput, error) {
	return c.client.DescribeBackupVault(ctx, &backup.DescribeBackupVaultInput{
		BackupVaultName: aws.String(vaultName),
	})
}

func (c *backupClientImpl) ListBackupVaults(ctx context.Context, maxResults int32) ([]types.BackupVaultListMember, error) {
	var vaults []types.BackupVaultListMember
	paginator := backup.NewListBackupVaultsPaginator(c.client, &backup.ListBackupVaultsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		vaults = append(vaults, output.BackupVaultList...)
	}
	return vaults, nil
}

func (c *backupClientImpl) StartBackupJob(ctx context.Context, resourceARN, vaultName, iamRoleARN string) (*backup.StartBackupJobOutput, error) {
	return c.client.StartBackupJob(ctx, &backup.StartBackupJobInput{
		ResourceArn:       aws.String(resourceARN),
		BackupVaultName:   aws.String(vaultName),
		IamRoleArn:        aws.String(iamRoleARN),
	})
}

func (c *backupClientImpl) ListBackupJobs(ctx context.Context, maxResults int32) ([]types.BackupJob, error) {
	var jobs []types.BackupJob
	paginator := backup.NewListBackupJobsPaginator(c.client, &backup.ListBackupJobsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, output.BackupJobs...)
	}
	return jobs, nil
}

func (c *backupClientImpl) ListRestoreJobs(ctx context.Context, maxResults int32) ([]types.RestoreJobsListMember, error) {
	var jobs []types.RestoreJobsListMember
	paginator := backup.NewListRestoreJobsPaginator(c.client, &backup.ListRestoreJobsInput{
		MaxResults: aws.Int32(maxResults),
	})
	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, output.RestoreJobs...)
	}
	return jobs, nil
}

func (c *backupClientImpl) DeleteRecoveryPoint(ctx context.Context, vaultName, recoveryPointARN string) (*backup.DeleteRecoveryPointOutput, error) {
	return c.client.DeleteRecoveryPoint(ctx, &backup.DeleteRecoveryPointInput{
		BackupVaultName:     aws.String(vaultName),
		RecoveryPointArn:    aws.String(recoveryPointARN),
	})
}