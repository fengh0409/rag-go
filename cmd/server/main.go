package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"rag-go/internal/ai"
	"rag-go/internal/api"
	"rag-go/internal/config"
	"rag-go/internal/loader"
	"rag-go/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 加载配置
	cfg := config.LoadConfig()
	fmt.Println("Configuration loaded.")

	// 2. 初始化 AI 组件
	llm, err := ai.NewDeepseekLLM(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Deepseek LLM: %v", err)
	}

	embedder, err := ai.NewZhipuEmbedding(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Zhipu Embedding: %v", err)
	}

	// 3. 初始化 Vector Store
	// Switch to ChromaDB
	vectorStore, err := store.NewChromaStore(embedder, cfg.ChromaURL)
	if err != nil {
		log.Fatalf("Failed to initialize Chroma Store: %v", err)
	}
	fmt.Printf("Connected to ChromaDB at %s\n", cfg.ChromaURL)

	// 4. 预加载文档 (可选，为了方便演示)
	ctx := context.Background()
	preloadDocs(ctx, vectorStore)

	// 5. 初始化 HTTP Server
	r := gin.Default()

	// Serve static files
	r.Static("/web", "./web")
	r.GET("/", func(c *gin.Context) {
		c.Redirect(301, "/web/index.html")
	})

	handler := api.NewRAGHandler(vectorStore, llm)
	handler.RegisterRoutes(r)

	port := ":8081"
	fmt.Printf("Server starting on %s...\n", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func preloadDocs(ctx context.Context, s store.VectorStore) {
	files := []string{"data/docs/sample.md", "data/docs/sample.txt"}
	for _, file := range files {
		// Try to resolve path relative to where binary is run
		// Assuming run from project root
		path, _ := filepath.Abs(file)

		docs, err := loader.LoadDocument(ctx, path)
		if err != nil {
			log.Printf("Warning: Could not load preload doc %s: %v", file, err)
			continue
		}

		chunks, err := loader.SplitDocuments(docs, 500, 50)
		if err != nil {
			log.Printf("Warning: Could not split doc %s: %v", file, err)
			continue
		}

		if err := s.AddDocuments(ctx, chunks); err != nil {
			log.Printf("Warning: Could not add doc %s to store: %v", file, err)
		} else {
			fmt.Printf("Preloaded %s (%d chunks)\n", file, len(chunks))
		}
	}
}
