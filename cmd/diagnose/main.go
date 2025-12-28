package main

import (
	"context"
	"fmt"
	"log"

	"rag-go/internal/ai"
	"rag-go/internal/config"
	"rag-go/internal/loader"
	"rag-go/internal/store"
)

func main() {
	cfg := config.LoadConfig()
	embedder, err := ai.NewZhipuEmbedding(cfg)
	if err != nil {
		log.Fatalf("Failed to init embedder: %v", err)
	}

	s, err := store.NewChromaStore(embedder, cfg.ChromaURL)
	if err != nil {
		log.Fatalf("Failed to init chroma: %v", err)
	}

	ctx := context.Background()

	// 1. Load sample.md
	docs, err := loader.LoadDocument(ctx, "data/docs/sample.md")
	if err != nil {
		log.Fatalf("Failed to load doc: %v", err)
	}

	chunks, err := loader.SplitDocuments(docs, 500, 50)
	if err != nil {
		log.Fatalf("Failed to split: %v", err)
	}

	err = s.AddDocuments(ctx, chunks)
	if err != nil {
		log.Fatalf("Failed to add doc: %v", err)
	}
	fmt.Printf("Added sample.md (%d chunks).\n", len(chunks))
	fmt.Printf("Chunk[0]: %s\n", chunks[0].PageContent)

	// Debug: Check embedding
	qVec, err := embedder.EmbedQuery(ctx, "RAG")
	if err != nil {
		log.Fatalf("Embed failed: %v", err)
	}
	fmt.Printf("Embedding dimension: %d\n", len(qVec))
	fmt.Printf("First 5 values: %v\n", qVec[:5])

	// 2. Query
	queries := []string{
		"What are the components of RAG?",
		"RAG",
		"Retriever",
		chunks[0].PageContent[:20], // Search with first 20 chars
	}

	for _, q := range queries {
		results, err := s.SimilaritySearch(ctx, q, 3)
		if err != nil {
			log.Printf("Failed to search '%s': %v", q, err)
			continue
		}
		fmt.Printf("Query '%s': Found %d docs\n", q, len(results))
	}
}
