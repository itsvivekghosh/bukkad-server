package response

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOK(t *testing.T) {
	data := map[string]string{"name": "John"}
	resp := OK("req-123", data)
	assert.True(t, resp.Success)
	assert.Equal(t, "req-123", resp.RequestID)
	assert.Equal(t, data, resp.Data)
}

func TestCreated(t *testing.T) {
	data := map[string]string{"id": "1"}
	resp := Created("req-123", data)
	assert.True(t, resp.Success)
	assert.Equal(t, "req-123", resp.RequestID)
	assert.Equal(t, data, resp.Data)
}

func TestNoContent(t *testing.T) {
	resp := NoContent("req-123")
	assert.True(t, resp.Success)
	assert.Equal(t, "req-123", resp.RequestID)
	assert.Nil(t, resp.Data)
}

func TestError(t *testing.T) {
	resp := Error("req-123", "RESOURCE_NOT_FOUND", "user not found")
	assert.False(t, resp.Success)
	assert.Equal(t, "req-123", resp.RequestID)
	assert.Equal(t, "RESOURCE_NOT_FOUND", resp.ErrorCode)
	assert.Equal(t, "user not found", resp.Message)
}

func TestNewListResponse(t *testing.T) {
	items := []string{"a", "b", "c"}
	resp := NewListResponse("req-123", items, 100, 1, 20)
	assert.True(t, resp.Success)
	assert.Equal(t, "req-123", resp.RequestID)
	assert.Equal(t, 3, len(resp.Data))
	assert.Equal(t, int64(100), resp.Meta.TotalItems)
	assert.Equal(t, 1, resp.Meta.Page)
	assert.Equal(t, 20, resp.Meta.PageSize)
	assert.Equal(t, 5, resp.Meta.TotalPages)
}

func TestNewListResponse_Empty(t *testing.T) {
	resp := NewListResponse("req-123", []string{}, 0, 1, 20)
	assert.True(t, resp.Success)
	assert.Equal(t, 0, len(resp.Data))
	assert.Equal(t, int64(0), resp.Meta.TotalItems)
	assert.Equal(t, 0, resp.Meta.TotalPages)
}

func TestNewListResponse_LastPage(t *testing.T) {
	resp := NewListResponse("req-123", []string{"last"}, 41, 3, 20)
	assert.True(t, resp.Success)
	assert.Equal(t, 3, resp.Meta.Page)
	assert.Equal(t, 3, resp.Meta.TotalPages)
}

func TestPaginationMeta(t *testing.T) {
	meta := PaginationMeta{Page: 1, PageSize: 20, TotalItems: 100, TotalPages: 5}
	assert.Equal(t, 1, meta.Page)
	assert.Equal(t, 20, meta.PageSize)
	assert.Equal(t, int64(100), meta.TotalItems)
	assert.Equal(t, 5, meta.TotalPages)
}
