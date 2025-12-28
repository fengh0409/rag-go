package ai

import (
	"fmt"

	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"rag-go/internal/config"
)

// NewDeepseekLLM creates a new LLM client using Deepseek API (via OpenAI compatible interface)
func NewDeepseekLLM(cfg *config.Config) (llms.Model, error) {
	if cfg.DeepseekAPIKey == "" {
		return nil, fmt.Errorf("deepseek api key is empty")
	}

	llm, err := openai.New(
		openai.WithBaseURL("https://api.deepseek.com"),
		openai.WithToken(cfg.DeepseekAPIKey),
		openai.WithModel(cfg.DeepseekModel),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create deepseek llm: %w", err)
	}
	return llm, nil
}

// NewZhipuEmbedding creates a new Embedding client using Zhipu API (via OpenAI compatible interface)
func NewZhipuEmbedding(cfg *config.Config) (*embeddings.EmbedderImpl, error) {
	if cfg.ZhipuAPIKey == "" {
		return nil, fmt.Errorf("zhipu api key is empty")
	}

	// Create an OpenAI client pointing to Zhipu's API
	// Note: We use this client specifically for embeddings
	llm, err := openai.New(
		openai.WithBaseURL("https://open.bigmodel.cn/api/paas/v4"),
		openai.WithToken(cfg.ZhipuAPIKey),
		openai.WithEmbeddingModel(cfg.ZhipuEmbeddingModel),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create zhipu client: %w", err)
	}

	return embeddings.NewEmbedder(llm)
}
