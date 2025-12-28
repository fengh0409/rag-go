package tests

import (
	"context"
	"fmt"
	"os"
	"testing"

	"rag-go/internal/ai"
	"rag-go/internal/config"
	"rag-go/internal/loader"
	"rag-go/internal/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"
)

// TestIntegrationAI runs integration tests for LLM and Embedding.
// It requires a valid .env file or environment variables.
func TestIntegrationAI(t *testing.T) {
	// Skip if no API key is present (optional, but good practice for CI/CD)
	if os.Getenv("DEEPSEEK_API_KEY") == "" && os.Getenv("ZHIPU_API_KEY") == "" {
		// Try loading from .env for local testing
		_ = config.LoadConfig()
		if os.Getenv("DEEPSEEK_API_KEY") == "" {
			t.Skip("Skipping integration test: No API keys found")
		}
	}

	cfg := config.LoadConfig()
	ctx := context.Background()

	t.Run("Deepseek LLM Integration", func(t *testing.T) {
		llm, err := ai.NewDeepseekLLM(cfg)
		require.NoError(t, err)

		prompt := "Say 'Hello Integration Test'"
		completion, err := llms.GenerateFromSinglePrompt(ctx, llm, prompt)
		require.NoError(t, err)
		assert.NotEmpty(t, completion)
		t.Logf("LLM Response: %s", completion)
	})

	t.Run("Zhipu Embedding Integration", func(t *testing.T) {
		embedder, err := ai.NewZhipuEmbedding(cfg)
		require.NoError(t, err)

		texts := []string{"Integration test embedding"}
		vectors, err := embedder.EmbedDocuments(ctx, texts)
		require.NoError(t, err)
		assert.NotEmpty(t, vectors)
		assert.NotEmpty(t, vectors[0])
		t.Logf("Vector Dimension: %d", len(vectors[0]))
	})

	t.Run("Full RAG Flow", func(t *testing.T) {
		// 1. Initialize Components
		llm, err := ai.NewDeepseekLLM(cfg)
		require.NoError(t, err)

		embedder, err := ai.NewZhipuEmbedding(cfg)
		require.NoError(t, err)

		memStore := store.NewMemoryStore(embedder)

		// 2. Load and Split Documents
		// Use absolute path or relative to project root.
		// Since we run test from root, relative path should work.
		// We'll use the sample.md we created earlier.
		docPath := "../data/docs/sample.md"
		// Note: when running 'go test ./...', the CWD is the package dir (rag-go/tests)
		// So we need to go up one level.

		docs, err := loader.LoadDocument(ctx, docPath)
		require.NoError(t, err, "Failed to load document")

		chunks, err := loader.SplitDocuments(docs, 200, 20)
		require.NoError(t, err, "Failed to split documents")
		assert.NotEmpty(t, chunks)
		t.Logf("Split into %d chunks", len(chunks))

		// 3. Store Documents
		err = memStore.AddDocuments(ctx, chunks)
		require.NoError(t, err, "Failed to add documents to store")

		// 4. Retrieve
		query := "What components does RAG have?"
		relevantDocs, err := memStore.SimilaritySearch(ctx, query, 2)
		require.NoError(t, err, "Similarity search failed")
		assert.NotEmpty(t, relevantDocs)
		t.Logf("Retrieved %d relevant docs", len(relevantDocs))
		for i, doc := range relevantDocs {
			t.Logf("Doc %d: %s", i, doc.PageContent)
		}

		// 5. Generate Answer
		// Construct a simple prompt with context
		contextContent := ""
		for _, doc := range relevantDocs {
			contextContent += doc.PageContent + "\n"
		}

		prompt := fmt.Sprintf(`Answer the question based on the context below.
Context:
%s

Question: %s
Answer:`, contextContent, query)

		t.Logf("Prompt: %s", prompt)

		answer, err := llms.GenerateFromSinglePrompt(ctx, llm, prompt)
		require.NoError(t, err, "LLM generation failed")
		assert.NotEmpty(t, answer)
		t.Logf("RAG Answer: %s", answer)

		// Simple validation
		assert.Contains(t, answer, "Retriever")
		assert.Contains(t, answer, "Generator")
	})
}
