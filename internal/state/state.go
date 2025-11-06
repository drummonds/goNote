package state

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/drummonds/goNote/pkg/models"
)

// Manager handles persistence and retrieval of download state
type Manager interface {
	// Load loads the state from disk
	Load() (*models.DownloadState, error)
	// Save saves the current state to disk
	Save(state *models.DownloadState) error
	// MarkNoteDownloaded marks a note as successfully downloaded
	MarkNoteDownloaded(notebookGUID, noteGUID string) error
	// MarkNoteFailed marks a note as failed
	MarkNoteFailed(notebookGUID, noteGUID string) error
	// GetState returns the current state
	GetState() *models.DownloadState
	// IsNoteDownloaded checks if a note has already been downloaded
	IsNoteDownloaded(notebookGUID, noteGUID string) bool
}

// FileStateManager implements state management using a JSON file
type FileStateManager struct {
	filePath string
	state    *models.DownloadState
	mu       sync.RWMutex
}

// NewFileStateManager creates a new file-based state manager
func NewFileStateManager(filePath string) *FileStateManager {
	return &FileStateManager{
		filePath: filePath,
		state: &models.DownloadState{
			LastUpdateTime:     time.Now(),
			CompletedNotebooks: make(map[string]models.NotebookProgress),
		},
	}
}

// Load loads the state from disk
func (m *FileStateManager) Load() (*models.DownloadState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, return fresh state
			return m.state, nil
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	if len(data) == 0 {
		// Empty file, return fresh state
		return m.state, nil
	}

	var state models.DownloadState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal state: %w", err)
	}

	// Ensure the map is initialized
	if state.CompletedNotebooks == nil {
		state.CompletedNotebooks = make(map[string]models.NotebookProgress)
	}

	m.state = &state
	return m.state, nil
}

// Save saves the current state to disk
func (m *FileStateManager) Save(state *models.DownloadState) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	state.LastUpdateTime = time.Now()
	m.state = state

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Write to temp file first, then rename for atomicity
	tempFile := m.filePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	if err := os.Rename(tempFile, m.filePath); err != nil {
		return fmt.Errorf("failed to rename temp state file: %w", err)
	}

	return nil
}

// MarkNoteDownloaded marks a note as successfully downloaded
func (m *FileStateManager) MarkNoteDownloaded(notebookGUID, noteGUID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		m.state.CurrentNotebook.DownloadedNotes = append(m.state.CurrentNotebook.DownloadedNotes, noteGUID)
		m.state.CurrentNotebook.LastNoteGUID = noteGUID
		m.state.TotalNotesDownloaded++
	}

	return nil
}

// MarkNoteFailed marks a note as failed
func (m *FileStateManager) MarkNoteFailed(notebookGUID, noteGUID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		m.state.CurrentNotebook.FailedNotes = append(m.state.CurrentNotebook.FailedNotes, noteGUID)
		m.state.TotalNotesFailed++
	}

	return nil
}

// GetState returns the current state
func (m *FileStateManager) GetState() *models.DownloadState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state
}

// IsNoteDownloaded checks if a note has already been downloaded
func (m *FileStateManager) IsNoteDownloaded(notebookGUID, noteGUID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check in completed notebooks
	if progress, exists := m.state.CompletedNotebooks[notebookGUID]; exists {
		for _, guid := range progress.DownloadedNotes {
			if guid == noteGUID {
				return true
			}
		}
	}

	// Check in current notebook
	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		for _, guid := range m.state.CurrentNotebook.DownloadedNotes {
			if guid == noteGUID {
				return true
			}
		}
	}

	return false
}

// MemoryStateManager implements state management in memory (useful for testing)
type MemoryStateManager struct {
	state *models.DownloadState
	mu    sync.RWMutex
}

// NewMemoryStateManager creates a new in-memory state manager
func NewMemoryStateManager() *MemoryStateManager {
	return &MemoryStateManager{
		state: &models.DownloadState{
			LastUpdateTime:     time.Now(),
			CompletedNotebooks: make(map[string]models.NotebookProgress),
		},
	}
}

// Load returns the in-memory state
func (m *MemoryStateManager) Load() (*models.DownloadState, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state, nil
}

// Save updates the in-memory state
func (m *MemoryStateManager) Save(state *models.DownloadState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	state.LastUpdateTime = time.Now()
	m.state = state
	return nil
}

// MarkNoteDownloaded marks a note as successfully downloaded
func (m *MemoryStateManager) MarkNoteDownloaded(notebookGUID, noteGUID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		m.state.CurrentNotebook.DownloadedNotes = append(m.state.CurrentNotebook.DownloadedNotes, noteGUID)
		m.state.CurrentNotebook.LastNoteGUID = noteGUID
		m.state.TotalNotesDownloaded++
	}

	return nil
}

// MarkNoteFailed marks a note as failed
func (m *MemoryStateManager) MarkNoteFailed(notebookGUID, noteGUID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		m.state.CurrentNotebook.FailedNotes = append(m.state.CurrentNotebook.FailedNotes, noteGUID)
		m.state.TotalNotesFailed++
	}

	return nil
}

// GetState returns the current state
func (m *MemoryStateManager) GetState() *models.DownloadState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state
}

// IsNoteDownloaded checks if a note has already been downloaded
func (m *MemoryStateManager) IsNoteDownloaded(notebookGUID, noteGUID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check in completed notebooks
	if progress, exists := m.state.CompletedNotebooks[notebookGUID]; exists {
		for _, guid := range progress.DownloadedNotes {
			if guid == noteGUID {
				return true
			}
		}
	}

	// Check in current notebook
	if m.state.CurrentNotebook != nil && m.state.CurrentNotebook.NotebookGUID == notebookGUID {
		for _, guid := range m.state.CurrentNotebook.DownloadedNotes {
			if guid == noteGUID {
				return true
			}
		}
	}

	return false
}
