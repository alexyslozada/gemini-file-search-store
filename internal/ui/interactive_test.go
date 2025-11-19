package ui

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"google.golang.org/genai"
)

// MockSearcher is a mock implementation of the Searcher interface for testing
type MockSearcher struct {
	QueryFunc                       func(ctx context.Context, query string) (string, error)
	ListDocumentsFunc               func(ctx context.Context) ([]genai.Document, error)
	ClearAllDocumentsFunc           func(ctx context.Context) error
	DeleteDocumentByDisplayNameFunc func(ctx context.Context, displayName string) error
	GetStoreNameFunc                func() string
}

func (m *MockSearcher) Query(ctx context.Context, query string) (string, error) {
	if m.QueryFunc != nil {
		return m.QueryFunc(ctx, query)
	}
	return "mock response", nil
}

func (m *MockSearcher) ListDocuments(ctx context.Context) ([]genai.Document, error) {
	if m.ListDocumentsFunc != nil {
		return m.ListDocumentsFunc(ctx)
	}
	return []genai.Document{}, nil
}

func (m *MockSearcher) ClearAllDocuments(ctx context.Context) error {
	if m.ClearAllDocumentsFunc != nil {
		return m.ClearAllDocumentsFunc(ctx)
	}
	return nil
}

func (m *MockSearcher) DeleteDocumentByDisplayName(ctx context.Context, displayName string) error {
	if m.DeleteDocumentByDisplayNameFunc != nil {
		return m.DeleteDocumentByDisplayNameFunc(ctx, displayName)
	}
	return nil
}

func (m *MockSearcher) GetStoreName() string {
	if m.GetStoreNameFunc != nil {
		return m.GetStoreNameFunc()
	}
	return "mock-store"
}

func TestNewInteractive(t *testing.T) {
	mock := &MockSearcher{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	interactive := NewInteractive(mock, logger)
	if interactive == nil {
		t.Fatal("NewInteractive() returned nil")
	}

	if interactive.searcher != mock {
		t.Error("NewInteractive() didn't set searcher correctly")
	}

	if interactive.logger != logger {
		t.Error("NewInteractive() didn't set logger correctly")
	}

	// Test with nil logger (should use default)
	interactive = NewInteractive(mock, nil)
	if interactive.logger == nil {
		t.Error("NewInteractive() with nil logger should set default logger")
	}
}

func TestHandleCommand_Exit(t *testing.T) {
	mock := &MockSearcher{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	interactive := NewInteractive(mock, logger)
	ctx := context.Background()

	tests := []struct {
		input string
		lower string
	}{
		{"salir", "salir"},
		{"exit", "exit"},
		{"quit", "quit"},
		{"SALIR", "salir"},
		{"EXIT", "exit"},
		{"QUIT", "quit"},
	}
	for _, tc := range tests {
		handled, shouldExit := interactive.handleCommand(ctx, tc.input, tc.lower)
		if !handled {
			t.Errorf("handleCommand(%q) handled = false, want true", tc.input)
		}
		if !shouldExit {
			t.Errorf("handleCommand(%q) shouldExit = false, want true", tc.input)
		}
	}
}

func TestHandleCommand_Help(t *testing.T) {
	mock := &MockSearcher{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	interactive := NewInteractive(mock, logger)
	ctx := context.Background()

	tests := []struct {
		input string
		lower string
	}{
		{"ayuda", "ayuda"},
		{"help", "help"},
		{"AYUDA", "ayuda"},
		{"HELP", "help"},
	}
	for _, tc := range tests {
		handled, shouldExit := interactive.handleCommand(ctx, tc.input, tc.lower)
		if !handled {
			t.Errorf("handleCommand(%q) handled = false, want true", tc.input)
		}
		if shouldExit {
			t.Errorf("handleCommand(%q) shouldExit = true, want false", tc.input)
		}
	}
}

func TestHandleCommand_List(t *testing.T) {
	mock := &MockSearcher{
		ListDocumentsFunc: func(ctx context.Context) ([]genai.Document, error) {
			return []genai.Document{}, nil
		},
		GetStoreNameFunc: func() string {
			return "test-store"
		},
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	interactive := NewInteractive(mock, logger)
	ctx := context.Background()

	tests := []struct {
		input string
		lower string
	}{
		{"listar", "listar"},
		{"list", "list"},
		{"LISTAR", "listar"},
		{"LIST", "list"},
	}
	for _, tc := range tests {
		handled, shouldExit := interactive.handleCommand(ctx, tc.input, tc.lower)
		if !handled {
			t.Errorf("handleCommand(%q) handled = false, want true", tc.input)
		}
		if shouldExit {
			t.Errorf("handleCommand(%q) shouldExit = true, want false", tc.input)
		}
	}
}

func TestHandleCommand_NonCommand(t *testing.T) {
	mock := &MockSearcher{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))

	interactive := NewInteractive(mock, logger)
	ctx := context.Background()

	tests := []string{"regular query", "what is this?", "random text"}
	for _, cmd := range tests {
		handled, shouldExit := interactive.handleCommand(ctx, cmd, cmd)
		if handled {
			t.Errorf("handleCommand(%q) handled = true, want false", cmd)
		}
		if shouldExit {
			t.Errorf("handleCommand(%q) shouldExit = true, want false", cmd)
		}
	}
}

func TestPrintStats(t *testing.T) {
	// This just tests that PrintStats doesn't panic
	PrintStats("test-store-123")
}
