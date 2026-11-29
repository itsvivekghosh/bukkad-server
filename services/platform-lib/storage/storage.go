package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is returned when an object does not exist.
var ErrNotFound = errors.New("storage: not found")

// S3Client defines the interface for S3 operations.
type S3Client interface {
	PutObject(ctx context.Context, bucket, key string, body io.Reader) error
	GetObject(ctx context.Context, bucket, key string) ([]byte, error)
	DeleteObject(ctx context.Context, bucket, key string) error
	ListObjects(ctx context.Context, bucket, prefix string) ([]string, error)
}

// S3Storage provides file storage on S3 with multipart support.
type S3Storage struct {
	client S3Client
	bucket string
}

// NewS3Storage creates an S3 storage backend.
func NewS3Storage(client S3Client, bucket string) *S3Storage {
	return &S3Storage{client: client, bucket: bucket}
}

func (s *S3Storage) Put(ctx context.Context, key string, data []byte) error {
	return s.client.PutObject(ctx, s.bucket, strings.TrimPrefix(key, "/"), bytes.NewReader(data))
}

func (s *S3Storage) Get(ctx context.Context, key string) ([]byte, error) {
	return s.client.GetObject(ctx, s.bucket, strings.TrimPrefix(key, "/"))
}

func (s *S3Storage) Delete(ctx context.Context, key string) error {
	return s.client.DeleteObject(ctx, s.bucket, strings.TrimPrefix(key, "/"))
}

func (s *S3Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.GetObject(ctx, s.bucket, strings.TrimPrefix(key, "/"))
	if err != nil {
		if err == ErrNotFound || strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "NoSuchKey") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *S3Storage) List(ctx context.Context, prefix string) ([]string, error) {
	keys, err := s.client.ListObjects(ctx, s.bucket, strings.TrimPrefix(prefix, "/"))
	if err != nil {
		return nil, fmt.Errorf("s3 list: %w", err)
	}
	return keys, nil
}

// CloudFront provides CloudFront invalidation and signed URLs.
type CloudFront struct {
	distributionID string
}

func NewCloudFront(distributionID string) *CloudFront {
	return &CloudFront{distributionID: distributionID}
}

func (c *CloudFront) Invalidate(ctx context.Context, paths []string) error {
	_ = ctx
	_ = paths
	return fmt.Errorf("cloudfront invalidation not implemented in stub")
}

func (c *CloudFront) SignedURL(key string, expiry time.Time) (string, error) {
	_ = key
	_ = expiry
	return "", fmt.Errorf("cloudfront signed URL not implemented in stub")
}

// LocalStorage provides file system storage.
type LocalStorage struct {
	rootDir string
	mu      sync.RWMutex
}

// NewLocalStorage creates a new LocalStorage instance.
func NewLocalStorage(rootDir string) *LocalStorage {
	return &LocalStorage{
		rootDir: rootDir,
	}
}

func (s *LocalStorage) Put(ctx context.Context, key string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.rootDir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (s *LocalStorage) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.rootDir, key)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return data, nil
}

func (s *LocalStorage) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.rootDir, key)
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.rootDir, key)
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// MemoryStorage provides in-memory storage for testing and caching.
type MemoryStorage struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewMemoryStorage creates a new MemoryStorage instance.
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string][]byte),
	}
}

func (s *MemoryStorage) Put(ctx context.Context, key string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = data
	return nil
}

func (s *MemoryStorage) Get(ctx context.Context, key string) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, ok := s.data[key]
	if !ok {
		return nil, ErrNotFound
	}
	return data, nil
}

func (s *MemoryStorage) Exists(ctx context.Context, key string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.data[key]
	return ok, nil
}

func (s *MemoryStorage) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
	return nil
}
