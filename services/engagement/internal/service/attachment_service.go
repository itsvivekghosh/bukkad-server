package service

import (
	"context"
	"fmt"
	"mime"
	"path/filepath"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttachmentService struct {
	attachmentRepo *repository.AttachmentRepository
	db             *pgxpool.Pool
	validator      *AttachmentValidator
	storageBackend StorageBackend
}

type StorageBackend interface {
	Upload(ctx context.Context, key string, data []byte, contentType string) (string, error)
	Delete(ctx context.Context, key string) error
	GetURL(ctx context.Context, key string) (string, error)
}

type AttachmentValidator struct {
	maxFileSize   int64
	allowedTypes  []string
	allowedExts   []string
}

func NewAttachmentValidator(maxFileSize int64, allowedTypes, allowedExts []string) *AttachmentValidator {
	if maxFileSize <= 0 {
		maxFileSize = 10 * 1024 * 1024 // 10MB default
	}
	if len(allowedTypes) == 0 {
		allowedTypes = []string{
			"image/jpeg", "image/png", "image/gif", "image/webp",
			"application/pdf",
			"text/plain",
		}
	}
	if len(allowedExts) == 0 {
		allowedExts = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".pdf", ".txt"}
	}
	return &AttachmentValidator{
		maxFileSize:  maxFileSize,
		allowedTypes: allowedTypes,
		allowedExts:  allowedExts,
	}
}

func (av *AttachmentValidator) Validate(fileName string, fileSize int64, contentType string) error {
	if fileSize > av.maxFileSize {
		return fmt.Errorf("file size %d exceeds maximum allowed %d", fileSize, av.maxFileSize)
	}
	
	// Check MIME type
	allowed := false
	for _, t := range av.allowedTypes {
		if t == contentType {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("file type %s not allowed", contentType)
	}
	
	// Check extension
	ext := filepath.Ext(fileName)
	allowed = false
	for _, e := range av.allowedExts {
		if e == ext {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("file extension %s not allowed", ext)
	}
	
	// Verify MIME type matches extension
	expectedType := mime.TypeByExtension(ext)
	if expectedType != "" && expectedType != contentType {
		return fmt.Errorf("MIME type %s does not match extension %s", contentType, ext)
	}
	
	return nil
}

func NewAttachmentService(
	attachmentRepo *repository.AttachmentRepository,
	db *pgxpool.Pool,
	validator *AttachmentValidator,
	storage StorageBackend,
) *AttachmentService {
	return &AttachmentService{
		attachmentRepo: attachmentRepo,
		db:             db,
		validator:      validator,
		storageBackend: storage,
	}
}

func (as *AttachmentService) UploadAttachment(ctx context.Context, entityType, entityID, uploadedBy, fileName string, fileData []byte, contentType string) (*repository.Attachment, error) {
	// Validate
	if err := as.validator.Validate(fileName, int64(len(fileData)), contentType); err != nil {
		return nil, err
	}
	
	// Generate storage key
	key := fmt.Sprintf("%s/%s/%s/%s", entityType, entityID, uuid.New().String(), fileName)
	
	// Upload to storage backend
	url, err := as.storageBackend.Upload(ctx, key, fileData, contentType)
	if err != nil {
		return nil, fmt.Errorf("storage upload failed: %w", err)
	}
	
	// Create attachment record
	attachment := &repository.Attachment{
		ID:         uuid.New().String(),
		EntityType: entityType,
		EntityID:   entityID,
		URL:        url,
		FileName:   fileName,
		FileSize:   int64(len(fileData)),
		MimeType:   contentType,
		UploadedBy: uploadedBy,
		CreatedAt:  time.Now(),
	}
	
	err = as.attachmentRepo.Create(ctx, attachment)
	if err != nil {
		// Try to clean up storage
		as.storageBackend.Delete(ctx, key)
		return nil, err
	}
	
	return attachment, nil
}

func (as *AttachmentService) GetAttachments(ctx context.Context, entityType, entityID string) ([]*repository.Attachment, error) {
	return as.attachmentRepo.GetByEntity(ctx, entityType, entityID)
}

func (as *AttachmentService) DeleteAttachment(ctx context.Context, attachmentID, userID string) error {
	attachments, err := as.attachmentRepo.GetByEntity(ctx, "", attachmentID)
	if err != nil || len(attachments) == 0 {
		return fmt.Errorf("attachment not found")
	}
	
	attachment := attachments[0]
	if attachment.UploadedBy != userID {
		return fmt.Errorf("unauthorized to delete attachment")
	}
	
	// Delete from storage
	key := attachment.URL // Assuming URL contains the key or we extract it
	as.storageBackend.Delete(ctx, key)
	
	// Delete from database
	return as.attachmentRepo.Delete(ctx, attachmentID)
}

func (as *AttachmentService) ValidateAndGetInfo(fileName string, fileSize int64, contentType string) (map[string]interface{}, error) {
	err := as.validator.Validate(fileName, fileSize, contentType)
	if err != nil {
		return nil, err
	}
	
	return map[string]interface{}{
		"valid":       true,
		"file_name":   fileName,
		"file_size":   fileSize,
		"content_type": contentType,
		"extension":   filepath.Ext(fileName),
	}, nil
}

// S3StorageBackend implements StorageBackend using AWS S3
type S3StorageBackend struct {
	bucket string
	region string
	// In production, use AWS SDK v2 S3 client
}

func NewS3StorageBackend(bucket, region string) *S3StorageBackend {
	return &S3StorageBackend{bucket: bucket, region: region}
}

func (s3 *S3StorageBackend) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	// In production, use AWS SDK to upload to S3
	// For now, return a mock URL
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s3.bucket, s3.region, key), nil
}

func (s3 *S3StorageBackend) Delete(ctx context.Context, key string) error {
	// In production, use AWS SDK to delete from S3
	return nil
}

func (s3 *S3StorageBackend) GetURL(ctx context.Context, key string) (string, error) {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s3.bucket, s3.region, key), nil
}

// LocalStorageBackend implements StorageBackend using local filesystem
type LocalStorageBackend struct {
	basePath string
	baseURL  string
}

func NewLocalStorageBackend(basePath, baseURL string) *LocalStorageBackend {
	return &LocalStorageBackend{basePath: basePath, baseURL: baseURL}
}

func (ls *LocalStorageBackend) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	// In production, write to local filesystem
	return fmt.Sprintf("%s/%s", ls.baseURL, key), nil
}

func (ls *LocalStorageBackend) Delete(ctx context.Context, key string) error {
	// In production, delete from local filesystem
	return nil
}

func (ls *LocalStorageBackend) GetURL(ctx context.Context, key string) (string, error) {
	return fmt.Sprintf("%s/%s", ls.baseURL, key), nil
}