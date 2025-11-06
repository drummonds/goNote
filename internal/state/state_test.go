package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/drummonds/goNote/pkg/models"
)

func TestFileStateManager_LoadSave(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "state.json")

	mgr := NewFileStateManager(stateFile)

	// Create test state
	state := &models.DownloadState{
		LastUpdateTime:     time.Now(),
		TotalNotesDownloaded: 42,
		TotalNotesFailed:    3,
		CompletedNotebooks: map[string]models.NotebookProgress{
			"notebook-1": {
				NotebookGUID: "notebook-1",
				NotebookName: "Test Notebook",
				DownloadedNotes: []string{"note-1", "note-2"},
				FailedNotes: []string{"note-3"},
				Completed: true,
				StartedAt: time.Now(),
			},
		},
	}

	// Save state
	if err := mgr.Save(state); err != nil {
		t.Fatalf("Failed to save state: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		t.Fatal("State file was not created")
	}

	// Create new manager and load state
	mgr2 := NewFileStateManager(stateFile)
	loadedState, err := mgr2.Load()
	if err != nil {
		t.Fatalf("Failed to load state: %v", err)
	}

	// Verify loaded state matches saved state
	if loadedState.TotalNotesDownloaded != 42 {
		t.Errorf("Expected TotalNotesDownloaded=42, got %d", loadedState.TotalNotesDownloaded)
	}

	if loadedState.TotalNotesFailed != 3 {
		t.Errorf("Expected TotalNotesFailed=3, got %d", loadedState.TotalNotesFailed)
	}

	if len(loadedState.CompletedNotebooks) != 1 {
		t.Errorf("Expected 1 completed notebook, got %d", len(loadedState.CompletedNotebooks))
	}

	progress := loadedState.CompletedNotebooks["notebook-1"]
	if progress.NotebookName != "Test Notebook" {
		t.Errorf("Expected NotebookName='Test Notebook', got '%s'", progress.NotebookName)
	}

	if len(progress.DownloadedNotes) != 2 {
		t.Errorf("Expected 2 downloaded notes, got %d", len(progress.DownloadedNotes))
	}
}

func TestFileStateManager_LoadNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "nonexistent.json")

	mgr := NewFileStateManager(stateFile)

	// Load should return fresh state, not error
	state, err := mgr.Load()
	if err != nil {
		t.Fatalf("Load should not error on non-existent file: %v", err)
	}

	if state == nil {
		t.Fatal("State should not be nil")
	}

	if state.CompletedNotebooks == nil {
		t.Error("CompletedNotebooks map should be initialized")
	}
}

func TestFileStateManager_MarkNoteDownloaded(t *testing.T) {
	mgr := NewMemoryStateManager()

	// Initialize current notebook
	state := mgr.GetState()
	state.CurrentNotebook = &models.NotebookProgress{
		NotebookGUID: "notebook-1",
		NotebookName: "Test",
		DownloadedNotes: []string{},
	}
	mgr.Save(state)

	// Mark note as downloaded
	if err := mgr.MarkNoteDownloaded("notebook-1", "note-1"); err != nil {
		t.Fatalf("MarkNoteDownloaded failed: %v", err)
	}

	// Verify state was updated
	state = mgr.GetState()
	if state.TotalNotesDownloaded != 1 {
		t.Errorf("Expected TotalNotesDownloaded=1, got %d", state.TotalNotesDownloaded)
	}

	if len(state.CurrentNotebook.DownloadedNotes) != 1 {
		t.Errorf("Expected 1 downloaded note, got %d", len(state.CurrentNotebook.DownloadedNotes))
	}

	if state.CurrentNotebook.DownloadedNotes[0] != "note-1" {
		t.Errorf("Expected note-1, got %s", state.CurrentNotebook.DownloadedNotes[0])
	}

	if state.CurrentNotebook.LastNoteGUID != "note-1" {
		t.Errorf("Expected LastNoteGUID=note-1, got %s", state.CurrentNotebook.LastNoteGUID)
	}
}

func TestFileStateManager_MarkNoteFailed(t *testing.T) {
	mgr := NewMemoryStateManager()

	// Initialize current notebook
	state := mgr.GetState()
	state.CurrentNotebook = &models.NotebookProgress{
		NotebookGUID: "notebook-1",
		NotebookName: "Test",
		FailedNotes: []string{},
	}
	mgr.Save(state)

	// Mark note as failed
	if err := mgr.MarkNoteFailed("notebook-1", "note-1"); err != nil {
		t.Fatalf("MarkNoteFailed failed: %v", err)
	}

	// Verify state was updated
	state = mgr.GetState()
	if state.TotalNotesFailed != 1 {
		t.Errorf("Expected TotalNotesFailed=1, got %d", state.TotalNotesFailed)
	}

	if len(state.CurrentNotebook.FailedNotes) != 1 {
		t.Errorf("Expected 1 failed note, got %d", len(state.CurrentNotebook.FailedNotes))
	}

	if state.CurrentNotebook.FailedNotes[0] != "note-1" {
		t.Errorf("Expected note-1, got %s", state.CurrentNotebook.FailedNotes[0])
	}
}

func TestFileStateManager_IsNoteDownloaded(t *testing.T) {
	mgr := NewMemoryStateManager()

	// Add a completed notebook
	state := mgr.GetState()
	state.CompletedNotebooks["notebook-1"] = models.NotebookProgress{
		NotebookGUID: "notebook-1",
		DownloadedNotes: []string{"note-1", "note-2"},
	}

	// Set current notebook
	state.CurrentNotebook = &models.NotebookProgress{
		NotebookGUID: "notebook-2",
		DownloadedNotes: []string{"note-3"},
	}
	mgr.Save(state)

	// Test notes in completed notebook
	if !mgr.IsNoteDownloaded("notebook-1", "note-1") {
		t.Error("note-1 should be marked as downloaded")
	}

	if !mgr.IsNoteDownloaded("notebook-1", "note-2") {
		t.Error("note-2 should be marked as downloaded")
	}

	// Test note in current notebook
	if !mgr.IsNoteDownloaded("notebook-2", "note-3") {
		t.Error("note-3 should be marked as downloaded")
	}

	// Test note that doesn't exist
	if mgr.IsNoteDownloaded("notebook-1", "note-99") {
		t.Error("note-99 should not be marked as downloaded")
	}

	if mgr.IsNoteDownloaded("notebook-99", "note-1") {
		t.Error("Note in non-existent notebook should not be marked as downloaded")
	}
}

func TestMemoryStateManager(t *testing.T) {
	mgr := NewMemoryStateManager()

	// Load should return initialized state
	state, err := mgr.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if state == nil {
		t.Fatal("State should not be nil")
	}

	// Save and verify
	state.TotalNotesDownloaded = 10
	if err := mgr.Save(state); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loadedState := mgr.GetState()
	if loadedState.TotalNotesDownloaded != 10 {
		t.Errorf("Expected TotalNotesDownloaded=10, got %d", loadedState.TotalNotesDownloaded)
	}
}

func TestFileStateManager_AtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	stateFile := filepath.Join(tmpDir, "state.json")

	mgr := NewFileStateManager(stateFile)

	state := &models.DownloadState{
		TotalNotesDownloaded: 5,
		CompletedNotebooks: make(map[string]models.NotebookProgress),
	}

	// Save state
	if err := mgr.Save(state); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify temp file doesn't exist
	tempFile := stateFile + ".tmp"
	if _, err := os.Stat(tempFile); err == nil {
		t.Error("Temp file should not exist after save")
	}

	// Verify actual file exists and is valid
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		t.Error("State file should exist")
	}
}
