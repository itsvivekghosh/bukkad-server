package pagination

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPaginator_Defaults(t *testing.T) {
	p := NewPaginator(0, 0)
	assert.Equal(t, 1, p.Page)
	assert.Equal(t, DefaultPageSize, p.PageSize)
	assert.Equal(t, 0, p.Offset)
	assert.Equal(t, "created_at", p.SortBy)
	assert.Equal(t, "desc", p.SortOrder)
}

func TestNewPaginator_CustomValues(t *testing.T) {
	p := NewPaginator(3, 50)
	assert.Equal(t, 3, p.Page)
	assert.Equal(t, 50, p.PageSize)
	assert.Equal(t, 100, p.Offset)
}

func TestNewPaginator_MaxPageSize(t *testing.T) {
	p := NewPaginator(1, 1000)
	assert.Equal(t, MaxPageSize, p.PageSize)
}

func TestNewPaginator_NegativePage(t *testing.T) {
	p := NewPaginator(-5, 10)
	assert.Equal(t, 1, p.Page)
}

func TestPaginator_WithTotal(t *testing.T) {
	p := NewPaginator(1, 20).WithTotal(100)
	assert.Equal(t, int64(100), p.TotalItems)
	assert.Equal(t, 5, p.TotalPages)
}

func TestPaginator_WithTotal_Exact(t *testing.T) {
	p := NewPaginator(1, 25).WithTotal(100)
	assert.Equal(t, int64(100), p.TotalItems)
	assert.Equal(t, 4, p.TotalPages)
}

func TestPaginator_HasNextPrev(t *testing.T) {
	p := NewPaginator(1, 20).WithTotal(100)
	assert.True(t, p.HasNext())
	assert.False(t, p.HasPrev())

	p2 := NewPaginator(5, 20).WithTotal(100)
	assert.False(t, p2.HasNext())
	assert.True(t, p2.HasPrev())

	p3 := NewPaginator(2, 20).WithTotal(40)
	assert.False(t, p3.HasNext())
	assert.True(t, p3.HasPrev())
}

func TestIsValidSortOrder(t *testing.T) {
	assert.True(t, IsValidSortOrder("asc"))
	assert.True(t, IsValidSortOrder("desc"))
	assert.False(t, IsValidSortOrder("invalid"))
	assert.False(t, IsValidSortOrder(""))
}

func TestValidateSortOrder(t *testing.T) {
	assert.Equal(t, "asc", ValidateSortOrder("asc"))
	assert.Equal(t, "desc", ValidateSortOrder("desc"))
	assert.Equal(t, "desc", ValidateSortOrder("invalid"))
	assert.Equal(t, "desc", ValidateSortOrder(""))
}

func TestPaginator_WithSort(t *testing.T) {
	p := NewPaginator(1, 20).WithSort("email", "asc")
	assert.Equal(t, "email", p.SortBy)
	assert.Equal(t, "asc", p.SortOrder)
}

func TestPaginator_PageBoundary(t *testing.T) {
	// Last page with partial results
	p := NewPaginator(5, 20).WithTotal(97)
	assert.Equal(t, 5, p.TotalPages)
	assert.False(t, p.HasNext())

	// First page
	p2 := NewPaginator(1, 20).WithTotal(97)
	assert.True(t, p2.HasNext())
	assert.False(t, p2.HasPrev())
}
