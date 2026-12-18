package gormx

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// TestEntity for testing
type TestEntity struct {
	BaseModel
	Name string
}

func TestBaseModel(t *testing.T) {
	now := time.Now()
	model := BaseModel{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
	}

	assert.NotEqual(t, uuid.Nil, model.ID)
	assert.Equal(t, now, model.CreatedAt)
	assert.Equal(t, now, model.UpdatedAt)
	assert.Equal(t, 1, model.Version)
}

func TestPagination_Normalize(t *testing.T) {
	p := &Pagination{Page: 0, PageSize: 0}
	p.Normalize()
	assert.Equal(t, 1, p.Page)
	assert.Equal(t, 20, p.PageSize)

	p = &Pagination{Page: 2, PageSize: 50}
	p.Normalize()
	assert.Equal(t, 2, p.Page)
	assert.Equal(t, 50, p.PageSize)

	p = &Pagination{Page: 1, PageSize: 200}
	p.Normalize()
	assert.Equal(t, 1, p.Page)
	assert.Equal(t, 100, p.PageSize)
}

func TestPagination_Offset(t *testing.T) {
	p := &Pagination{Page: 1, PageSize: 20}
	assert.Equal(t, 0, p.Offset())

	p = &Pagination{Page: 2, PageSize: 20}
	assert.Equal(t, 20, p.Offset())

	p = &Pagination{Page: 3, PageSize: 10}
	assert.Equal(t, 20, p.Offset())
}

func TestPagination_Limit(t *testing.T) {
	p := &Pagination{Page: 1, PageSize: 20}
	assert.Equal(t, 20, p.Limit())
}

func TestPaginatedResult(t *testing.T) {
	result := &PaginatedResult[TestEntity]{
		Data: []*TestEntity{
			{BaseModel: BaseModel{ID: uuid.New()}, Name: "Entity 1"},
		},
		Total:      1,
		Page:       1,
		PageSize:   20,
		TotalPages: 1,
	}

	assert.Equal(t, 1, len(result.Data))
	assert.Equal(t, int64(1), result.Total)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
	assert.Equal(t, 1, result.TotalPages)
}

func TestWithWhere(t *testing.T) {
	db, _ := gorm.Open(nil, &gorm.Config{})
	opt := WithWhere("name = ?", "test")
	result := opt(db)
	assert.NotNil(t, result)
}

func TestWithOrder(t *testing.T) {
	db, _ := gorm.Open(nil, &gorm.Config{})
	opt := WithOrder("name ASC")
	result := opt(db)
	assert.NotNil(t, result)
}

func TestWithLimit(t *testing.T) {
	db, _ := gorm.Open(nil, &gorm.Config{})
	opt := WithLimit(10)
	result := opt(db)
	assert.NotNil(t, result)
}

func TestWithOffset(t *testing.T) {
	db, _ := gorm.Open(nil, &gorm.Config{})
	opt := WithOffset(20)
	result := opt(db)
	assert.NotNil(t, result)
}

func TestWithPreload(t *testing.T) {
	db, _ := gorm.Open(nil, &gorm.Config{})
	opt := WithPreload("relation1", "relation2")
	result := opt(db)
	assert.NotNil(t, result)
}