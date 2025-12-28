package loader

import (
	"bytes"
	"context"
	"fmt"

	"github.com/ledongthuc/pdf"
	"github.com/tmc/langchaingo/schema"
)

// loadPDF reads a PDF file and converts it into a schema.Document
func loadPDF(ctx context.Context, filePath string) ([]schema.Document, error) {
	content, err := readPDF(filePath)
	if err != nil {
		return nil, err
	}

	return []schema.Document{
		{
			PageContent: content,
			Metadata: map[string]any{
				"source": filePath,
				"type":   "pdf",
			},
		},
	}, nil
}

// readPDF extracts text from a PDF file
func readPDF(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open pdf: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	b, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("failed to get plain text from pdf: %w", err)
	}
	
	// Read from the reader provided by GetPlainText
	_, err = buf.ReadFrom(b)
	if err != nil {
		return "", fmt.Errorf("failed to read text buffer: %w", err)
	}

	return buf.String(), nil
}
