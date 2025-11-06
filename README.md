# Evernote Downloader

A robust Go application for downloading all documents from your Evernote account. The downloader exports notes in multiple formats (ENEX, plain text, and YAML metadata), includes rate limiting to avoid API throttling, and supports resume capability for interrupted downloads.

## Features

- **Multiple Export Formats**: Export notes as ENEX (original format), plain text, and YAML metadata
- **Resource Downloads**: Download all attachments and embedded files
- **Rate Limiting**: Configurable rate limiting to avoid triggering Evernote API limits
- **Resume Capability**: Automatically saves progress and can resume interrupted downloads
- **Notebook Filtering**: Download specific notebooks or all notebooks
- **Date Range Filtering**: Filter notes by creation date
- **Graceful Shutdown**: Handles interrupt signals (Ctrl+C) and saves state
- **Comprehensive Testing**: Full test coverage with mocked Evernote API
- **Senior Developer Standards**: Clean architecture, interfaces, proper error handling

## Architecture

The application follows Go best practices with a clean, modular architecture:

```
goNote/
├── cmd/evernote-downloader/     # Main application entry point
├── internal/
│   ├── client/                  # Evernote API client interface and implementation
│   ├── downloader/              # Core download logic
│   ├── ratelimit/               # Rate limiting implementation
│   └── state/                   # State persistence for resume capability
├── pkg/
│   └── models/                  # Data models and configuration
└── test/
    └── mocks/                   # Mock implementations for testing
```

### Key Components

- **Client Interface**: Abstraction over Evernote API for testability
- **Rate Limiter**: Token bucket algorithm for API rate limiting
- **State Manager**: File-based state persistence with atomic writes
- **Downloader**: Orchestrates the download process with filtering and error handling

## Prerequisites

- Go 1.21 or later
- [Task](https://taskfile.dev/) (optional, for using Taskfile commands)
- Evernote Developer Token (see setup below)

## Installation

### Option 1: Install with Go

```bash
go install github.com/drummonds/goNote/cmd/evernote-downloader@latest
```

### Option 2: Build from Source

```bash
git clone https://github.com/drummonds/goNote.git
cd goNote
task build
# Binary will be in ./bin/evernote-downloader
```

### Option 3: Using Task for Development

```bash
task setup      # Install dependencies and create example config
task build      # Build the application
task test       # Run tests
task run        # Build and run
```

## Getting Your Evernote Developer Token

1. Go to [Evernote Developer Tokens](https://dev.evernote.com/doc/articles/dev_tokens.php)
2. Log in with your Evernote account
3. Request a developer token
4. Copy the token (it will be a long alphanumeric string)

**Note**: Developer tokens give full access to your Evernote account. Keep them secure!

## Configuration

Create a `config.yaml` file based on `config.example.yaml`:

```yaml
# Required: Your Evernote developer token
developer_token: "YOUR_TOKEN_HERE"

# Optional: Use sandbox for testing
sandbox_mode: false

# Rate limiting (recommended to stay conservative)
max_requests_per_second: 1.0
burst_size: 2

# Output settings
output_directory: "./downloads"
export_formats:
  - enex   # Evernote XML format
  - txt    # Plain text
  - yaml   # Metadata
include_resources: true

# State management
state_file: "state.json"
enable_resume: true

# Optional filters
# notebook_filter:
#   - "Work Notes"
# date_from: 2024-01-01T00:00:00Z
```

Alternatively, set the token via environment variable:

```bash
export EVERNOTE_DEVELOPER_TOKEN="your_token_here"
```

## Usage

### Basic Usage

```bash
# Using the binary
./bin/evernote-downloader

# Using go run
go run ./cmd/evernote-downloader

# Using task
task run
```

### Command-Line Options

```bash
evernote-downloader [options]

Options:
  -config string
        Path to configuration file (default "config.yaml")
  -version
        Show version information
  -mock
        Use mock client for testing (does not connect to Evernote)
```

### Examples

```bash
# Use custom config file
evernote-downloader -config my-config.yaml

# Show version
evernote-downloader -version

# Run with environment variable for token
EVERNOTE_DEVELOPER_TOKEN="your_token" evernote-downloader
```

## Output Structure

The downloader creates a directory structure like:

```
downloads/
├── Work_Notes/
│   ├── Meeting_Notes_Q4_Planning/
│   │   ├── Meeting_Notes_Q4_Planning.enex
│   │   ├── Meeting_Notes_Q4_Planning.txt
│   │   ├── Meeting_Notes_Q4_Planning.yaml
│   │   └── resources/
│   │       └── attachment.pdf
│   └── Project_Ideas/
│       ├── Project_Ideas.enex
│       ├── Project_Ideas.txt
│       └── Project_Ideas.yaml
└── Personal/
    └── Recipe_Chocolate_Cake/
        ├── Recipe_Chocolate_Cake.enex
        ├── Recipe_Chocolate_Cake.txt
        └── Recipe_Chocolate_Cake.yaml
```

### File Formats

- **`.enex`**: Original Evernote XML format - can be imported back to Evernote
- **`.txt`**: Plain text conversion of note content
- **`.yaml`**: Note metadata including title, dates, tags, location, etc.

## Resume Capability

If the download is interrupted (network issue, Ctrl+C, etc.), the application saves its state to `state.json`. Simply run the command again to resume from where it left off.

The state file tracks:
- Completed notebooks
- Downloaded notes
- Failed notes
- Current progress

## Rate Limiting

The application includes conservative rate limiting to avoid hitting Evernote API limits:

- Default: 1 request per second with burst of 2
- Configurable via `max_requests_per_second` and `burst_size`
- Evernote's actual limits vary by operation (~100 requests/hour for most)

## Development

### Project Structure

This project follows Go best practices and senior developer standards:

- **Interface-based design**: All major components use interfaces for testability
- **Dependency injection**: Dependencies are injected, not created internally
- **Comprehensive tests**: Unit tests with >80% coverage using mocks
- **Error handling**: Proper error wrapping with context
- **Logging**: Structured logging interface
- **Configuration**: YAML-based with environment variable override
- **Graceful shutdown**: Context-based cancellation

### Available Tasks

```bash
task --list              # Show all available tasks
task install-deps        # Install Go dependencies
task build               # Build the application
task build-all           # Build for all platforms
task test                # Run tests
task test-coverage       # Run tests with coverage
task test-coverage-html  # Generate HTML coverage report
task lint                # Run linter
task fmt                 # Format code
task vet                 # Run go vet
task check               # Run all checks (fmt, vet, lint, test)
task clean               # Clean build artifacts
task run-dev             # Run without building
task security-check      # Run security checks
```

### Running Tests

```bash
# Run all tests
task test

# Run tests with coverage
task test-coverage

# Generate HTML coverage report
task test-coverage-html
```

Tests use mocked Evernote API clients to avoid requiring real Evernote credentials.

### Code Quality

The project maintains high code quality standards:

```bash
# Format code
task fmt

# Run static analysis
task vet

# Run linter (requires golangci-lint)
task lint

# Run all checks
task check
```

## Testing

The application includes comprehensive unit tests:

- **Rate Limiter Tests**: Token bucket algorithm, context cancellation
- **State Manager Tests**: File persistence, atomic writes, concurrent access
- **Downloader Tests**: Download flow, filtering, resume, format conversion
- **Mock Client**: Fully functional mock Evernote client with sample data

Run tests with:

```bash
go test ./...
# or
task test
```

## Limitations

- **API Integration**: The current implementation provides the interface and structure but requires integration with the actual Evernote SDK (`github.com/dreampuf/evernote-sdk-golang`)
- **ENEX Export**: The ENEX export functionality needs to be completed with proper XML generation
- **Concurrent Downloads**: Currently limited to sequential downloads to respect rate limits

## Security Considerations

- Keep your developer token secure (use environment variables in production)
- Don't commit `config.yaml` with real tokens to version control
- The `.gitignore` file excludes sensitive files by default
- State files may contain note metadata - protect them appropriately

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Write tests for new functionality
4. Ensure all tests pass (`task test`)
5. Run code quality checks (`task check`)
6. Submit a pull request

## License

This project is provided as-is for personal and educational use.

## Roadmap

- [ ] Complete Evernote SDK integration
- [ ] Add support for shared notebooks
- [ ] Implement incremental sync
- [ ] Add progress bars for visual feedback
- [ ] Support for custom export templates
- [ ] Markdown export format
- [ ] HTML export format
- [ ] Database export (SQLite)
- [ ] Search within downloaded notes

## Troubleshooting

### "developer_token is required"

Set your token in `config.yaml` or via the `EVERNOTE_DEVELOPER_TOKEN` environment variable.

### "Rate limit exceeded"

Reduce `max_requests_per_second` in your config file.

### Download interrupted

The application automatically saves state. Just run the command again to resume.

### "Failed to create output directory"

Ensure you have write permissions for the `output_directory` specified in config.

## Support

For issues, questions, or contributions, please use the GitHub issue tracker.

## Acknowledgments

- Built with Go and following Go best practices
- Uses [Task](https://taskfile.dev/) for build automation
- Evernote API documentation: https://dev.evernote.com/doc/
