package mocks

import (
	"context"
	"fmt"
	"time"

	"github.com/drummonds/goNote/pkg/models"
)

// MockEvernoteClient is a mock implementation of the EvernoteClient interface
type MockEvernoteClient struct {
	// Data stores
	Notebooks map[string]*models.Notebook
	Notes     map[string]*models.Note
	Resources map[string]*models.Resource

	// Error injection for testing
	ListNotebooksError  error
	ListNotesError      error
	GetNoteError        error
	GetNoteContentError error
	GetResourceError    error
	GetResourceDataError error
	ExportNoteError     error

	// Call tracking for assertions
	ListNotebooksCalls    int
	ListNotesCalls        map[string]int
	GetNoteCalls          map[string]int
	GetNoteContentCalls   map[string]int
	GetResourceCalls      map[string]int
	GetResourceDataCalls  map[string]int
	ExportNoteCalls       map[string]int
}

// NewMockEvernoteClient creates a new mock client with sample data
func NewMockEvernoteClient() *MockEvernoteClient {
	now := time.Now()

	client := &MockEvernoteClient{
		Notebooks:            make(map[string]*models.Notebook),
		Notes:                make(map[string]*models.Note),
		Resources:            make(map[string]*models.Resource),
		ListNotesCalls:       make(map[string]int),
		GetNoteCalls:         make(map[string]int),
		GetNoteContentCalls:  make(map[string]int),
		GetResourceCalls:     make(map[string]int),
		GetResourceDataCalls: make(map[string]int),
		ExportNoteCalls:      make(map[string]int),
	}

	// Add sample notebook
	notebook1 := &models.Notebook{
		GUID:           "notebook-1",
		Name:           "Work Notes",
		DefaultNotebook: true,
		ServiceCreated: now.Add(-365 * 24 * time.Hour),
		ServiceUpdated: now,
		Stack:          "Work",
	}
	client.Notebooks[notebook1.GUID] = notebook1

	notebook2 := &models.Notebook{
		GUID:           "notebook-2",
		Name:           "Personal",
		DefaultNotebook: false,
		ServiceCreated: now.Add(-200 * 24 * time.Hour),
		ServiceUpdated: now,
	}
	client.Notebooks[notebook2.GUID] = notebook2

	// Add sample notes
	note1 := &models.Note{
		GUID:          "note-1",
		Title:         "Meeting Notes - Q4 Planning",
		Content:       "<?xml version=\"1.0\" encoding=\"UTF-8\"?><!DOCTYPE en-note SYSTEM \"http://xml.evernote.com/pub/enml2.dtd\"><en-note><div>Discussed Q4 goals and objectives.</div><div>Key points:</div><ul><li>Increase revenue by 20%</li><li>Launch new product line</li></ul></en-note>",
		ContentLength: 200,
		Created:       now.Add(-30 * 24 * time.Hour),
		Updated:       now.Add(-5 * 24 * time.Hour),
		Active:        true,
		NotebookGUID:  "notebook-1",
		NotebookName:  "Work Notes",
		Tags:          []string{"meetings", "planning", "q4"},
		Attributes: models.NoteAttributes{
			Author: "John Doe",
			Source: "desktop.win",
		},
	}
	client.Notes[note1.GUID] = note1

	note2 := &models.Note{
		GUID:          "note-2",
		Title:         "Project Ideas",
		Content:       "<?xml version=\"1.0\" encoding=\"UTF-8\"?><!DOCTYPE en-note SYSTEM \"http://xml.evernote.com/pub/enml2.dtd\"><en-note><div>Some ideas for new projects:</div><ol><li>Mobile app redesign</li><li>Customer portal</li><li>API v2</li></ol></en-note>",
		ContentLength: 150,
		Created:       now.Add(-15 * 24 * time.Hour),
		Updated:       now.Add(-2 * 24 * time.Hour),
		Active:        true,
		NotebookGUID:  "notebook-1",
		NotebookName:  "Work Notes",
		Tags:          []string{"ideas", "projects"},
		Attributes: models.NoteAttributes{
			Author: "John Doe",
			Source: "web.browser",
		},
	}
	client.Notes[note2.GUID] = note2

	note3 := &models.Note{
		GUID:          "note-3",
		Title:         "Recipe: Chocolate Cake",
		Content:       "<?xml version=\"1.0\" encoding=\"UTF-8\"?><!DOCTYPE en-note SYSTEM \"http://xml.evernote.com/pub/enml2.dtd\"><en-note><div>Ingredients:</div><ul><li>2 cups flour</li><li>1 cup sugar</li><li>1/2 cup cocoa powder</li></ul><div>Instructions: Mix and bake at 350°F for 30 minutes.</div></en-note>",
		ContentLength: 180,
		Created:       now.Add(-60 * 24 * time.Hour),
		Updated:       now.Add(-60 * 24 * time.Hour),
		Active:        true,
		NotebookGUID:  "notebook-2",
		NotebookName:  "Personal",
		Tags:          []string{"recipes", "desserts"},
		Attributes: models.NoteAttributes{
			Author: "John Doe",
		},
	}
	client.Notes[note3.GUID] = note3

	// Add sample resource
	resource1 := &models.Resource{
		GUID:     "resource-1",
		NoteGUID: "note-1",
		Data:     []byte("mock file data"),
		Mime:     "application/pdf",
		Active:   true,
		Filename: "q4-plan.pdf",
		Attributes: models.ResourceAttributes{
			Timestamp: now.Add(-30 * 24 * time.Hour),
			FileName:  "q4-plan.pdf",
		},
	}
	client.Resources[resource1.GUID] = resource1

	// Add resource to note
	note1.Resources = []models.Resource{*resource1}

	return client
}

// ListNotebooks returns all notebooks
func (m *MockEvernoteClient) ListNotebooks(ctx context.Context) ([]*models.Notebook, error) {
	m.ListNotebooksCalls++

	if m.ListNotebooksError != nil {
		return nil, m.ListNotebooksError
	}

	notebooks := make([]*models.Notebook, 0, len(m.Notebooks))
	for _, notebook := range m.Notebooks {
		notebooks = append(notebooks, notebook)
	}

	return notebooks, nil
}

// ListNotes returns all notes in a notebook
func (m *MockEvernoteClient) ListNotes(ctx context.Context, notebookGUID string) ([]*models.Note, error) {
	m.ListNotesCalls[notebookGUID]++

	if m.ListNotesError != nil {
		return nil, m.ListNotesError
	}

	notes := make([]*models.Note, 0)
	for _, note := range m.Notes {
		if note.NotebookGUID == notebookGUID {
			notes = append(notes, note)
		}
	}

	return notes, nil
}

// GetNote retrieves a note by GUID
func (m *MockEvernoteClient) GetNote(ctx context.Context, noteGUID string, withContent bool, withResources bool) (*models.Note, error) {
	m.GetNoteCalls[noteGUID]++

	if m.GetNoteError != nil {
		return nil, m.GetNoteError
	}

	note, exists := m.Notes[noteGUID]
	if !exists {
		return nil, fmt.Errorf("note not found: %s", noteGUID)
	}

	// Create a copy to avoid mutation
	noteCopy := *note

	if !withContent {
		noteCopy.Content = ""
	}

	if !withResources {
		noteCopy.Resources = nil
	}

	return &noteCopy, nil
}

// GetNoteContent retrieves the content of a note
func (m *MockEvernoteClient) GetNoteContent(ctx context.Context, noteGUID string) (string, error) {
	m.GetNoteContentCalls[noteGUID]++

	if m.GetNoteContentError != nil {
		return "", m.GetNoteContentError
	}

	note, exists := m.Notes[noteGUID]
	if !exists {
		return "", fmt.Errorf("note not found: %s", noteGUID)
	}

	return note.Content, nil
}

// GetResource retrieves a resource by GUID
func (m *MockEvernoteClient) GetResource(ctx context.Context, resourceGUID string) (*models.Resource, error) {
	m.GetResourceCalls[resourceGUID]++

	if m.GetResourceError != nil {
		return nil, m.GetResourceError
	}

	resource, exists := m.Resources[resourceGUID]
	if !exists {
		return nil, fmt.Errorf("resource not found: %s", resourceGUID)
	}

	return resource, nil
}

// GetResourceData retrieves the binary data of a resource
func (m *MockEvernoteClient) GetResourceData(ctx context.Context, resourceGUID string) ([]byte, error) {
	m.GetResourceDataCalls[resourceGUID]++

	if m.GetResourceDataError != nil {
		return nil, m.GetResourceDataError
	}

	resource, exists := m.Resources[resourceGUID]
	if !exists {
		return nil, fmt.Errorf("resource not found: %s", resourceGUID)
	}

	return resource.Data, nil
}

// ExportNote exports a note to ENEX format
func (m *MockEvernoteClient) ExportNote(ctx context.Context, noteGUID string) (string, error) {
	m.ExportNoteCalls[noteGUID]++

	if m.ExportNoteError != nil {
		return "", m.ExportNoteError
	}

	note, exists := m.Notes[noteGUID]
	if !exists {
		return "", fmt.Errorf("note not found: %s", noteGUID)
	}

	// Return a simplified ENEX format
	enex := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export export-date="%s" application="goNote" version="1.0">
<note>
  <title>%s</title>
  <content>%s</content>
  <created>%s</created>
  <updated>%s</updated>
  <note-attributes>
    <author>%s</author>
  </note-attributes>
</note>
</en-export>`,
		time.Now().Format("20060102T150405Z"),
		note.Title,
		note.Content,
		note.Created.Format("20060102T150405Z"),
		note.Updated.Format("20060102T150405Z"),
		note.Attributes.Author,
	)

	return enex, nil
}

// AddNotebook adds a notebook to the mock
func (m *MockEvernoteClient) AddNotebook(notebook *models.Notebook) {
	m.Notebooks[notebook.GUID] = notebook
}

// AddNote adds a note to the mock
func (m *MockEvernoteClient) AddNote(note *models.Note) {
	m.Notes[note.GUID] = note
}

// AddResource adds a resource to the mock
func (m *MockEvernoteClient) AddResource(resource *models.Resource) {
	m.Resources[resource.GUID] = resource
}

// Reset resets all call counters and errors
func (m *MockEvernoteClient) Reset() {
	m.ListNotebooksCalls = 0
	m.ListNotesCalls = make(map[string]int)
	m.GetNoteCalls = make(map[string]int)
	m.GetNoteContentCalls = make(map[string]int)
	m.GetResourceCalls = make(map[string]int)
	m.GetResourceDataCalls = make(map[string]int)
	m.ExportNoteCalls = make(map[string]int)

	m.ListNotebooksError = nil
	m.ListNotesError = nil
	m.GetNoteError = nil
	m.GetNoteContentError = nil
	m.GetResourceError = nil
	m.GetResourceDataError = nil
	m.ExportNoteError = nil
}
