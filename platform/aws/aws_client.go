package aws

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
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
	cfg    AWSConfig
	awsCfg aws.Config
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

	if !cfg.UseSSL {
		opts = append(opts, func(o *config.LoadOptions) error {
			o.HTTPClient = &http.Client{
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
				},
			}
			return nil
		})
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &ClientFactory{
		cfg:    cfg,
		awsCfg: awsCfg,
	}, nil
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
