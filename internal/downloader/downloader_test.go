package downloader

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/drummonds/goNote/internal/ratelimit"
	"github.com/drummonds/goNote/internal/state"
	"github.com/drummonds/goNote/pkg/models"
	"github.com/drummonds/goNote/test/mocks"
)

type testLogger struct {
	messages []string
}

func (l *testLogger) Info(msg string, args ...interface{}) {
	l.messages = append(l.messages, msg)
}

func (l *testLogger) Warn(msg string, args ...interface{}) {
	l.messages = append(l.messages, msg)
}

func (l *testLogger) Error(msg string, args ...interface{}) {
	l.messages = append(l.messages, msg)
}

func (l *testLogger) Debug(msg string, args ...interface{}) {
	l.messages = append(l.messages, msg)
}

func TestDownloader_Run(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt", "yaml"},
		IncludeResources: false,
		EnableResume:    true,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	// Run downloader
	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify API calls were made
	if mockClient.ListNotebooksCalls != 1 {
		t.Errorf("Expected 1 ListNotebooks call, got %d", mockClient.ListNotebooksCalls)
	}

	// Should have called ListNotes for each notebook
	if len(mockClient.ListNotesCalls) != 2 {
		t.Errorf("Expected ListNotes calls for 2 notebooks, got %d", len(mockClient.ListNotesCalls))
	}

	// Verify state was updated
	downloadState := stateMgr.GetState()
	if downloadState.TotalNotesDownloaded == 0 {
		t.Error("Expected some notes to be downloaded")
	}

	// Verify files were created
	files, err := filepath.Glob(filepath.Join(tmpDir, "*", "*", "*.txt"))
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
	}

	if len(files) == 0 {
		t.Error("Expected txt files to be created")
	}
}

func TestDownloader_Resume(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt"},
		IncludeResources: false,
		EnableResume:    true,
	}

	// Mark one notebook as already completed
	downloadState := stateMgr.GetState()
	downloadState.CompletedNotebooks["notebook-1"] = models.NotebookProgress{
		NotebookGUID: "notebook-1",
		NotebookName: "Work Notes",
		DownloadedNotes: []string{"note-1", "note-2"},
		Completed: true,
	}
	stateMgr.Save(downloadState)

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	// Run downloader
	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify that notebook-1 was skipped
	if mockClient.ListNotesCalls["notebook-1"] > 0 {
		t.Error("notebook-1 should have been skipped as it was already completed")
	}

	// Verify that notebook-2 was processed
	if mockClient.ListNotesCalls["notebook-2"] == 0 {
		t.Error("notebook-2 should have been processed")
	}
}

func TestDownloader_FilterNotebooks(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt"},
		NotebookFilter:  []string{"Personal"}, // Only download Personal notebook
		IncludeResources: false,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify only Personal notebook was processed
	if mockClient.ListNotesCalls["notebook-1"] > 0 {
		t.Error("Work Notes notebook should have been filtered out")
	}

	if mockClient.ListNotesCalls["notebook-2"] == 0 {
		t.Error("Personal notebook should have been processed")
	}
}

func TestDownloader_DateFilter(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	// Filter to only notes from last 20 days
	dateFrom := time.Now().Add(-20 * 24 * time.Hour)

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt"},
		DateFrom:        &dateFrom,
		IncludeResources: false,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify that old notes were skipped
	downloadState := stateMgr.GetState()

	// Should have skipped some notes (those older than 20 days)
	if downloadState.TotalNotesSkipped == 0 {
		t.Error("Expected some notes to be skipped due to date filter")
	}
}

func TestDownloader_SaveFormats(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt", "yaml", "enex"},
		IncludeResources: false,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Check that all formats were created
	txtFiles, _ := filepath.Glob(filepath.Join(tmpDir, "*", "*", "*.txt"))
	yamlFiles, _ := filepath.Glob(filepath.Join(tmpDir, "*", "*", "*.yaml"))
	enexFiles, _ := filepath.Glob(filepath.Join(tmpDir, "*", "*", "*.enex"))

	if len(txtFiles) == 0 {
		t.Error("Expected txt files to be created")
	}

	if len(yamlFiles) == 0 {
		t.Error("Expected yaml files to be created")
	}

	if len(enexFiles) == 0 {
		t.Error("Expected enex files to be created")
	}
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal filename", "normal filename"},
		{"file/with/slashes", "file_with_slashes"},
		{"file<with>invalid:chars", "file_with_invalid_chars"},
		{"file|with*wildcards?", "file_with_wildcards_"},
		{"   spaces at ends   ", "spaces at ends"},
		{"", "unnamed"},
		{"dots...", "dots"},
	}

	for _, tt := range tests {
		result := sanitizeFilename(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeFilename(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestEnmlToPlainText(t *testing.T) {
	d := &Downloader{}

	enml := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-note SYSTEM "http://xml.evernote.com/pub/enml2.dtd">
<en-note>
<div>This is a test note.</div>
<div>With multiple lines.</div>
<ul>
<li>Item 1</li>
<li>Item 2</li>
</ul>
<div>Special chars: &lt; &gt; &amp; &quot; &#39;</div>
</en-note>`

	result := d.enmlToPlainText(enml)

	// Should not contain XML tags
	if contains(result, "<div>") || contains(result, "</div>") {
		t.Error("Result should not contain HTML tags")
	}

	// Should contain the text content
	if !contains(result, "This is a test note") {
		t.Error("Result should contain text content")
	}

	// Should have decoded HTML entities
	if !contains(result, "<") || !contains(result, ">") || !contains(result, "&") {
		t.Error("Result should contain decoded HTML entities")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestDownloader_ContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt"},
		IncludeResources: false,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	// Create cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately
	cancel()

	// Run should handle cancellation gracefully
	err := downloader.Run(ctx)
	if err == nil {
		t.Error("Expected error when context is cancelled")
	}
}

func TestDownloader_IncludeResources(t *testing.T) {
	tmpDir := t.TempDir()
	mockClient := mocks.NewMockEvernoteClient()
	stateMgr := state.NewMemoryStateManager()
	limiter := ratelimit.NewNoOpLimiter()
	logger := &testLogger{}

	config := &models.Config{
		OutputDirectory: tmpDir,
		ExportFormats:   []string{"txt"},
		IncludeResources: true,
	}

	downloader := New(mockClient, stateMgr, limiter, config, logger)

	ctx := context.Background()
	if err := downloader.Run(ctx); err != nil {
		t.Fatalf("Run failed: %v", err)
	}

	// Verify resources were downloaded
	resourceFiles, err := filepath.Glob(filepath.Join(tmpDir, "*", "*", "resources", "*"))
	if err != nil {
		t.Fatalf("Failed to glob resource files: %v", err)
	}

	if len(resourceFiles) == 0 {
		t.Error("Expected resource files to be downloaded")
	}

	// Verify resource data calls were made
	if len(mockClient.GetResourceDataCalls) == 0 {
		t.Error("Expected GetResourceData to be called")
	}
}

func TestDefaultLogger(t *testing.T) {
	logger := &DefaultLogger{}

	// These should not panic
	logger.Info("test %s", "info")
	logger.Warn("test %s", "warn")
	logger.Error("test %s", "error")
	logger.Debug("test %s", "debug")
}
