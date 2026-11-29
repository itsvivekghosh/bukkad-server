package aws

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// Config holds AWS configuration.
type Config struct {
	Region       string
	AccessKey    string
	SecretKey    string
	SessionToken string
	Region       string
}

// AwsService provides a unified interface for AWS SDK clients.
type AwsService struct {
	sdkCfg aws.Config
}

// NewAwsService creates a new AWS service with the given configuration.
func NewAwsService(ctx context.Context, cfg *Config) (*AwsService, error) {
	var opts []func(*config.LoadOptions) error

	if cfg.Region != "" {
		opts = append(opts, config.WithRegion(cfg.Region))
	}

	if cfg.AccessKey != "" && cfg.SecretKey != "" {
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, cfg.SessionToken),
		))
	}

	sdkCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, err
	}

	return &AwsService{sdkCfg: sdkCfg}, nil
}

// Client returns the underlying AWS SDK config.
func (s *AwsService) Client() *aws.Config {
	return &s.sdkCfg
}