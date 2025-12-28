package store

import (
	"context"

	"github.com/tmc/langchaingo/schema"
)

// VectorStore is the interface for vector storage.
type VectorStore interface {
	AddDocuments(ctx context.Context, docs []schema.Document) error
	SimilaritySearch(ctx context.Context, query string, k int) ([]schema.Document, error)
}
