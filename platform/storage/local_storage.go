package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalStorage implements Storage using the local filesystem
type LocalStorage struct {
	root string
}

// NewLocalStorage creates a new local storage backend
func NewLocalStorage(root string) (*LocalStorage, error) {
	if root == "" {
		return nil, fmt.Errorf("root directory is required")
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("invalid root path: %w", err)
	}

	// Create root directory if it doesn't exist
	if err := os.MkdirAll(absRoot, 0755); err != nil {
		return nil, fmt.Errorf("failed to create root directory: %w", err)
	}

	return &LocalStorage{root: absRoot}, nil
}

func (l *LocalStorage) fullPath(key string) string {
	// Clean the key to prevent path traversal
	key = filepath.Clean(key)
	if strings.HasPrefix(key, "..") {
		key = strings.TrimPrefix(key, "..")
		key = strings.TrimPrefix(key, string(filepath.Separator))
	}
	return filepath.Join(l.root, key)
}

func (l *LocalStorage) PutObject(ctx context.Context, key string, body io.Reader, contentType string, metadata map[string]string) error {
	path := l.fullPath(key)

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	return err
}

func (l *LocalStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	path := l.fullPath(key)

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return file, nil
}

func (l *LocalStorage) GetObjectWithRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	path := l.fullPath(key)

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	if start > 0 {
		if _, err := file.Seek(start, io.SeekStart); err != nil {
			file.Close()
			return nil, fmt.Errorf("failed to seek: %w", err)
		}
	}

	if end > start {
		return io.NopCloser(io.LimitReader(file, end-start+1)), nil
	}

	return file, nil
}

func (l *LocalStorage) DeleteObject(ctx context.Context, key string) error {
	path := l.fullPath(key)

	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (l *LocalStorage) DeleteObjects(ctx context.Context, keys []string) error {
	for _, key := range keys {
		if err := l.DeleteObject(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

func (l *LocalStorage) ListObjects(ctx context.Context, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	prefixPath := l.fullPath(prefix)

	var objects []ObjectInfo
	err := filepath.WalkDir(prefixPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(l.root, path)
		if err != nil {
			return err
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		contentType := mime.TypeByExtension(filepath.Ext(relPath))
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		objects = append(objects, ObjectInfo{
			Key:          relPath,
			Size:         info.Size(),
			LastModified: info.ModTime(),
			ContentType:  contentType,
			StorageClass: "STANDARD",
		})

		if int32(len(objects)) >= maxKeys && maxKeys > 0 {
			return filepath.SkipDir
		}
		return nil
	})

	return objects, err
}

func (l *LocalStorage) HeadObject(ctx context.Context, key string) (*ObjectInfo, error) {
	path := l.fullPath(key)

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
		}
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	contentType := mime.TypeByExtension(filepath.Ext(key))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	return &ObjectInfo{
		Key:          key,
		Size:         info.Size(),
		LastModified: info.ModTime(),
		ContentType:  contentType,
		StorageClass: "STANDARD",
	}, nil
}

func (l *LocalStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := l.HeadObject(ctx, key)
	if err != nil {
		return false, err
	}
	return true, nil
}

func (l *LocalStorage) GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error) {
	// Local storage doesn't support presigned URLs
	return "", &StorageError{Code: "NOT_SUPPORTED", Message: "presigned URLs not supported for local storage"}
}

func (l *LocalStorage) GeneratePresignedPutURL(ctx context.Context, key string, contentType string, expiration time.Duration) (string, error) {
	return "", &StorageError{Code: "NOT_SUPPORTED", Message: "presigned URLs not supported for local storage"}
}

func (l *LocalStorage) CopyObject(ctx context.Context, srcKey, destKey string) error {
	srcPath := l.fullPath(srcKey)
	destPath := l.fullPath(destKey)

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("failed to open source: %w", err)
	}
	defer srcFile.Close()

	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, srcFile)
	return err
}

func (l *LocalStorage) MoveObject(ctx context.Context, srcKey, destKey string) error {
	srcPath := l.fullPath(srcKey)
	destPath := l.fullPath(destKey)

	destDir := filepath.Dir(destPath)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := os.Rename(srcPath, destPath); err != nil {
		// Fallback to copy + delete
		if err := l.CopyObject(ctx, srcKey, destKey); err != nil {
			return err
		}
		return l.DeleteObject(ctx, srcKey)
	}
	return nil
}

func (l *LocalStorage) GetBucketLocation(ctx context.Context) (string, error) {
	return "local", nil
}

func (l *LocalStorage) GetStorageClass(ctx context.Context, key string) (string, error) {
	return "STANDARD", nil
}

func (l *LocalStorage) SetStorageClass(ctx context.Context, key string, storageClass string) error {
	// No-op for local storage
	return nil
}

// CloudFrontStorage wraps an S3 storage with CloudFront URL generation
type CloudFrontStorage struct {
	storage      Storage
	cloudFrontURL string
	bucket       string
}

// NewCloudFrontStorage creates a CloudFront-backed storage
func NewCloudFrontStorage(cloudFrontURL, bucket string) (*CloudFrontStorage, error) {
	if cloudFrontURL == "" {
		return nil, fmt.Errorf("cloudfront URL is required")
	}
	// Ensure URL ends with /
	if !strings.HasSuffix(cloudFrontURL, "/") {
		cloudFrontURL += "/"
	}

	// For CloudFront, we still need an underlying S3 storage
	// This is a simplified version - in production you'd pass the S3 storage
	return &CloudFrontStorage{
		cloudFrontURL: cloudFrontURL,
		bucket:        bucket,
	}, nil
}

func (c *CloudFrontStorage) PutObject(ctx context.Context, key string, body io.Reader, contentType string, metadata map[string]string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for writes"}
}

func (c *CloudFrontStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for reads"}
}

func (c *CloudFrontStorage) GetObjectWithRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	return nil, &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for reads"}
}

func (c *CloudFrontStorage) DeleteObject(ctx context.Context, key string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for deletes"}
}

func (c *CloudFrontStorage) DeleteObjects(ctx context.Context, keys []string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for deletes"}
}

func (c *CloudFrontStorage) ListObjects(ctx context.Context, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	return nil, &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for listing"}
}

func (c *CloudFrontStorage) HeadObject(ctx context.Context, key string) (*ObjectInfo, error) {
	return nil, &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for head"}
}

func (c *CloudFrontStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	return false, &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage"}
}

func (c *CloudFrontStorage) GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error) {
	// Generate CloudFront signed URL
	return c.cloudFrontURL + key, nil
}

func (c *CloudFrontStorage) GeneratePresignedPutURL(ctx context.Context, key string, contentType string, expiration time.Duration) (string, error) {
	return "", &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage for put"}
}

func (c *CloudFrontStorage) CopyObject(ctx context.Context, srcKey, destKey string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage"}
}

func (c *CloudFrontStorage) MoveObject(ctx context.Context, srcKey, destKey string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage"}
}

func (c *CloudFrontStorage) GetBucketLocation(ctx context.Context) (string, error) {
	return "cloudfront", nil
}

func (c *CloudFrontStorage) GetStorageClass(ctx context.Context, key string) (string, error) {
	return "STANDARD", nil
}

func (c *CloudFrontStorage) SetStorageClass(ctx context.Context, key string, storageClass string) error {
	return &StorageError{Code: "NOT_SUPPORTED", Message: "use underlying S3 storage"}
}

// MemoryStorage implements Storage using in-memory map (for testing)
type MemoryStorage struct {
	data map[string]*memoryObject
}

type memoryObject struct {
	data        []byte
	contentType string
	metadata    map[string]string
	createdAt   time.Time
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]*memoryObject),
	}
}

func (m *MemoryStorage) PutObject(ctx context.Context, key string, body io.Reader, contentType string, metadata map[string]string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}

	m.data[key] = &memoryObject{
		data:        data,
		contentType: contentType,
		metadata:    metadata,
		createdAt:   time.Now(),
	}
	return nil
}

func (m *MemoryStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, ok := m.data[key]
	if !ok {
		return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
	}
	return io.NopCloser(bytes.NewReader(obj.data)), nil
}

func (m *MemoryStorage) GetObjectWithRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	obj, ok := m.data[key]
	if !ok {
		return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
	}

	if start < 0 || start >= int64(len(obj.data)) {
		return io.NopCloser(bytes.NewReader([]byte{})), nil
	}

	if end >= int64(len(obj.data)) {
		end = int64(len(obj.data)) - 1
	}

	return io.NopCloser(bytes.NewReader(obj.data[start:end+1])), nil
}

func (m *MemoryStorage) DeleteObject(ctx context.Context, key string) error {
	delete(m.data, key)
	return nil
}

func (m *MemoryStorage) DeleteObjects(ctx context.Context, keys []string) error {
	for _, key := range keys {
		delete(m.data, key)
	}
	return nil
}

func (m *MemoryStorage) ListObjects(ctx context.Context, prefix string, maxKeys int32) ([]ObjectInfo, error) {
	var objects []ObjectInfo
	for key, obj := range m.data {
		if strings.HasPrefix(key, prefix) {
			objects = append(objects, ObjectInfo{
				Key:          key,
				Size:         int64(len(obj.data)),
				LastModified: obj.createdAt,
				ContentType:  obj.contentType,
				StorageClass: "STANDARD",
				Metadata:     obj.metadata,
			})
			if maxKeys > 0 && int32(len(objects)) >= maxKeys {
				break
			}
		}
	}
	return objects, nil
}

func (m *MemoryStorage) HeadObject(ctx context.Context, key string) (*ObjectInfo, error) {
	obj, ok := m.data[key]
	if !ok {
		return nil, &StorageError{Code: "NOT_FOUND", Message: "object not found"}
	}

	return &ObjectInfo{
		Key:          key,
		Size:         int64(len(obj.data)),
		LastModified: obj.createdAt,
		ContentType:  obj.contentType,
		StorageClass: "STANDARD",
		Metadata:     obj.metadata,
	}, nil
}

func (m *MemoryStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, ok := m.data[key]
	return ok, nil
}

func (m *MemoryStorage) GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error) {
	return "", &StorageError{Code: "NOT_SUPPORTED", Message: "presigned URLs not supported for memory storage"}
}

func (m *MemoryStorage) GeneratePresignedPutURL(ctx context.Context, key string, contentType string, expiration time.Duration) (string, error) {
	return "", &StorageError{Code: "NOT_SUPPORTED", Message: "presigned URLs not supported for memory storage"}
}

func (m *MemoryStorage) CopyObject(ctx context.Context, srcKey, destKey string) error {
	obj, ok := m.data[srcKey]
	if !ok {
		return &StorageError{Code: "NOT_FOUND", Message: "source object not found"}
	}

	m.data[destKey] = &memoryObject{
		data:        append([]byte(nil), obj.data...),
		contentType: obj.contentType,
		metadata:    obj.metadata,
		createdAt:   time.Now(),
	}
	return nil
}

func (m *MemoryStorage) MoveObject(ctx context.Context, srcKey, destKey string) error {
	if err := m.CopyObject(ctx, srcKey, destKey); err != nil {
		return err
	}
	return m.DeleteObject(ctx, srcKey)
}

func (m *MemoryStorage) GetBucketLocation(ctx context.Context) (string, error) {
	return "memory", nil
}

func (m *MemoryStorage) GetStorageClass(ctx context.Context, key string) (string, error) {
	return "STANDARD", nil
}

func (m *MemoryStorage) SetStorageClass(ctx context.Context, key string, storageClass string) error {
	return nil
}
