package loader

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDocument(t *testing.T) {
	ctx := context.Background()
	
	// Create temporary test directory and files
	tmpDir := t.TempDir()
	
	txtPath := filepath.Join(tmpDir, "test.txt")
	err := os.WriteFile(txtPath, []byte("Hello world. This is a text file."), 0644)
	require.NoError(t, err)

	mdPath := filepath.Join(tmpDir, "test.md")
	err = os.WriteFile(mdPath, []byte("# Title\nThis is a markdown file."), 0644)
	require.NoError(t, err)

	t.Run("Load TXT", func(t *testing.T) {
		docs, err := LoadDocument(ctx, txtPath)
		require.NoError(t, err)
		assert.NotEmpty(t, docs)
		assert.Contains(t, docs[0].PageContent, "Hello world")
	})

	t.Run("Load Markdown", func(t *testing.T) {
		docs, err := LoadDocument(ctx, mdPath)
		require.NoError(t, err)
		assert.NotEmpty(t, docs)
		assert.Contains(t, docs[0].PageContent, "# Title")
	})

	t.Run("Unsupported File", func(t *testing.T) {
		unknownPath := filepath.Join(tmpDir, "test.unknown")
		err := os.WriteFile(unknownPath, []byte("content"), 0644)
		require.NoError(t, err)

		_, err = LoadDocument(ctx, unknownPath)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported file extension")
	})
}

func TestSplitDocuments(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	txtPath := filepath.Join(tmpDir, "long_test.txt")
	
	// Create a long text file
	longContent := ""
	for i := 0; i < 100; i++ {
		longContent += "This is a sentence to make the text longer. "
	}
	err := os.WriteFile(txtPath, []byte(longContent), 0644)
	require.NoError(t, err)

	docs, err := LoadDocument(ctx, txtPath)
	require.NoError(t, err)

	chunks, err := SplitDocuments(docs, 100, 20)
	require.NoError(t, err)
	assert.Greater(t, len(chunks), 1)
	
	// Verify chunk size roughly
	for _, chunk := range chunks {
		assert.LessOrEqual(t, len(chunk.PageContent), 100)
	}
}
