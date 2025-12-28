package loader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmc/langchaingo/documentloaders"
	"github.com/tmc/langchaingo/schema"
	"github.com/tmc/langchaingo/textsplitter"
)

// DocumentLoader interface for loading documents
type DocumentLoader interface {
	Load(ctx context.Context) ([]schema.Document, error)
	LoadAndSplit(ctx context.Context, splitter textsplitter.TextSplitter) ([]schema.Document, error)
}

// LoadDocument loads a document based on its file extension
func LoadDocument(ctx context.Context, filePath string) ([]schema.Document, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	var loader DocumentLoader

	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	switch ext {
	case ".txt", ".md":
		// For txt and md, we can use the standard TextLoader
		loader = documentloaders.NewText(file)
	case ".pdf":
		info, err := file.Stat()
		if err != nil {
			return nil, fmt.Errorf("failed to stat file: %w", err)
		}
		loader = documentloaders.NewPDF(file, info.Size())
	default:
		return nil, fmt.Errorf("unsupported file extension: %s", ext)
	}

	docs, err := loader.Load(ctx)
	if err != nil {
		return nil, err
	}

	// Enrich metadata with source file path
	for i := range docs {
		if docs[i].Metadata == nil {
			docs[i].Metadata = make(map[string]any)
		}
		docs[i].Metadata["source"] = filePath
	}

	return docs, nil
}

// SplitDocuments splits documents using RecursiveCharacterTextSplitter
func SplitDocuments(docs []schema.Document, chunkSize, chunkOverlap int) ([]schema.Document, error) {
	splitter := textsplitter.NewRecursiveCharacter()
	splitter.ChunkSize = chunkSize
	splitter.ChunkOverlap = chunkOverlap

	return textsplitter.SplitDocuments(splitter, docs)
}
