package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"rag-go/internal/loader"
	"rag-go/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/tmc/langchaingo/llms"
)

type RAGHandler struct {
	store store.VectorStore
	llm   llms.Model
}

func NewRAGHandler(store store.VectorStore, llm llms.Model) *RAGHandler {
	return &RAGHandler{
		store: store,
		llm:   llm,
	}
}

func (h *RAGHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.POST("/chat", h.Chat)
		api.POST("/upload", h.Upload)
	}
}

func (h *RAGHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	// Validate file extension
	ext := filepath.Ext(file.Filename)
	if ext != ".md" && ext != ".txt" && ext != ".pdf" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only .md, .txt, and .pdf files are supported"})
		return
	}

	// Create a temporary file to store the upload
	// In a real app, you might want to store this in a dedicated directory or S3
	tempDir := "data/uploads"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	dst := filepath.Join(tempDir, file.Filename)
	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Process the file
	ctx := c.Request.Context()
	docs, err := loader.LoadDocument(ctx, dst)
	if err != nil {
		fmt.Printf("Error loading document %s: %v\n", dst, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to load document: %v", err)})
		return
	}

	fmt.Printf("Loaded document %s, got %d documents/pages\n", dst, len(docs))
	if len(docs) > 0 {
		fmt.Printf("First doc content length: %d\n", len(docs[0].PageContent))
		if len(docs[0].PageContent) > 100 {
			fmt.Printf("First 100 chars: %s\n", docs[0].PageContent[:100])
		} else {
			fmt.Printf("Content: %s\n", docs[0].PageContent)
		}
	}

	// Split documents
	chunks, err := loader.SplitDocuments(docs, 500, 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to split document: %v", err)})
		return
	}
	fmt.Printf("Split into %d chunks\n", len(chunks))

	// Add to store
	if err := h.store.AddDocuments(ctx, chunks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to add to store: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "File uploaded and processed successfully",
		"filename": file.Filename,
		"chunks":   len(chunks),
	})
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Query   string        `json:"query" binding:"required"`
	History []ChatMessage `json:"history"`
}

type ChatResponse struct {
	Answer  string   `json:"answer"`
	Sources []string `json:"sources,omitempty"`
}

func (h *RAGHandler) Chat(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()

	// 1. Retrieve relevant documents
	relevantDocs, err := h.store.SimilaritySearch(ctx, req.Query, 3)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to search documents: %v", err)})
		return
	}
	fmt.Printf("Retrieved %d documents for query: %s\n", len(relevantDocs), req.Query)
	for i, doc := range relevantDocs {
		fmt.Printf("Doc %d: %s\n", i, doc.PageContent)
	}

	// 2. Build context
	contextContent := ""
	sourceMap := make(map[string]bool)
	var uniqueSources []string

	for _, doc := range relevantDocs {
		contextContent += doc.PageContent + "\n"
		if src, ok := doc.Metadata["source"].(string); ok {
			baseName := filepath.Base(src)
			if !sourceMap[baseName] {
				sourceMap[baseName] = true
				uniqueSources = append(uniqueSources, baseName)
			}
		}
	}

	// 3. Generate answer
	historyStr := ""
	for _, msg := range req.History {
		historyStr += fmt.Sprintf("%s: %s\n", msg.Role, msg.Content)
	}

	uploadedFiles, err := getUploadedFiles()
	if err != nil {
		fmt.Printf("Error getting uploaded files: %v\n", err)
	}

	prompt := fmt.Sprintf(`你是一个有用的助手。请使用以下检索到的上下文来回答问题。
如果上下文中不包含答案，请使用你自己的知识回答，但必须以“注意：在提供的文档中未找到相关信息，以下是基于通用知识的回答：”作为开头。

当前已上传的文件列表：
%s

上下文：
%s

历史记录：
%s

问题： %s
回答：`, uploadedFiles, contextContent, historyStr, req.Query)

	answer, err := llms.GenerateFromSinglePrompt(ctx, h.llm, prompt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to generate answer: %v", err)})
		return
	}

	// Append sources to the answer
	if len(uniqueSources) > 0 {
		answer += "\n\n引用文档："
		for _, src := range uniqueSources {
			answer += "\n- " + src
		}
	}

	c.JSON(http.StatusOK, ChatResponse{
		Answer:  answer,
		Sources: nil, // Sources are now appended to the answer
	})
}

func getUploadedFiles() (string, error) {
	tempDir := "data/uploads"
	files, err := os.ReadDir(tempDir)
	if err != nil {
		if os.IsNotExist(err) {
			return "暂无上传文件", nil
		}
		return "", err
	}

	if len(files) == 0 {
		return "暂无上传文件", nil
	}

	var fileList string
	for _, file := range files {
		if !file.IsDir() {
			fileList += "- " + file.Name() + "\n"
		}
	}
	return fileList, nil
}
