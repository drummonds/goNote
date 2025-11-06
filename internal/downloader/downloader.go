package downloader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/drummonds/goNote/internal/client"
	"github.com/drummonds/goNote/internal/ratelimit"
	"github.com/drummonds/goNote/internal/state"
	"github.com/drummonds/goNote/pkg/models"
)

// Downloader handles downloading notes from Evernote
type Downloader struct {
	client       client.EvernoteClient
	stateMgr     state.Manager
	rateLimiter  ratelimit.Limiter
	config       *models.Config
	logger       Logger
}

// Logger interface for logging
type Logger interface {
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// DefaultLogger is a simple logger that writes to stdout
type DefaultLogger struct{}

func (l *DefaultLogger) Info(msg string, args ...interface{}) {
	fmt.Printf("[INFO] "+msg+"\n", args...)
}

func (l *DefaultLogger) Warn(msg string, args ...interface{}) {
	fmt.Printf("[WARN] "+msg+"\n", args...)
}

func (l *DefaultLogger) Error(msg string, args ...interface{}) {
	fmt.Printf("[ERROR] "+msg+"\n", args...)
}

func (l *DefaultLogger) Debug(msg string, args ...interface{}) {
	fmt.Printf("[DEBUG] "+msg+"\n", args...)
}

// New creates a new downloader
func New(
	client client.EvernoteClient,
	stateMgr state.Manager,
	rateLimiter ratelimit.Limiter,
	config *models.Config,
	logger Logger,
) *Downloader {
	if logger == nil {
		logger = &DefaultLogger{}
	}

	return &Downloader{
		client:      client,
		stateMgr:    stateMgr,
		rateLimiter: rateLimiter,
		config:      config,
		logger:      logger,
	}
}

// Run starts the download process
func (d *Downloader) Run(ctx context.Context) error {
	d.logger.Info("Starting Evernote download process")

	// Load previous state if resume is enabled
	downloadState, err := d.stateMgr.Load()
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Create output directory
	if err := os.MkdirAll(d.config.OutputDirectory, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Get all notebooks
	if err := d.rateLimiter.Wait(ctx); err != nil {
		return err
	}

	notebooks, err := d.client.ListNotebooks(ctx)
	if err != nil {
		return fmt.Errorf("failed to list notebooks: %w", err)
	}

	d.logger.Info("Found %d notebooks", len(notebooks))

	// Filter notebooks if specified
	notebooks = d.filterNotebooks(notebooks)
	d.logger.Info("Processing %d notebooks after filtering", len(notebooks))

	// Process each notebook
	for _, notebook := range notebooks {
		if err := ctx.Err(); err != nil {
			d.logger.Info("Context cancelled, saving state...")
			if saveErr := d.stateMgr.Save(downloadState); saveErr != nil {
				d.logger.Error("Failed to save state: %v", saveErr)
			}
			return err
		}

		// Skip if already completed
		if progress, exists := downloadState.CompletedNotebooks[notebook.GUID]; exists && progress.Completed {
			d.logger.Info("Skipping already completed notebook: %s", notebook.Name)
			continue
		}

		if err := d.processNotebook(ctx, notebook, downloadState); err != nil {
			d.logger.Error("Failed to process notebook %s: %v", notebook.Name, err)
			continue
		}

		// Mark notebook as completed
		if downloadState.CurrentNotebook != nil {
			now := time.Now()
			downloadState.CurrentNotebook.Completed = true
			downloadState.CurrentNotebook.CompletedAt = &now
			downloadState.CompletedNotebooks[notebook.GUID] = *downloadState.CurrentNotebook
			downloadState.CurrentNotebook = nil
		}

		// Save state after each notebook
		if err := d.stateMgr.Save(downloadState); err != nil {
			d.logger.Error("Failed to save state: %v", err)
		}
	}

	d.logger.Info("Download complete. Downloaded: %d, Skipped: %d, Failed: %d",
		downloadState.TotalNotesDownloaded,
		downloadState.TotalNotesSkipped,
		downloadState.TotalNotesFailed)

	return nil
}

// processNotebook processes all notes in a notebook
func (d *Downloader) processNotebook(ctx context.Context, notebook *models.Notebook, downloadState *models.DownloadState) error {
	d.logger.Info("Processing notebook: %s (GUID: %s)", notebook.Name, notebook.GUID)

	// Initialize notebook progress
	downloadState.CurrentNotebook = &models.NotebookProgress{
		NotebookGUID: notebook.GUID,
		NotebookName: notebook.Name,
		StartedAt:    time.Now(),
		DownloadedNotes: []string{},
		FailedNotes:     []string{},
	}

	// Get all notes in the notebook
	if err := d.rateLimiter.Wait(ctx); err != nil {
		return err
	}

	notes, err := d.client.ListNotes(ctx, notebook.GUID)
	if err != nil {
		return fmt.Errorf("failed to list notes: %w", err)
	}

	d.logger.Info("Found %d notes in notebook %s", len(notes), notebook.Name)

	// Process each note
	for _, note := range notes {
		if err := ctx.Err(); err != nil {
			return err
		}

		// Skip if already downloaded
		if d.stateMgr.IsNoteDownloaded(notebook.GUID, note.GUID) {
			d.logger.Debug("Skipping already downloaded note: %s", note.Title)
			downloadState.TotalNotesSkipped++
			continue
		}

		// Apply date filters if configured
		if !d.shouldDownloadNote(note) {
			d.logger.Debug("Skipping note due to filters: %s", note.Title)
			downloadState.TotalNotesSkipped++
			continue
		}

		if err := d.processNote(ctx, note, notebook); err != nil {
			d.logger.Error("Failed to process note %s: %v", note.Title, err)
			if markErr := d.stateMgr.MarkNoteFailed(notebook.GUID, note.GUID); markErr != nil {
				d.logger.Error("Failed to mark note as failed: %v", markErr)
			}
			continue
		}

		if err := d.stateMgr.MarkNoteDownloaded(notebook.GUID, note.GUID); err != nil {
			d.logger.Error("Failed to mark note as downloaded: %v", err)
		}

		// Save state periodically (every 10 notes)
		if downloadState.TotalNotesDownloaded%10 == 0 {
			if err := d.stateMgr.Save(downloadState); err != nil {
				d.logger.Error("Failed to save state: %v", err)
			}
		}
	}

	return nil
}

// processNote downloads and saves a single note in all requested formats
func (d *Downloader) processNote(ctx context.Context, note *models.Note, notebook *models.Notebook) error {
	d.logger.Info("Downloading note: %s", note.Title)

	// Wait for rate limiter
	if err := d.rateLimiter.Wait(ctx); err != nil {
		return err
	}

	// Get full note content
	fullNote, err := d.client.GetNote(ctx, note.GUID, true, d.config.IncludeResources)
	if err != nil {
		return fmt.Errorf("failed to get note: %w", err)
	}

	// Create directory for this note
	noteDir := d.getNoteDirectory(notebook, fullNote)
	if err := os.MkdirAll(noteDir, 0755); err != nil {
		return fmt.Errorf("failed to create note directory: %w", err)
	}

	// Save in requested formats
	for _, format := range d.config.ExportFormats {
		switch format {
		case "enex":
			if err := d.saveAsENEX(ctx, fullNote, noteDir); err != nil {
				d.logger.Error("Failed to save as ENEX: %v", err)
			}
		case "txt":
			if err := d.saveAsText(fullNote, noteDir); err != nil {
				d.logger.Error("Failed to save as text: %v", err)
			}
		case "yaml":
			if err := d.saveMetadata(fullNote, noteDir); err != nil {
				d.logger.Error("Failed to save metadata: %v", err)
			}
		default:
			d.logger.Warn("Unknown export format: %s", format)
		}
	}

	// Download resources if enabled
	if d.config.IncludeResources && len(fullNote.Resources) > 0 {
		if err := d.downloadResources(ctx, fullNote, noteDir); err != nil {
			d.logger.Error("Failed to download resources: %v", err)
		}
	}

	return nil
}

// saveAsENEX saves a note in ENEX format
func (d *Downloader) saveAsENEX(ctx context.Context, note *models.Note, noteDir string) error {
	if err := d.rateLimiter.Wait(ctx); err != nil {
		return err
	}

	enexContent, err := d.client.ExportNote(ctx, note.GUID)
	if err != nil {
		return fmt.Errorf("failed to export note: %w", err)
	}

	filename := filepath.Join(noteDir, sanitizeFilename(note.Title)+".enex")
	return os.WriteFile(filename, []byte(enexContent), 0644)
}

// saveAsText saves a note as plain text
func (d *Downloader) saveAsText(note *models.Note, noteDir string) error {
	// Convert ENML (Evernote Markup Language) to plain text
	// ENML is essentially XHTML, so we need to strip tags
	plainText := d.enmlToPlainText(note.Content)

	filename := filepath.Join(noteDir, sanitizeFilename(note.Title)+".txt")
	return os.WriteFile(filename, []byte(plainText), 0644)
}

// saveMetadata saves note metadata as YAML
func (d *Downloader) saveMetadata(note *models.Note, noteDir string) error {
	metadata := map[string]interface{}{
		"guid":          note.GUID,
		"title":         note.Title,
		"created":       note.Created,
		"updated":       note.Updated,
		"notebook_guid": note.NotebookGUID,
		"notebook_name": note.NotebookName,
		"tags":          note.Tags,
		"author":        note.Attributes.Author,
		"source":        note.Attributes.Source,
		"source_url":    note.Attributes.SourceURL,
	}

	if note.Attributes.Latitude != nil && note.Attributes.Longitude != nil {
		metadata["location"] = map[string]interface{}{
			"latitude":  *note.Attributes.Latitude,
			"longitude": *note.Attributes.Longitude,
		}
	}

	data, err := yaml.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	filename := filepath.Join(noteDir, sanitizeFilename(note.Title)+".yaml")
	return os.WriteFile(filename, data, 0644)
}

// downloadResources downloads all resources (attachments) for a note
func (d *Downloader) downloadResources(ctx context.Context, note *models.Note, noteDir string) error {
	resourceDir := filepath.Join(noteDir, "resources")
	if err := os.MkdirAll(resourceDir, 0755); err != nil {
		return fmt.Errorf("failed to create resource directory: %w", err)
	}

	for _, resource := range note.Resources {
		if err := d.rateLimiter.Wait(ctx); err != nil {
			return err
		}

		data, err := d.client.GetResourceData(ctx, resource.GUID)
		if err != nil {
			d.logger.Error("Failed to download resource %s: %v", resource.GUID, err)
			continue
		}

		filename := resource.Filename
		if filename == "" {
			filename = fmt.Sprintf("%s.bin", resource.GUID)
		}

		filepath := filepath.Join(resourceDir, sanitizeFilename(filename))
		if err := os.WriteFile(filepath, data, 0644); err != nil {
			d.logger.Error("Failed to save resource %s: %v", filename, err)
		}
	}

	return nil
}

// Helper functions

func (d *Downloader) filterNotebooks(notebooks []*models.Notebook) []*models.Notebook {
	if len(d.config.NotebookFilter) == 0 {
		return notebooks
	}

	var filtered []*models.Notebook
	for _, notebook := range notebooks {
		for _, filter := range d.config.NotebookFilter {
			if notebook.Name == filter || notebook.GUID == filter {
				filtered = append(filtered, notebook)
				break
			}
		}
	}
	return filtered
}

func (d *Downloader) shouldDownloadNote(note *models.Note) bool {
	if d.config.DateFrom != nil && note.Created.Before(*d.config.DateFrom) {
		return false
	}
	if d.config.DateTo != nil && note.Created.After(*d.config.DateTo) {
		return false
	}
	return true
}

func (d *Downloader) getNoteDirectory(notebook *models.Notebook, note *models.Note) string {
	notebookDir := sanitizeFilename(notebook.Name)
	noteDir := sanitizeFilename(note.Title)
	return filepath.Join(d.config.OutputDirectory, notebookDir, noteDir)
}

// enmlToPlainText converts ENML to plain text
func (d *Downloader) enmlToPlainText(enml string) string {
	// Remove XML declaration
	text := regexp.MustCompile(`<\?xml[^>]*\?>`).ReplaceAllString(enml, "")

	// Remove DOCTYPE
	text = regexp.MustCompile(`<!DOCTYPE[^>]*>`).ReplaceAllString(text, "")

	// Convert <br> and <div> to newlines
	text = regexp.MustCompile(`<br\s*/?>|</div>`).ReplaceAllString(text, "\n")

	// Remove all other HTML tags
	text = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(text, "")

	// Decode HTML entities
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")

	// Clean up whitespace
	text = regexp.MustCompile(`\n\s*\n`).ReplaceAllString(text, "\n\n")
	text = strings.TrimSpace(text)

	return text
}

// sanitizeFilename removes or replaces characters that are invalid in filenames
func sanitizeFilename(name string) string {
	// Replace invalid characters with underscore
	invalid := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	sanitized := invalid.ReplaceAllString(name, "_")

	// Trim spaces and dots from the ends
	sanitized = strings.Trim(sanitized, " .")

	// Limit length to 200 characters
	if len(sanitized) > 200 {
		sanitized = sanitized[:200]
	}

	// Ensure it's not empty
	if sanitized == "" {
		sanitized = "unnamed"
	}

	return sanitized
}
