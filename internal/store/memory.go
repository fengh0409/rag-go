package store

import (
	"context"
	"fmt"
	"math"
	"sort"
	"sync"

	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/schema"
)

// MemoryStore is a simple in-memory vector store.
type MemoryStore struct {
	mu       sync.RWMutex
	embedder embeddings.Embedder
	vectors  [][]float32
	docs     []schema.Document
}

// NewMemoryStore creates a new MemoryStore.
func NewMemoryStore(embedder embeddings.Embedder) *MemoryStore {
	return &MemoryStore{
		embedder: embedder,
		vectors:  make([][]float32, 0),
		docs:     make([]schema.Document, 0),
	}
}

// AddDocuments adds documents to the store.
func (s *MemoryStore) AddDocuments(ctx context.Context, docs []schema.Document) error {
	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.PageContent
	}

	vectors, err := s.embedder.EmbedDocuments(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to embed documents: %w", err)
	}

	if len(vectors) != len(docs) {
		return fmt.Errorf("number of vectors (%d) does not match number of documents (%d)", len(vectors), len(docs))
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.vectors = append(s.vectors, vectors...)
	s.docs = append(s.docs, docs...)

	return nil
}

// SimilaritySearch searches for documents similar to the query.
func (s *MemoryStore) SimilaritySearch(ctx context.Context, query string, k int) ([]schema.Document, error) {
	queryVector, err := s.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	type match struct {
		index int
		score float32
	}

	matches := make([]match, 0, len(s.vectors))
	for i, vector := range s.vectors {
		score := cosineSimilarity(queryVector, vector)
		matches = append(matches, match{index: i, score: score})
	}

	// Sort by score descending
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].score > matches[j].score
	})

	// Return top k results
	if k > len(matches) {
		k = len(matches)
	}

	results := make([]schema.Document, k)
	for i := 0; i < k; i++ {
		results[i] = s.docs[matches[i].index]
		// Optionally attach score to metadata if needed
		// results[i].Metadata["score"] = matches[i].score
	}

	return results, nil
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float32
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}
