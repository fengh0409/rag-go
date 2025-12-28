package store

import (
	"context"

	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/vectorstores/chroma"
)

type ChromaStore struct {
	store chroma.Store
}

func NewChromaStore(embedder embeddings.Embedder, url string) (*ChromaStore, error) {
	store, err := chroma.New(
		chroma.WithChromaURL(url),
		chroma.WithEmbedder(embedder),
		chroma.WithNameSpace("rag-go"), // Default collection name
	)
	if err != nil {
		return nil, err
	}
	return &ChromaStore{store: store}, nil
}

func (s *ChromaStore) AddDocuments(ctx context.Context, docs []schema.Document) error {
	_, err := s.store.AddDocuments(ctx, docs)
	return err
}

func (s *ChromaStore) SimilaritySearch(ctx context.Context, query string, k int) ([]schema.Document, error) {
	return s.store.SimilaritySearch(ctx, query, k)
}
