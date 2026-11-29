package aws

import (
	"bytes"
	"context"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/iam"
)

// AWSConfig holds AWS client configuration.
type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

// S3Client wraps S3 operations.
type S3Client struct {
	client *s3.Client
	bucket string
}

func NewS3Client(cfg AWSConfig, bucket string) (*S3Client, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &S3Client{
		client: s3.NewFromConfig(awsCfg),
		bucket: bucket,
	}, nil
}

func (s *S3Client) Upload(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	return err
}

func (s *S3Client) Download(ctx context.Context, key string) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	return io.ReadAll(out.Body)
}

func (s *S3Client) Delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}

// SecretsManager wraps AWS Secrets Manager.
type SecretsManager struct {
	client *secretsmanager.Client
}

func NewSecretsManager(cfg AWSConfig) (*SecretsManager, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &SecretsManager{client: secretsmanager.NewFromConfig(awsCfg)}, nil
}

func (s *SecretsManager) GetSecret(ctx context.Context, secretID string) (string, error) {
	out, err := s.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return "", err
	}
	if out.SecretString != nil {
		return *out.SecretString, nil
	}
	return string(out.SecretBinary), nil
}

// KMS wraps AWS KMS operations.
type KMS struct {
	client *kms.Client
}

func NewKMS(cfg AWSConfig) (*KMS, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &KMS{client: kms.NewFromConfig(awsCfg)}, nil
}

func (k *KMS) Encrypt(ctx context.Context, keyID string, plaintext []byte) ([]byte, error) {
	out, err := k.client.Encrypt(ctx, &kms.EncryptInput{
		KeyId:     aws.String(keyID),
		Plaintext: plaintext,
	})
	if err != nil {
		return nil, err
	}
	return out.CiphertextBlob, nil
}

func (k *KMS) Decrypt(ctx context.Context, keyID string, ciphertext []byte) ([]byte, error) {
	out, err := k.client.Decrypt(ctx, &kms.DecryptInput{
		KeyId:           aws.String(keyID),
		CiphertextBlob:  ciphertext,
	})
	if err != nil {
		return nil, err
	}
	return out.Plaintext, nil
}

// SNS wraps AWS SNS operations.
type SNS struct {
	client *sns.Client
	topic  string
}

func NewSNS(cfg AWSConfig, topic string) (*SNS, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &SNS{client: sns.NewFromConfig(awsCfg), topic: topic}, nil
}

func (s *SNS) Publish(ctx context.Context, message string, subject string) error {
	_, err := s.client.Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String(s.topic),
		Message:  aws.String(message),
		Subject:  aws.String(subject),
	})
	return err
}

// SQS wraps AWS SQS operations.
type SQS struct {
	client *sqs.Client
	queue  string
}

func NewSQS(cfg AWSConfig, queue string) (*SQS, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &SQS{client: sqs.NewFromConfig(awsCfg), queue: queue}, nil
}

func (s *SQS) SendMessage(ctx context.Context, body string) error {
	_, err := s.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:     aws.String(s.queue),
		MessageBody:  aws.String(body),
	})
	return err
}

func (s *SQS) ReceiveMessage(ctx context.Context) ([]string, error) {
	maxMsgs := int32(10)
	out, err := s.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
		QueueUrl:            aws.String(s.queue),
		MaxNumberOfMessages: maxMsgs,
	})
	if err != nil {
		return nil, err
	}
	var msgs []string
	for _, m := range out.Messages {
		msgs = append(msgs, *m.Body)
	}
	return msgs, nil
}

func (s *SQS) DeleteMessage(ctx context.Context, receiptHandle string) error {
	_, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
		QueueUrl:      aws.String(s.queue),
		ReceiptHandle: aws.String(receiptHandle),
	})
	return err
}

// DynamoDB wraps AWS DynamoDB operations.
type DynamoDB struct {
	client *dynamodb.Client
	table  string
}

func NewDynamoDB(cfg AWSConfig, table string) (*DynamoDB, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &DynamoDB{client: dynamodb.NewFromConfig(awsCfg), table: table}, nil
}

// CloudWatch wraps AWS CloudWatch operations.
type CloudWatch struct {
}

func NewCloudWatch(cfg AWSConfig) (*CloudWatch, error) {
	return &CloudWatch{}, nil // CloudWatch stub
}

func (c *CloudWatch) PutMetric(ctx context.Context, namespace, name string, value float64) error {
	_ = ctx
	_ = namespace
	_ = name
	_ = value
	return nil // CloudWatch metrics stub
}

// IAM wraps AWS IAM operations.
type IAM struct {
	client *iam.Client
}

func NewIAM(cfg AWSConfig) (*IAM, error) {
	awsCfg, err := loadAWSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &IAM{client: iam.NewFromConfig(awsCfg)}, nil
}

func loadAWSConfig(cfg AWSConfig) (aws.Config, error) {
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
	}
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, cfg.SessionToken),
		))
	}
	return config.LoadDefaultConfig(context.TODO(), opts...)
}

// IdentityAwsService is a placeholder for AWS integration in identity service.
type IdentityAwsService struct {
	region   string
	s3Client interface{}
	secrets  interface{}
	kms      interface{}
}

func NewIdentityAwsService(s3, secrets, kms interface{}, region string) *IdentityAwsService {
	return &IdentityAwsService{
		s3Client: s3,
		secrets:  secrets,
		kms:      kms,
		region:   region,
	}
}
