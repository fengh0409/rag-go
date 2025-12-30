package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"rag-go/internal/ai"
	"rag-go/internal/api"
	"rag-go/internal/config"
	"rag-go/internal/loader"
	"rag-go/internal/logger"
	"rag-go/internal/store"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger.InitLogger()
	defer logger.Log.Sync()

	// 1. 加载配置
	cfg := config.LoadConfig()
	logger.Log.Info("Configuration loaded")

	// 2. 初始化 AI 组件
	llm, err := ai.NewDeepseekLLM(cfg)
	if err != nil {
		logger.Log.Fatal("Failed to initialize Deepseek LLM", zap.Error(err))
	}

	embedder, err := ai.NewZhipuEmbedding(cfg)
	if err != nil {
		logger.Log.Fatal("Failed to initialize Zhipu Embedding", zap.Error(err))
	}

	// 3. 初始化 Vector Store
	// Switch to ChromaDB
	vectorStore, err := store.NewChromaStore(embedder, cfg.ChromaURL)
	if err != nil {
		logger.Log.Fatal("Failed to initialize Chroma Store", zap.Error(err))
	}
	logger.Log.Info("Connected to ChromaDB", zap.String("url", cfg.ChromaURL))

	// 4. 预加载文档 (可选，为了方便演示)
	ctx := context.Background()
	preloadDocs(ctx, vectorStore)

	// 5. 初始化 HTTP Server
	// Set gin to release mode if not development
	if os.Getenv("APP_ENV") != "development" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Serve static files
	r.Static("/web", "./web")
	r.GET("/", func(c *gin.Context) {
		c.Redirect(301, "/web/index.html")
	})

	handler := api.NewRAGHandler(vectorStore, llm)
	handler.RegisterRoutes(r)

	srv := &http.Server{
		Addr:    cfg.ServerPort,
		Handler: r,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		logger.Log.Info("Server starting", zap.String("port", cfg.ServerPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("listen error", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server with
	// a timeout of 5 seconds.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("Server exiting")
}

func preloadDocs(ctx context.Context, s store.VectorStore) {
	files := []string{"data/docs/sample.md", "data/docs/sample.txt"}
	for _, file := range files {
		path, err := filepath.Abs(file)
		if err != nil {
			logger.Log.Warn("Could not get absolute path for preload doc", zap.String("file", file), zap.Error(err))
			continue
		}

		docs, err := loader.LoadDocument(ctx, path)
		if err != nil {
			logger.Log.Warn("Could not load preload doc", zap.String("file", file), zap.Error(err))
			continue
		}

		chunks, err := loader.SplitDocuments(docs, 500, 50)
		if err != nil {
			logger.Log.Warn("Could not split doc", zap.String("file", file), zap.Error(err))
			continue
		}

		if err := s.AddDocuments(ctx, chunks); err != nil {
			logger.Log.Warn("Could not add doc to store", zap.String("file", file), zap.Error(err))
		} else {
			logger.Log.Info("Preloaded document", zap.String("file", file), zap.Int("chunks", len(chunks)))
		}
	}
}
