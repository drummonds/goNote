package models

import "time"

// Note represents an Evernote note with its metadata
type Note struct {
	GUID            string
	Title           string
	Content         string
	ContentLength   int
	Created         time.Time
	Updated         time.Time
	Deleted         *time.Time
	Active          bool
	NotebookGUID    string
	NotebookName    string
	Tags            []string
	Attributes      NoteAttributes
	Resources       []Resource
}

// NoteAttributes contains additional metadata about a note
type NoteAttributes struct {
	Author              string
	Source              string
	SourceURL           string
	SourceApplication   string
	Latitude            *float64
	Longitude           *float64
	Altitude            *float64
	SubjectDate         *time.Time
	ReminderOrder       *int64
	ReminderDoneTime    *time.Time
	ReminderTime        *time.Time
	PlaceName           string
	ContentClass        string
	ApplicationData     map[string]string
}

// Resource represents an attachment in an Evernote note
type Resource struct {
	GUID       string
	NoteGUID   string
	Data       []byte
	Mime       string
	Width      int
	Height     int
	Duration   int
	Active     bool
	Filename   string
	Attributes ResourceAttributes
}

// ResourceAttributes contains metadata about a resource
type ResourceAttributes struct {
	SourceURL   string
	Timestamp   time.Time
	Latitude    *float64
	Longitude   *float64
	Altitude    *float64
	CameraMake  string
	CameraModel string
	FileName    string
}

// Notebook represents an Evernote notebook
type Notebook struct {
	GUID                    string
	Name                    string
	UpdateSequenceNum       int
	DefaultNotebook         bool
	ServiceCreated          time.Time
	ServiceUpdated          time.Time
	Published               bool
	Stack                   string
	SharedNotebookIDs       []int64
	SharedNotebooks         []SharedNotebook
	BusinessNotebook        *BusinessNotebook
}

// SharedNotebook contains sharing information
type SharedNotebook struct {
	ID                    int64
	NotebookGUID          string
	Email                 string
	RecipientIdentityID   *int64
	Privilege             int
	ServiceCreated        time.Time
	ServiceUpdated        time.Time
}

// BusinessNotebook contains business-specific notebook information
type BusinessNotebook struct {
	NotebookDescription string
	Privilege           int
	Recommended         bool
}

// DownloadState tracks the progress of downloads for resume capability
type DownloadState struct {
	LastUpdateTime     time.Time
	CompletedNotebooks map[string]NotebookProgress
	CurrentNotebook    *NotebookProgress
	TotalNotesDownloaded int
	TotalNotesSkipped    int
	TotalNotesFailed     int
}

// NotebookProgress tracks progress within a notebook
type NotebookProgress struct {
	NotebookGUID     string
	NotebookName     string
	DownloadedNotes  []string
	FailedNotes      []string
	LastNoteGUID     string
	Completed        bool
	StartedAt        time.Time
	CompletedAt      *time.Time
}

// Config represents the application configuration
type Config struct {
	// Evernote API credentials
	DeveloperToken string `yaml:"developer_token"`
	SandboxMode    bool   `yaml:"sandbox_mode"`

	// Rate limiting configuration
	MaxRequestsPerSecond float64 `yaml:"max_requests_per_second"`
	BurstSize            int     `yaml:"burst_size"`

	// Download configuration
	OutputDirectory   string   `yaml:"output_directory"`
	ExportFormats     []string `yaml:"export_formats"` // e.g., ["enex", "txt", "yaml"]
	IncludeResources  bool     `yaml:"include_resources"`
	ConcurrentDownloads int    `yaml:"concurrent_downloads"`

	// State management
	StateFile      string `yaml:"state_file"`
	EnableResume   bool   `yaml:"enable_resume"`

	// Filter options
	NotebookFilter []string  `yaml:"notebook_filter"` // Empty means all notebooks
	DateFrom       *time.Time `yaml:"date_from"`
	DateTo         *time.Time `yaml:"date_to"`
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		SandboxMode:          false,
		MaxRequestsPerSecond: 1.0,  // Conservative rate limit
		BurstSize:            2,
		OutputDirectory:      "./downloads",
		ExportFormats:        []string{"enex", "txt", "yaml"},
		IncludeResources:     true,
		ConcurrentDownloads:  1,    // Sequential by default
		StateFile:            "state.json",
		EnableResume:         true,
	}
}
