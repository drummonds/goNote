package client

import (
	"context"

	"github.com/drummonds/goNote/pkg/models"
)

// EvernoteClient defines the interface for interacting with Evernote API
type EvernoteClient interface {
	// ListNotebooks returns all notebooks accessible to the user
	ListNotebooks(ctx context.Context) ([]*models.Notebook, error)

	// ListNotes returns all note metadata in a notebook
	// Uses pagination internally to handle large notebooks
	ListNotes(ctx context.Context, notebookGUID string) ([]*models.Note, error)

	// GetNote retrieves the full content of a note including resources
	GetNote(ctx context.Context, noteGUID string, withContent bool, withResources bool) (*models.Note, error)

	// GetNoteContent retrieves just the content of a note
	GetNoteContent(ctx context.Context, noteGUID string) (string, error)

	// GetResource retrieves a resource (attachment) by its GUID
	GetResource(ctx context.Context, resourceGUID string) (*models.Resource, error)

	// GetResourceData retrieves the binary data of a resource
	GetResourceData(ctx context.Context, resourceGUID string) ([]byte, error)

	// ExportNote exports a note to ENEX format
	ExportNote(ctx context.Context, noteGUID string) (string, error)
}

// Config holds the configuration for the Evernote client
type Config struct {
	DeveloperToken string
	SandboxMode    bool
	UserAgent      string
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		UserAgent: "goNote-Downloader/1.0",
		SandboxMode: false,
	}
}
