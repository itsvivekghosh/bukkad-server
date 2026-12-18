package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryVectorStore_New(t *testing.T) {
	store := NewInMemoryVectorStore(384)
	require.NotNil(t, store)
}

func TestInMemoryVectorStore_Upsert_Success(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0, 0}, Metadata: map[string]interface{}{"text": "hello"}},
		{ID: "vec2", Vector: []float32{0, 1, 0}, Metadata: map[string]interface{}{"text": "world"}},
	}

	err := store.Upsert(ctx, vectors)
	require.NoError(t, err)
}

func TestInMemoryVectorStore_Upsert_DimensionMismatch(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0}, Metadata: map[string]interface{}{}}, // Wrong dimension
	}

	err := store.Upsert(ctx, vectors)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "vector dimension mismatch")
}

func TestInMemoryVectorStore_Query_Success(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0, 0}, Metadata: map[string]interface{}{"category": "A"}},
		{ID: "vec2", Vector: []float32{0, 1, 0}, Metadata: map[string]interface{}{"category": "B"}},
		{ID: "vec3", Vector: []float32{0, 0, 1}, Metadata: map[string]interface{}{"category": "A"}},
	}

	err := store.Upsert(ctx, vectors)
	require.NoError(t, err)

	queryVector := []float32{1, 0, 0}
	results, err := store.Query(ctx, queryVector, 2, nil)
	require.NoError(t, err)
	assert.Len(t, results, 2)
	assert.Equal(t, "vec1", results[0].ID)
	assert.Equal(t, float32(1.0), results[0].Score)
}

func TestInMemoryVectorStore_Query_WithFilter(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0, 0}, Metadata: map[string]interface{}{"category": "A"}},
		{ID: "vec2", Vector: []float32{0, 1, 0}, Metadata: map[string]interface{}{"category": "B"}},
		{ID: "vec3", Vector: []float32{0, 0, 1}, Metadata: map[string]interface{}{"category": "A"}},
	}

	err := store.Upsert(ctx, vectors)
	require.NoError(t, err)

	queryVector := []float32{1, 0, 0}
	results, err := store.Query(ctx, queryVector, 10, map[string]string{"category": "A"})
	require.NoError(t, err)
	assert.Len(t, results, 2)
	for _, r := range results {
		assert.Equal(t, "A", r.Metadata["category"])
	}
}

func TestInMemoryVectorStore_Query_DimensionMismatch(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	queryVector := []float32{1, 0} // Wrong dimension

	_, err := store.Query(ctx, queryVector, 10, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "query vector dimension mismatch")
}

func TestInMemoryVectorStore_Delete_Success(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0, 0}, Metadata: map[string]interface{}{}},
		{ID: "vec2", Vector: []float32{0, 1, 0}, Metadata: map[string]interface{}{}},
	}

	err := store.Upsert(ctx, vectors)
	require.NoError(t, err)

	err = store.Delete(ctx, []string{"vec1"})
	require.NoError(t, err)

	// Verify vec1 is deleted
	results, err := store.Query(ctx, []float32{1, 0, 0}, 10, nil)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "vec2", results[0].ID)
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		a        []float32
		b        []float32
		expected float32
	}{
		{"identical vectors", []float32{1, 0, 0}, []float32{1, 0, 0}, 1.0},
		{"orthogonal vectors", []float32{1, 0, 0}, []float32{0, 1, 0}, 0.0},
		{"opposite vectors", []float32{1, 0, 0}, []float32{-1, 0, 0}, -1.0},
		{"45 degree", []float32{1, 1, 0}, []float32{1, 0, 0}, 0.70710677},
		{"zero vector", []float32{0, 0, 0}, []float32{1, 0, 0}, 0.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := cosineSimilarity(tc.a, tc.b)
			assert.InDelta(t, tc.expected, result, 0.001)
		})
	}
}

func TestCosineSimilarity_DifferentDimensions(t *testing.T) {
	result := cosineSimilarity([]float32{1, 0}, []float32{1, 0, 0})
	assert.Equal(t, float32(0), result)
}

func TestInMemoryVectorStore_EmptyStore(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	results, err := store.Query(ctx, []float32{1, 0, 0}, 10, nil)
	require.NoError(t, err)
	assert.Len(t, results, 0)
}

func TestInMemoryVectorStore_Upsert_UpdateExisting(t *testing.T) {
	store := NewInMemoryVectorStore(3)
	ctx := context.Background()

	// Initial upsert
	vectors := []VectorRecord{
		{ID: "vec1", Vector: []float32{1, 0, 0}, Metadata: map[string]interface{}{"version": 1}},
	}
	err := store.Upsert(ctx, vectors)
	require.NoError(t, err)

	// Update same ID
	vectors = []VectorRecord{
		{ID: "vec1", Vector: []float32{0, 1, 0}, Metadata: map[string]interface{}{"version": 2}},
	}
	err = store.Upsert(ctx, vectors)
	require.NoError(t, err)

	// Query should return updated vector
	results, err := store.Query(ctx, []float32{0, 1, 0}, 1, nil)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "vec1", results[0].ID)
	assert.Equal(t, 2, results[0].Metadata["version"])
}