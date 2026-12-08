package storage

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Config holds S3 storage configuration
type S3Config struct {
	Bucket    string
	Region    string
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
	Prefix    string
}

// s3Storage implements Storage using AWS S3
type s3Storage struct {
	client     *s3.Client
	bucket     string
	prefix     string
	downloader *manager.Downloader
	uploader   *manager.Uploader
	presigner  *s3.PresignClient
}

// NewS3Storage creates a new S3 storage backend
func NewS3Storage(ctx context.Context, cfg S3Config) (Storage, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("bucket is required")
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
	}

	if cfg.AccessKey != "" && cfg.SecretKey != "" {
		creds := credentials.NewStaticCredentialsProvider(
			cfg.AccessKey,
			cfg.SecretKey,
			"",
		)
		opts = append(opts, config.WithCredentialsProvider(creds))
	}

	if cfg.Endpoint != "" {
		opts = append(opts, config.WithBaseEndpoint(cfg.Endpoint))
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

	client := s3.NewFromConfig(awsCfg)

	// Verify bucket exists
	_, err = client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(cfg.Bucket),
	})
	if err != nil {
		return nil, fmt.Errorf("bucket not accessible: %w", err)
	}

	prefix := cfg.Prefix
	if prefix != "" && prefix[len(prefix)-1] != '/' {
		prefix += "/"
	}

	return &s3Storage{
		client:     client,
		bucket:     cfg.Bucket,
		prefix:     prefix,
		downloader: manager.NewDownloader(client),
		uploader:   manager.NewUploader(client),
		presigner:  s3.NewPresignClient(client),
	}, nil
}

func (s *s3Storage) fullKey(key string) string {
	return s.prefix + key
}

func (s *s3Storage) PutObject(ctx context.Context, key string, body io.Reader, contentType string, metadata map[string]string) error {
	fullKey := s.fullKey(key)

	_, err := s.uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(fullKey),
		Body:        body,
		ContentType: aws.String(contentType),
		Metadata:    metadata,
	})
	return err
}

func (s *s3Storage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	fullKey := s.fullKey(key)

	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fullKey),
	})
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}

func (s *s3Storage) GetObjectWithRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	fullKey := s.fullKey(key)

	rangeHeader := fmt.Sprintf("bytes=%d-%d", start, end)
	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fullKey),
		Range:  aws.String(rangeHeader),
	})
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}

func (s *s3Storage) DeleteObject(ctx context.Context, key string) error {
	fullKey := s.fullKey(key)

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fullKey),
	})
	return err
}

func (s *s3Storage) DeleteObjects(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	objects := make([]types.ObjectIdentifier, len(keys))
	for i, key := range keys {
		objects[i] = types.ObjectIdentifier{
			Key: aws.String(s.fullKey(key)),
		}
	}

	_, err := s.client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
		Bucket: aws.String(s.bucket),
		Delete: &types.Delete{
			Objects: objects,
			Quiet:   aws.Bool(true),
		},
	})
	return err
}

func (s *s3Storage) ListObjects(ctx context.Context, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	fullPrefix := s.fullKey(prefix)

	var objects []ObjectInfo
	paginator := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket:  aws.String(s.bucket),
		Prefix:  aws.String(fullPrefix),
		MaxKeys: aws.Int32(maxKeys),
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, obj := range output.Contents {
			objects = append(objects, ObjectInfo{
				Key:          s.stripPrefix(aws.ToString(obj.Key)),
				Size:         aws.ToInt64(obj.Size),
				LastModified: aws.ToTime(obj.LastModified),
				ETag:         aws.ToString(obj.ETag),
				StorageClass: string(obj.StorageClass),
			})
		}
	}
	return objects, nil
}

func (s *s3Storage) HeadObject(ctx context.Context, key string) (*ObjectInfo, error) {
	fullKey := s.fullKey(key)

	output, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fullKey),
	})
	if err != nil {
		return nil, err
	}

	return &ObjectInfo{
		Key:          key,
		Size:         aws.ToInt64(output.ContentLength),
		LastModified: aws.ToTime(output.LastModified),
		ContentType:  aws.ToString(output.ContentType),
		ETag:         aws.ToString(output.ETag),
		StorageClass: string(output.StorageClass),
		Metadata:     output.Metadata,
	}, nil
}

func (s *s3Storage) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := s.HeadObject(ctx, key)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *s3Storage) GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error) {
	fullKey := s.fullKey(key)

	req, err := s.presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fullKey),
	}, s3.WithPresignExpires(expiration))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

func (s *s3Storage) GeneratePresignedPutURL(ctx context.Context, key string, contentType string, expiration time.Duration) (string, error) {
	fullKey := s.fullKey(key)

	req, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(fullKey),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(expiration))
	if err != nil {
		return "", err
	}
	return req.URL, nil
}

func (s *s3Storage) CopyObject(ctx context.Context, srcKey, destKey string) error {
	srcFullKey := s.fullKey(srcKey)
	destFullKey := s.fullKey(destKey)

	copySource := url.PathEscape(s.bucket) + "/" + url.PathEscape(srcFullKey)

	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(s.bucket),
		Key:        aws.String(destFullKey),
		CopySource: aws.String(copySource),
	})
	return err
}

func (s *s3Storage) MoveObject(ctx context.Context, srcKey, destKey string) error {
	if err := s.CopyObject(ctx, srcKey, destKey); err != nil {
		return err
	}
	return s.DeleteObject(ctx, srcKey)
}

func (s *s3Storage) GetBucketLocation(ctx context.Context) (string, error) {
	output, err := s.client.GetBucketLocation(ctx, &s3.GetBucketLocationInput{
		Bucket: aws.String(s.bucket),
	})
	if err != nil {
		return "", err
	}
	return string(output.LocationConstraint), nil
}

func (s *s3Storage) GetStorageClass(ctx context.Context, key string) (string, error) {
	info, err := s.HeadObject(ctx, key)
	if err != nil {
		return "", err
	}
	return info.StorageClass, nil
}

func (s *s3Storage) SetStorageClass(ctx context.Context, key string, storageClass string) error {
	fullKey := s.fullKey(key)

	// Copy object to itself with new storage class
	_, err := s.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:           aws.String(s.bucket),
		Key:              aws.String(fullKey),
		CopySource:       aws.String(s.bucket + "/" + fullKey),
		StorageClass:     types.StorageClass(storageClass),
		MetadataDirective: types.MetadataDirectiveCopy,
	})
	return err
}

func (s *s3Storage) stripPrefix(key string) string {
	if s.prefix != "" && len(key) > len(s.prefix) && key[:len(s.prefix)] == s.prefix {
		return key[len(s.prefix):]
	}
	return key
}
