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

	switch ext {
	case ".txt", ".md":
		// For txt and md, we can use the standard TextLoader
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to open file: %w", err)
		}
		// Note: TextLoader doesn't close the file, so we need to ensure it's handled if needed,
		// but langchaingo's TextLoader reads it all in Load().
		// However, standard usage is passing io.Reader.
		// Let's use documentloaders.NewText for simplicity.
		loader = documentloaders.NewText(file)
	case ".pdf":
		// TODO: Implement PDF loader
		return loadPDF(ctx, filePath)
	default:
		return nil, fmt.Errorf("unsupported file extension: %s", ext)
	}

	return loader.Load(ctx)
}

// SplitDocuments splits documents using RecursiveCharacterTextSplitter
func SplitDocuments(docs []schema.Document, chunkSize, chunkOverlap int) ([]schema.Document, error) {
	splitter := textsplitter.NewRecursiveCharacter()
	splitter.ChunkSize = chunkSize
	splitter.ChunkOverlap = chunkOverlap

	return textsplitter.SplitDocuments(splitter, docs)
}
