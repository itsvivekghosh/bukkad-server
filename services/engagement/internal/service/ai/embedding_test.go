package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockEmbeddingProvider_New(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	require.NotNil(t, provider)
	assert.Equal(t, 384, provider.Dimension())
}

func TestMockEmbeddingProvider_Embed_Success(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	embedding, err := provider.Embed(ctx, "test text")
	require.NoError(t, err)
	assert.Len(t, embedding, 384)
}

func TestMockEmbeddingProvider_Embed_EmptyText(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	_, err := provider.Embed(ctx, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty text")
}

func TestMockEmbeddingProvider_Embed_Deterministic(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	embedding1, _ := provider.Embed(ctx, "same text")
	embedding2, _ := provider.Embed(ctx, "same text")

	assert.Equal(t, embedding1, embedding2)
}

func TestMockEmbeddingProvider_Embed_DifferentTexts(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	embedding1, _ := provider.Embed(ctx, "text one")
	embedding2, _ := provider.Embed(ctx, "text two")

	assert.NotEqual(t, embedding1, embedding2)
}

func TestMockEmbeddingProvider_EmbedBatch_Success(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	texts := []string{"text one", "text two", "text three"}
	embeddings, err := provider.EmbedBatch(ctx, texts)
	require.NoError(t, err)
	assert.Len(t, embeddings, 3)
	for _, emb := range embeddings {
		assert.Len(t, emb, 384)
	}
}

func TestMockEmbeddingProvider_EmbedBatch_EmptyText(t *testing.T) {
	provider := NewMockEmbeddingProvider(384)
	ctx := context.Background()

	texts := []string{"text one", "", "text three"}
	_, err := provider.EmbedBatch(ctx, texts)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty text")
}

func TestMockEmbeddingProvider_Dimension(t *testing.T) {
	provider := NewMockEmbeddingProvider(512)
	assert.Equal(t, 512, provider.Dimension())
}

func TestOpenAIEmbeddingProvider_New(t *testing.T) {
	provider := NewOpenAIEmbeddingProvider("test-key", "")
	require.NotNil(t, provider)
	assert.Equal(t, 1536, provider.Dimension())
}

func TestOpenAIEmbeddingProvider_NewWithModel(t *testing.T) {
	provider := NewOpenAIEmbeddingProvider("test-key", "text-embedding-3-large")
	require.NotNil(t, provider)
	assert.Equal(t, 3072, provider.Dimension())
}

func TestOpenAIEmbeddingProvider_Embed_MissingAPIKey(t *testing.T) {
	provider := NewOpenAIEmbeddingProvider("", "text-embedding-3-small")
	ctx := context.Background()

	_, err := provider.Embed(ctx, "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "OpenAI API key is required")
}

func TestOpenAIEmbeddingProvider_Embed_EmptyText(t *testing.T) {
	provider := NewOpenAIEmbeddingProvider("test-key", "text-embedding-3-small")
	ctx := context.Background()

	_, err := provider.Embed(ctx, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty text")
}