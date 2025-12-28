package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/tmc/langchaingo/schema"
)

// MockEmbedder is a mock implementation of embeddings.Embedder
type MockEmbedder struct {
	mock.Mock
}

func (m *MockEmbedder) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	args := m.Called(ctx, texts)
	return args.Get(0).([][]float32), args.Error(1)
}

func (m *MockEmbedder) EmbedQuery(ctx context.Context, text string) ([]float32, error) {
	args := m.Called(ctx, text)
	return args.Get(0).([]float32), args.Error(1)
}

func TestMemoryStore(t *testing.T) {
	ctx := context.Background()
	mockEmbedder := new(MockEmbedder)
	store := NewMemoryStore(mockEmbedder)

	// Mock data
	docs := []schema.Document{
		{PageContent: "apple"},
		{PageContent: "banana"},
		{PageContent: "cherry"},
	}

	// Simplified vectors for testing: 
	// apple: [1, 0, 0], banana: [0, 1, 0], cherry: [0, 0, 1]
	vectors := [][]float32{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}

	mockEmbedder.On("EmbedDocuments", ctx, mock.AnythingOfType("[]string")).Return(vectors, nil)

	// Test AddDocuments
	err := store.AddDocuments(ctx, docs)
	assert.NoError(t, err)

	// Test SimilaritySearch
	// Query "fruit" -> [1, 0, 0] (matches apple perfectly)
	queryVector := []float32{1, 0, 0}
	mockEmbedder.On("EmbedQuery", ctx, "fruit").Return(queryVector, nil)

	results, err := store.SimilaritySearch(ctx, "fruit", 1)
	assert.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "apple", results[0].PageContent)

	// Test Top K
	// Query "mix" -> [0.5, 0.5, 0] (matches apple and banana equally)
	queryVectorMix := []float32{0.707, 0.707, 0}
	mockEmbedder.On("EmbedQuery", ctx, "mix").Return(queryVectorMix, nil)

	resultsMix, err := store.SimilaritySearch(ctx, "mix", 2)
	assert.NoError(t, err)
	assert.Len(t, resultsMix, 2)
	// Should be apple and banana
	contents := []string{resultsMix[0].PageContent, resultsMix[1].PageContent}
	assert.Contains(t, contents, "apple")
	assert.Contains(t, contents, "banana")
}
