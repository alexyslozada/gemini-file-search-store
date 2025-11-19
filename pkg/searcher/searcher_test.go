package searcher

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestFindMarkdownFiles(t *testing.T) {
	// Create temporary directory with test files
	tmpDir := t.TempDir()

	// Create test files
	testFiles := map[string]bool{
		"test1.md":        true,
		"test2.MD":        true,
		"test.txt":        false,
		"README.md":       true,
		"subdir/test3.md": true,
		"subdir/test.go":  false,
	}

	for file, shouldFind := range testFiles {
		path := filepath.Join(tmpDir, file)
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("Failed to create dir: %v", err)
		}
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
		_ = shouldFind // Used for validation below
	}

	// Create searcher instance
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError, // Quiet for tests
	}))
	searcher := &MarkdownFileSearcher{
		logger: logger,
	}

	// Test findMarkdownFiles
	files, err := searcher.findMarkdownFiles(tmpDir)
	if err != nil {
		t.Fatalf("findMarkdownFiles() error = %v", err)
	}

	// Count expected markdown files
	expectedCount := 0
	for _, shouldFind := range testFiles {
		if shouldFind {
			expectedCount++
		}
	}

	if len(files) != expectedCount {
		t.Errorf("findMarkdownFiles() found %d files, want %d", len(files), expectedCount)
	}

	// Verify all found files are markdown
	for _, file := range files {
		ext := filepath.Ext(file)
		if ext != ".md" && ext != ".MD" {
			t.Errorf("findMarkdownFiles() returned non-markdown file: %s", file)
		}
	}
}

func TestFindMarkdownFiles_EmptyDir(t *testing.T) {
	tmpDir := t.TempDir()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	searcher := &MarkdownFileSearcher{
		logger: logger,
	}

	files, err := searcher.findMarkdownFiles(tmpDir)
	if err != nil {
		t.Fatalf("findMarkdownFiles() error = %v", err)
	}

	if len(files) != 0 {
		t.Errorf("findMarkdownFiles() found %d files in empty dir, want 0", len(files))
	}
}

func TestFindMarkdownFiles_InvalidPath(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	searcher := &MarkdownFileSearcher{
		logger: logger,
	}

	_, err := searcher.findMarkdownFiles("/nonexistent/path/that/does/not/exist")
	if err == nil {
		t.Error("findMarkdownFiles() expected error for invalid path, got nil")
	}
}

func TestGetStoreName(t *testing.T) {
	searcher := &MarkdownFileSearcher{
		storeName: "test-store-123",
	}

	got := searcher.GetStoreName()
	if got != "test-store-123" {
		t.Errorf("GetStoreName() = %v, want %v", got, "test-store-123")
	}
}

func TestNew_InvalidAPIKey(t *testing.T) {
	ctx := context.Background()
	logger := slog.Default()

	// Note: The genai SDK doesn't validate the API key at construction time,
	// it only fails when you try to use it. So we just test that New() doesn't panic
	// with an empty API key.
	_, err := New(ctx, "", logger)
	// The SDK may or may not return an error depending on the version,
	// but it should not panic
	if err != nil {
		t.Logf("New() with empty API key returned error (expected): %v", err)
	}
}

func TestNew_WithLogger(t *testing.T) {
	// This test just verifies that New doesn't panic with a valid logger
	// We can't actually create a client without a valid API key
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	// Should handle nil logger gracefully (uses default)
	ctx := context.Background()
	_, err := New(ctx, "fake-key", nil)
	// We expect an error because the API key is fake, but it shouldn't panic
	if err == nil {
		t.Log("New() with nil logger didn't panic (expected)")
	}

	// Should work with provided logger
	_, err = New(ctx, "fake-key", logger)
	if err == nil {
		t.Log("New() with logger didn't panic (expected)")
	}
}

// Benchmark for findMarkdownFiles
func BenchmarkFindMarkdownFiles(b *testing.B) {
	tmpDir := b.TempDir()

	// Create 100 markdown files
	for i := 0; i < 100; i++ {
		filename := filepath.Join(tmpDir, "test"+string(rune(i))+".md")
		if err := os.WriteFile(filename, []byte("test"), 0644); err != nil {
			b.Fatalf("Failed to create file: %v", err)
		}
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	searcher := &MarkdownFileSearcher{
		logger: logger,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := searcher.findMarkdownFiles(tmpDir)
		if err != nil {
			b.Fatalf("findMarkdownFiles() error = %v", err)
		}
	}
}
