package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// Storage defines the interface for object storage operations
type Storage interface {
	// PutObject uploads an object to storage
	PutObject(ctx context.Context, key string, body io.Reader, contentType string, metadata map[string]string) error

	// GetObject retrieves an object from storage
	GetObject(ctx context.Context, key string) (io.ReadCloser, error)

	// GetObjectWithRange retrieves a byte range of an object
	GetObjectWithRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error)

	// DeleteObject removes an object from storage
	DeleteObject(ctx context.Context, key string) error

	// DeleteObjects removes multiple objects from storage
	DeleteObjects(ctx context.Context, keys []string) error

	// ListObjects lists objects with a prefix
	ListObjects(ctx context.Context, prefix string, maxKeys int32) ([]ObjectInfo, error)

	// HeadObject retrieves metadata for an object without the body
	HeadObject(ctx context.Context, key string) (*ObjectInfo, error)

	// ObjectExists checks if an object exists
	ObjectExists(ctx context.Context, key string) (bool, error)

	// GeneratePresignedURL generates a presigned URL for an object
	GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error)

	// GeneratePresignedPutURL generates a presigned URL for uploading
	GeneratePresignedPutURL(ctx context.Context, key string, contentType string, expiration time.Duration) (string, error)

	// CopyObject copies an object within or across buckets
	CopyObject(ctx context.Context, srcKey, destKey string) error

	// MoveObject moves an object (copy + delete)
	MoveObject(ctx context.Context, srcKey, destKey string) error

	// GetBucketLocation returns the bucket's region
	GetBucketLocation(ctx context.Context) (string, error)

	// GetStorageClass returns the storage class for a key
	GetStorageClass(ctx context.Context, key string) (string, error)

	// SetStorageClass changes the storage class for a key
	SetStorageClass(ctx context.Context, key string, storageClass string) error
}

// ObjectInfo contains metadata about a stored object
type ObjectInfo struct {
	Key          string
	Size         int64
	LastModified time.Time
	ContentType  string
	ETag         string
	StorageClass string
	Metadata     map[string]string
}

// StorageBackend represents the type of storage backend
type StorageBackend string

const (
	StorageBackendLocal    StorageBackend = "local"
	StorageBackendMemory   StorageBackend = "memory"
	StorageBackendS3       StorageBackend = "s3"
	StorageBackendCloudFront StorageBackend = "cloudfront"
)

// Config holds storage configuration
type Config struct {
	Backend       StorageBackend
	LocalRoot     string
	S3Bucket      string
	S3Region      string
	S3Endpoint    string
	S3AccessKey   string
	S3SecretKey   string
	S3UseSSL      bool
	S3Prefix      string
	CloudFrontURL string
}

// CloudFrontSignedUrlProvider generates signed URLs for CloudFront
type CloudFrontSignedUrlProvider interface {
	GenerateSignedURL(ctx context.Context, key string, expiration time.Duration) (string, error)
	GenerateSignedCookie(ctx context.Context, key string, expiration time.Duration) (map[string]string, error)
}

// NewStorage creates a storage instance based on config
func NewStorage(ctx context.Context, cfg Config) (Storage, error) {
	switch cfg.Backend {
	case StorageBackendLocal:
		return NewLocalStorage(cfg.LocalRoot)
	case StorageBackendMemory:
		return NewMemoryStorage(), nil
	case StorageBackendS3:
		return NewS3Storage(ctx, S3Config{
			Bucket:    cfg.S3Bucket,
			Region:    cfg.S3Region,
			Endpoint:  cfg.S3Endpoint,
			AccessKey: cfg.S3AccessKey,
			SecretKey: cfg.S3SecretKey,
			UseSSL:    cfg.S3UseSSL,
			Prefix:    cfg.S3Prefix,
		})
	case StorageBackendCloudFront:
		return NewCloudFrontStorage(cfg.CloudFrontURL, cfg.S3Bucket)
	default:
		return nil, ErrUnsupportedBackend
	}
}

// ErrUnsupportedBackend is returned when an unsupported backend is requested
var ErrUnsupportedBackend = &StorageError{
	Code:    "UNSUPPORTED_BACKEND",
	Message: "unsupported storage backend",
}

// StorageError represents a storage error
type StorageError struct {
	Code    string
	Message string
	Err     error
}

func (e *StorageError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *StorageError) Unwrap() error {
	return e.Err
}

// IsNotFound returns true if the error indicates the object was not found
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}
	if err.Error() == "not found" {
		return true
	}
	var se *StorageError
	if errors.As(err, &se) && se.Code == "NOT_FOUND" {
		return true
	}
	return false
}
