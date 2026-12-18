package service

import (
	"context"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockAttachmentRepository implements AttachmentRepositoryInterface for testing
type MockAttachmentRepository struct {
	mock.Mock
}

func (m *MockAttachmentRepository) Create(ctx context.Context, a *repository.Attachment) error {
	args := m.Called(ctx, a)
	return args.Error(0)
}

func (m *MockAttachmentRepository) GetByEntity(ctx context.Context, entityType, entityID string) ([]*repository.Attachment, error) {
	args := m.Called(ctx, entityType, entityID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Attachment), args.Error(1)
}

func (m *MockAttachmentRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockStorageBackend for testing
type MockStorageBackend struct {
	mock.Mock
}

func (m *MockStorageBackend) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	args := m.Called(ctx, key, data, contentType)
	return args.String(0), args.Error(1)
}

func (m *MockStorageBackend) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockStorageBackend) GetURL(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func TestAttachmentValidator_New_Defaults(t *testing.T) {
	validator := NewAttachmentValidator(0, nil, nil)
	require.NotNil(t, validator)
	assert.Equal(t, int64(10*1024*1024), validator.maxFileSize)
	assert.Contains(t, validator.allowedTypes, "image/jpeg")
	assert.Contains(t, validator.allowedTypes, "image/png")
	assert.Contains(t, validator.allowedExts, ".jpg")
	assert.Contains(t, validator.allowedExts, ".png")
}

func TestAttachmentValidator_Validate_Success(t *testing.T) {
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	err := validator.Validate("test.jpg", 500*1024, "image/jpeg")
	require.NoError(t, err)
}

func TestAttachmentValidator_Validate_FileTooLarge(t *testing.T) {
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	err := validator.Validate("test.jpg", 2*1024*1024, "image/jpeg")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds maximum allowed")
}

func TestAttachmentValidator_Validate_InvalidType(t *testing.T) {
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	err := validator.Validate("test.pdf", 500*1024, "application/pdf")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")
}

func TestAttachmentValidator_Validate_InvalidExtension(t *testing.T) {
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	// MIME type check happens first, so this fails with "file type application/pdf not allowed"
	err := validator.Validate("test.pdf", 500*1024, "application/pdf")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not allowed")

	// Test extension check specifically with allowed MIME type
	err = validator.Validate("test.pdf", 500*1024, "image/jpeg")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "extension")
}

func TestAttachmentValidator_Validate_MimeExtensionMismatch(t *testing.T) {
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg", "application/pdf"}, []string{".jpg", ".pdf"})

	// JPEG content type with PDF extension
	err := validator.Validate("test.pdf", 500*1024, "image/jpeg")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match extension")
}

func TestAttachmentService_New(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, nil, nil)

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	require.NotNil(t, service)
}

func TestAttachmentService_UploadAttachment_Success(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	mockStorage.On("Upload", ctx, mock.Anything, mock.Anything, "image/jpeg").Return("https://storage.example.com/attachments/test.jpg", nil)
	mockRepo.On("Create", ctx, mock.MatchedBy(func(a *repository.Attachment) bool {
		return a.EntityType == "post" && a.FileName == "test.jpg" && a.MimeType == "image/jpeg"
	})).Return(nil)

	attachment, err := service.UploadAttachment(ctx, "post", "post-123", "user-123", "test.jpg", []byte("fake image data"), "image/jpeg")
	require.NoError(t, err)
	assert.NotNil(t, attachment)
	assert.Equal(t, "post", attachment.EntityType)
	assert.Equal(t, "post-123", attachment.EntityID)
	assert.Equal(t, "test.jpg", attachment.FileName)
	assert.Equal(t, "image/jpeg", attachment.MimeType)
	assert.Equal(t, "user-123", attachment.UploadedBy)

	mockStorage.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestAttachmentService_UploadAttachment_ValidationError(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(1024, []string{"image/jpeg"}, []string{".jpg"})

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	// File too large
	_, err := service.UploadAttachment(ctx, "post", "post-123", "user-123", "test.jpg", make([]byte, 2048), "image/jpeg")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds maximum allowed")
}

func TestAttachmentService_UploadAttachment_StorageError(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	mockStorage.On("Upload", ctx, mock.Anything, mock.Anything, "image/jpeg").Return("", assert.AnError)

	_, err := service.UploadAttachment(ctx, "post", "post-123", "user-123", "test.jpg", []byte("fake"), "image/jpeg")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "storage upload failed")
}

func TestAttachmentService_UploadAttachment_DbErrorCleansUpStorage(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	mockStorage.On("Upload", ctx, mock.Anything, mock.Anything, "image/jpeg").Return("https://storage.example.com/attachments/test.jpg", nil)
	mockRepo.On("Create", ctx, mock.Anything).Return(assert.AnError)
	mockStorage.On("Delete", ctx, mock.Anything).Return(nil)

	_, err := service.UploadAttachment(ctx, "post", "post-123", "user-123", "test.jpg", []byte("fake"), "image/jpeg")
	require.Error(t, err)

	mockStorage.AssertExpectations(t)
}

func TestAttachmentService_GetAttachments(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, nil, nil)

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	expectedAttachments := []*repository.Attachment{
		{ID: uuid.New().String(), EntityType: "post", EntityID: "post-123", FileName: "test.jpg"},
	}

	mockRepo.On("GetByEntity", ctx, "post", "post-123").Return(expectedAttachments, nil)

	attachments, err := service.GetAttachments(ctx, "post", "post-123")
	require.NoError(t, err)
	assert.Len(t, attachments, 1)

	mockRepo.AssertExpectations(t)
}

func TestAttachmentService_DeleteAttachment_Success(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, nil, nil)

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	attachmentID := uuid.New().String()
	attachment := &repository.Attachment{
		ID:         attachmentID,
		EntityType: "post",
		EntityID:   "post-123",
		URL:        "https://storage.example.com/attachments/key123",
		UploadedBy: "user-123",
	}

	mockRepo.On("GetByEntity", ctx, "", attachmentID).Return([]*repository.Attachment{attachment}, nil)
	mockStorage.On("Delete", ctx, attachment.URL).Return(nil)
	mockRepo.On("Delete", ctx, attachmentID).Return(nil)

	err := service.DeleteAttachment(ctx, attachmentID, "user-123")
	require.NoError(t, err)

	mockStorage.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
}

func TestAttachmentService_DeleteAttachment_NotFound(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, nil, nil)

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	mockRepo.On("GetByEntity", ctx, "", "nonexistent").Return([]*repository.Attachment{}, nil)

	err := service.DeleteAttachment(ctx, "nonexistent", "user-123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestAttachmentService_DeleteAttachment_Unauthorized(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(10*1024*1024, nil, nil)

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)
	ctx := context.Background()

	attachmentID := uuid.New().String()
	attachment := &repository.Attachment{
		ID:         attachmentID,
		UploadedBy: "user-123",
	}

	mockRepo.On("GetByEntity", ctx, "", attachmentID).Return([]*repository.Attachment{attachment}, nil)

	err := service.DeleteAttachment(ctx, attachmentID, "user-456")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
}

func TestAttachmentService_ValidateAndGetInfo(t *testing.T) {
	mockRepo := new(MockAttachmentRepository)
	mockStorage := new(MockStorageBackend)
	validator := NewAttachmentValidator(1024*1024, []string{"image/jpeg"}, []string{".jpg"})

	service := NewAttachmentService(mockRepo, nil, validator, mockStorage)

	info, err := service.ValidateAndGetInfo("test.jpg", 500*1024, "image/jpeg")
	require.NoError(t, err)
	assert.True(t, info["valid"].(bool))
	assert.Equal(t, "test.jpg", info["file_name"])
	assert.Equal(t, int64(500*1024), info["file_size"])
	assert.Equal(t, "image/jpeg", info["content_type"])
	assert.Equal(t, ".jpg", info["extension"])
}

func TestS3StorageBackend(t *testing.T) {
	backend := NewS3StorageBackend("my-bucket", "us-east-1")
	require.NotNil(t, backend)

	url, err := backend.Upload(context.Background(), "key", []byte("data"), "image/jpeg")
	require.NoError(t, err)
	assert.Contains(t, url, "my-bucket")
	assert.Contains(t, url, "us-east-1")
	assert.Contains(t, url, "key")
}

func TestLocalStorageBackend(t *testing.T) {
	backend := NewLocalStorageBackend("/tmp/uploads", "http://localhost:8104/uploads")
	require.NotNil(t, backend)

	url, err := backend.Upload(context.Background(), "key", []byte("data"), "image/jpeg")
	require.NoError(t, err)
	assert.Contains(t, url, "http://localhost:8104/uploads")
	assert.Contains(t, url, "key")
}