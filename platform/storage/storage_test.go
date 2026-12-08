package storage

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMemoryStorage_PutAndGet(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	// Test PutObject
	err := storage.PutObject(ctx, "test-key", io.NopCloser(bytes.NewReader([]byte("test-value"))), "text/plain", nil)
	require.NoError(t, err)

	// Test GetObject
	reader, err := storage.GetObject(ctx, "test-key")
	require.NoError(t, err)
	defer reader.Close()

	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Equal(t, "test-value", string(data))
}

func TestMemoryStorage_Delete(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	// Put and delete
	err := storage.PutObject(ctx, "test-key", io.NopCloser(bytes.NewReader([]byte("test-value"))), "text/plain", nil)
	require.NoError(t, err)

	err = storage.DeleteObject(ctx, "test-key")
	require.NoError(t, err)

	// Verify deleted
	_, err = storage.GetObject(ctx, "test-key")
	assert.Error(t, err)
}

func TestMemoryStorage_ListObjects(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	// Put multiple objects
	err := storage.PutObject(ctx, "prefix/key1", io.NopCloser(bytes.NewReader([]byte("value1"))), "text/plain", nil)
	require.NoError(t, err)
	err = storage.PutObject(ctx, "prefix/key2", io.NopCloser(bytes.NewReader([]byte("value2"))), "text/plain", nil)
	require.NoError(t, err)
	err = storage.PutObject(ctx, "other/key3", io.NopCloser(bytes.NewReader([]byte("value3"))), "text/plain", nil)
	require.NoError(t, err)

	// List with prefix
	objects, err := storage.ListObjects(ctx, "prefix/", 10)
	require.NoError(t, err)
	assert.Len(t, objects, 2)
}

func TestMemoryStorage_HeadObject(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	err := storage.PutObject(ctx, "test-key", io.NopCloser(bytes.NewReader([]byte("test-value"))), "text/plain", map[string]string{"meta": "data"})
	require.NoError(t, err)

	info, err := storage.HeadObject(ctx, "test-key")
	require.NoError(t, err)
	assert.Equal(t, "test-key", info.Key)
	assert.Equal(t, int64(10), info.Size)
	assert.Equal(t, "text/plain", info.ContentType)
	assert.Equal(t, "data", info.Metadata["meta"])
}

func TestMemoryStorage_ObjectExists(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	exists, err := storage.ObjectExists(ctx, "nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)

	err = storage.PutObject(ctx, "test-key", io.NopCloser(bytes.NewReader([]byte("value"))), "text/plain", nil)
	require.NoError(t, err)

	exists, err = storage.ObjectExists(ctx, "test-key")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestMemoryStorage_CopyAndMove(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	err := storage.PutObject(ctx, "source", io.NopCloser(bytes.NewReader([]byte("value"))), "text/plain", nil)
	require.NoError(t, err)

	// Copy
	err = storage.CopyObject(ctx, "source", "dest")
	require.NoError(t, err)

	// Verify both exist
	_, err = storage.GetObject(ctx, "source")
	require.NoError(t, err)
	_, err = storage.GetObject(ctx, "dest")
	require.NoError(t, err)

	// Move
	err = storage.MoveObject(ctx, "source", "moved")
	require.NoError(t, err)

	// Verify source gone, moved exists
	_, err = storage.GetObject(ctx, "source")
	assert.Error(t, err)
	_, err = storage.GetObject(ctx, "moved")
	require.NoError(t, err)
}

func TestMemoryStorage_GetObjectWithRange(t *testing.T) {
	ctx := context.Background()
	storage := NewMemoryStorage()

	data := []byte("0123456789")
	err := storage.PutObject(ctx, "test-key", io.NopCloser(bytes.NewReader(data)), "text/plain", nil)
	require.NoError(t, err)

	// Get range 2-5
	reader, err := storage.GetObjectWithRange(ctx, "test-key", 2, 5)
	require.NoError(t, err)
	defer reader.Close()

	result, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Equal(t, "2345", string(result))
}

func TestLocalStorage_Basic(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	storage, err := NewLocalStorage(tmpDir)
	require.NoError(t, err)

	// Put
	err = storage.PutObject(ctx, "test.txt", io.NopCloser(bytes.NewReader([]byte("hello"))), "text/plain", nil)
	require.NoError(t, err)

	// Get
	reader, err := storage.GetObject(ctx, "test.txt")
	require.NoError(t, err)
	defer reader.Close()

	data, err := io.ReadAll(reader)
	require.NoError(t, err)
	assert.Equal(t, "hello", string(data))

	// Head
	info, err := storage.HeadObject(ctx, "test.txt")
	require.NoError(t, err)
	assert.Equal(t, "test.txt", info.Key)
	assert.Equal(t, int64(5), info.Size)

	// Delete
	err = storage.DeleteObject(ctx, "test.txt")
	require.NoError(t, err)

	_, err = storage.GetObject(ctx, "test.txt")
	assert.Error(t, err)
}

func TestLocalStorage_ListObjects(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	storage, err := NewLocalStorage(tmpDir)
	require.NoError(t, err)

	// Create nested structure
	err = storage.PutObject(ctx, "dir1/file1.txt", io.NopCloser(bytes.NewReader([]byte("1"))), "text/plain", nil)
	require.NoError(t, err)
	err = storage.PutObject(ctx, "dir1/file2.txt", io.NopCloser(bytes.NewReader([]byte("2"))), "text/plain", nil)
	require.NoError(t, err)
	err = storage.PutObject(ctx, "dir2/file3.txt", io.NopCloser(bytes.NewReader([]byte("3"))), "text/plain", nil)
	require.NoError(t, err)

	objects, err := storage.ListObjects(ctx, "dir1/", 10)
	require.NoError(t, err)
	assert.Len(t, objects, 2)
}

func TestStorageError(t *testing.T) {
	err := &StorageError{Code: "TEST", Message: "test error"}
	assert.Equal(t, "test error", err.Error())

	wrapped := &StorageError{Code: "WRAP", Message: "wrapped", Err: err}
	assert.Contains(t, wrapped.Error(), "wrapped")
	assert.Contains(t, wrapped.Error(), "test error")
}
