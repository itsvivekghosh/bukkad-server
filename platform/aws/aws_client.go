package aws

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/bhukkad/platform/secrets"
)

// AWSConfig holds configuration for AWS clients
type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	EndpointURL     string
	UseSSL          bool
}

// ClientFactory creates typed AWS service clients
type ClientFactory struct {
	cfg                        AWSConfig
	awsCfg                     aws.Config
	iamClient                  IAMClient
	kmsClient                  KMSClient
	cognitoClient              CognitoClient
	dynamoDBClient             DynamoDBClient
	cloudFrontClient           CloudFrontClient
	route53Client              Route53Client
	appAutoScalingClient       ApplicationAutoScalingClient
	s3Client                   S3Client
	cloudTrailClient           CloudTrailClient
	guardDutyClient            GuardDutyClient
	securityHubClient          SecurityHubClient
	wafv2Client                WAFV2Client
	athenaClient               AthenaClient
	glueClient                 GlueClient
	comprehendClient           ComprehendClient
	rekognitionClient          RekognitionClient
	translateClient            TranslateClient
	cloudFormationClient       CloudFormationClient
	secretsManagerClient       SecretsManagerClient
	cloudWatchClient           CloudWatchClient
	cloudWatchLogsClient       CloudWatchLogsClient
	sqsClient                  SQSClient
	snsClient                  SNSClient
	ssmClient                  SSMClient
	eventBridgeClient          EventBridgeClient
	kinesisClient              KinesisClient
	lambdaClient               LambdaClient
	ec2Client                  EC2Client
	ecsClient                  ECSClient
	eksClient                  EKSClient
	elasticacheClient          ElastiCacheClient
	rdsClient                  RDSClient
	stepFunctionsClient        StepFunctionsClient
	serviceCatalogClient       ServiceCatalogClient
	configServiceClient        ConfigServiceClient
	daxClient                  DAXClient
	openSearchServerlessClient OpenSearchServerlessClient
	firehoseClient             FirehoseClient
	pipesClient                PipesClient
	xrayClient                 XRayClient
	backupClient               BackupClient
}

// NewClientFactory creates a new AWS client factory
func NewClientFactory(ctx context.Context, cfg AWSConfig) (*ClientFactory, error) {
	// Load credentials from secrets if not provided
	if cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		secClient, err := secrets.NewVaultClientWithEnvFallback("AWS")
		if err == nil {
			if cfg.AccessKeyID == "" {
				if v, err := secClient.GetSecretFromEnv(ctx, "access_key_id"); err == nil {
					cfg.AccessKeyID = v
				}
			}
			if cfg.SecretAccessKey == "" {
				if v, err := secClient.GetSecretFromEnv(ctx, "secret_access_key"); err == nil {
					cfg.SecretAccessKey = v
				}
			}
		}
	}

	// Fallback to environment variables
	if cfg.Region == "" {
		cfg.Region = os.Getenv("AWS_REGION")
		if cfg.Region == "" {
			cfg.Region = "us-east-1"
		}
	}

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
	}

	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		creds := credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			cfg.SessionToken,
		)
		opts = append(opts, config.WithCredentialsProvider(creds))
	}

	if cfg.EndpointURL != "" {
		opts = append(opts, config.WithBaseEndpoint(cfg.EndpointURL))
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	factory := &ClientFactory{
		cfg:    cfg,
		awsCfg: awsCfg,
	}
	factory.iamClient = NewIAMClient(awsCfg)
	factory.kmsClient = NewKMSClient(awsCfg)
	factory.cognitoClient = NewCognitoClient(awsCfg)
	factory.dynamoDBClient = NewDynamoDBClient(awsCfg)
	factory.cloudFrontClient = NewCloudFrontClient(awsCfg)
	factory.route53Client = NewRoute53Client(awsCfg)
	factory.appAutoScalingClient = NewApplicationAutoScalingClient(awsCfg)
	factory.s3Client = NewS3Client(awsCfg)
	factory.cloudTrailClient = NewCloudTrailClient(awsCfg)
	factory.guardDutyClient = NewGuardDutyClient(awsCfg)
	factory.securityHubClient = NewSecurityHubClient(awsCfg)
	factory.wafv2Client = NewWAFV2Client(awsCfg)
	factory.athenaClient = NewAthenaClient(awsCfg)
	factory.glueClient = NewGlueClient(awsCfg)
	factory.comprehendClient = NewComprehendClient(awsCfg)
	factory.rekognitionClient = NewRekognitionClient(awsCfg)
	factory.translateClient = NewTranslateClient(awsCfg)
	factory.cloudFormationClient = NewCloudFormationClient(awsCfg)
	factory.secretsManagerClient = NewSecretsManagerClient(awsCfg)
	factory.cloudWatchClient = NewCloudWatchClient(awsCfg)
	factory.cloudWatchLogsClient = NewCloudWatchLogsClient(awsCfg)
	factory.sqsClient = NewSQSClient(awsCfg)
	factory.snsClient = NewSNSClient(awsCfg)
	factory.ssmClient = NewSSMClient(awsCfg)
	factory.eventBridgeClient = NewEventBridgeClient(awsCfg)
	factory.kinesisClient = NewKinesisClient(awsCfg)
	factory.lambdaClient = NewLambdaClient(awsCfg)
	factory.ec2Client = NewEC2Client(awsCfg)
	factory.ecsClient = NewECSClient(awsCfg)
	factory.eksClient = NewEKSClient(awsCfg)
	factory.elasticacheClient = NewElastiCacheClient(awsCfg)
	factory.rdsClient = NewRDSClient(awsCfg)
	factory.stepFunctionsClient = NewStepFunctionsClient(awsCfg)
	factory.serviceCatalogClient = NewServiceCatalogClient(awsCfg)
	factory.configServiceClient = NewConfigServiceClient(awsCfg)
	factory.daxClient = NewDAXClient(awsCfg)
	factory.openSearchServerlessClient = NewOpenSearchServerlessClient(awsCfg)
	factory.firehoseClient = NewFirehoseClient(awsCfg)
	factory.pipesClient = NewPipesClient(awsCfg)
	factory.xrayClient = NewXRayClient(awsCfg)
	factory.backupClient = NewBackupClient(awsCfg)

	return factory, nil
}

// NewClientFactoryFromEnv creates a client factory from environment variables
func NewClientFactoryFromEnv(ctx context.Context) (*ClientFactory, error) {
	return NewClientFactory(ctx, AWSConfig{
		Region:          os.Getenv("AWS_REGION"),
		AccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),
		SessionToken:    os.Getenv("AWS_SESSION_TOKEN"),
		EndpointURL:     os.Getenv("AWS_ENDPOINT_URL"),
		UseSSL:          strings.ToLower(os.Getenv("AWS_USE_SSL")) != "false",
	})
}

// Config returns the underlying AWS config
func (f *ClientFactory) Config() aws.Config {
	return f.awsCfg
}

// IAM returns the IAM client
func (f *ClientFactory) IAM() IAMClient {
	return f.iamClient
}

// KMS returns the KMS client
func (f *ClientFactory) KMS() KMSClient {
	return f.kmsClient
}

// Cognito returns the Cognito client
func (f *ClientFactory) Cognito() CognitoClient {
	return f.cognitoClient
}

// DynamoDB returns the DynamoDB client
func (f *ClientFactory) DynamoDB() DynamoDBClient {
	return f.dynamoDBClient
}

// CloudFront returns the CloudFront client
func (f *ClientFactory) CloudFront() CloudFrontClient {
	return f.cloudFrontClient
}

// Route53 returns the Route53 client
func (f *ClientFactory) Route53() Route53Client {
	return f.route53Client
}

// ApplicationAutoScaling returns the Application Auto Scaling client
func (f *ClientFactory) ApplicationAutoScaling() ApplicationAutoScalingClient {
	return f.appAutoScalingClient
}

// S3 returns the S3 client
func (f *ClientFactory) S3() S3Client {
	return f.s3Client
}

// CloudTrail returns the CloudTrail client
func (f *ClientFactory) CloudTrail() CloudTrailClient {
	return f.cloudTrailClient
}

// GuardDuty returns the GuardDuty client
func (f *ClientFactory) GuardDuty() GuardDutyClient {
	return f.guardDutyClient
}

// SecurityHub returns the SecurityHub client
func (f *ClientFactory) SecurityHub() SecurityHubClient {
	return f.securityHubClient
}

// WAFV2 returns the WAFv2 client
func (f *ClientFactory) WAFV2() WAFV2Client {
	return f.wafv2Client
}

// Athena returns the Athena client
func (f *ClientFactory) Athena() AthenaClient {
	return f.athenaClient
}

// Glue returns the Glue client
func (f *ClientFactory) Glue() GlueClient {
	return f.glueClient
}

// Comprehend returns the Comprehend client
func (f *ClientFactory) Comprehend() ComprehendClient {
	return f.comprehendClient
}

// Rekognition returns the Rekognition client
func (f *ClientFactory) Rekognition() RekognitionClient {
	return f.rekognitionClient
}

// Translate returns the Translate client
func (f *ClientFactory) Translate() TranslateClient {
	return f.translateClient
}

// CloudFormation returns the CloudFormation client
func (f *ClientFactory) CloudFormation() CloudFormationClient {
	return f.cloudFormationClient
}

// SecretsManager returns the Secrets Manager client
func (f *ClientFactory) SecretsManager() SecretsManagerClient {
	return f.secretsManagerClient
}

// CloudWatch returns the CloudWatch client
func (f *ClientFactory) CloudWatch() CloudWatchClient {
	return f.cloudWatchClient
}

// CloudWatchLogs returns the CloudWatch Logs client
func (f *ClientFactory) CloudWatchLogs() CloudWatchLogsClient {
	return f.cloudWatchLogsClient
}

// SQS returns the SQS client
func (f *ClientFactory) SQS() SQSClient {
	return f.sqsClient
}

// SNS returns the SNS client
func (f *ClientFactory) SNS() SNSClient {
	return f.snsClient
}

// SSM returns the SSM client
func (f *ClientFactory) SSM() SSMClient {
	return f.ssmClient
}

// EventBridge returns the EventBridge client
func (f *ClientFactory) EventBridge() EventBridgeClient {
	return f.eventBridgeClient
}

// Kinesis returns the Kinesis client
func (f *ClientFactory) Kinesis() KinesisClient {
	return f.kinesisClient
}

// Lambda returns the Lambda client
func (f *ClientFactory) Lambda() LambdaClient {
	return f.lambdaClient
}

// EC2 returns the EC2 client
func (f *ClientFactory) EC2() EC2Client {
	return f.ec2Client
}

// ECS returns the ECS client
func (f *ClientFactory) ECS() ECSClient {
	return f.ecsClient
}

// EKS returns the EKS client
func (f *ClientFactory) EKS() EKSClient {
	return f.eksClient
}

// ElastiCache returns the ElastiCache client
func (f *ClientFactory) ElastiCache() ElastiCacheClient {
	return f.elasticacheClient
}

// RDS returns the RDS client
func (f *ClientFactory) RDS() RDSClient {
	return f.rdsClient
}

// StepFunctions returns the Step Functions client
func (f *ClientFactory) StepFunctions() StepFunctionsClient {
	return f.stepFunctionsClient
}

// ServiceCatalog returns the Service Catalog client
func (f *ClientFactory) ServiceCatalog() ServiceCatalogClient {
	return f.serviceCatalogClient
}

// ConfigService returns the AWS Config client
func (f *ClientFactory) ConfigService() ConfigServiceClient {
	return f.configServiceClient
}

// DAX returns the DAX client
func (f *ClientFactory) DAX() DAXClient {
	return f.daxClient
}

// OpenSearchServerless returns the OpenSearch Serverless client
func (f *ClientFactory) OpenSearchServerless() OpenSearchServerlessClient {
	return f.openSearchServerlessClient
}

// Firehose returns the Firehose client
func (f *ClientFactory) Firehose() FirehoseClient {
	return f.firehoseClient
}

// Pipes returns the EventBridge Pipes client
func (f *ClientFactory) Pipes() PipesClient {
	return f.pipesClient
}

// XRay returns the X-Ray client
func (f *ClientFactory) XRay() XRayClient {
	return f.xrayClient
}

// Backup returns the AWS Backup client
func (f *ClientFactory) Backup() BackupClient {
	return f.backupClient
}
