# Contributing to Evernote Downloader

Thank you for your interest in contributing to the Evernote Downloader project! This document provides guidelines and best practices for contributing.

## Code of Conduct

Be respectful and professional in all interactions. We aim to maintain a welcoming and inclusive environment.

## Development Setup

1. **Prerequisites**:
   - Go 1.21 or later
   - Git
   - [Task](https://taskfile.dev/) (optional but recommended)

2. **Fork and Clone**:
   ```bash
   git clone https://github.com/YOUR_USERNAME/goNote.git
   cd goNote
   ```

3. **Install Dependencies**:
   ```bash
   go mod download
   # or
   task install-deps
   ```

4. **Verify Setup**:
   ```bash
   go test ./...
   # or
   task test
   ```

## Development Workflow

### 1. Create a Feature Branch

```bash
git checkout -b feature/your-feature-name
```

Use descriptive branch names:
- `feature/add-markdown-export`
- `bugfix/fix-rate-limiting`
- `docs/update-readme`

### 2. Write Code

Follow Go best practices and senior developer standards:

#### Code Style
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting: `task fmt`
- Run `go vet`: `task vet`
- Use meaningful variable and function names
- Add comments for exported functions and types

#### Architecture Principles
- **Interface-based design**: Define interfaces for major components
- **Dependency injection**: Pass dependencies as parameters
- **Single Responsibility**: Each function/struct should have one clear purpose
- **Error handling**: Always wrap errors with context using `fmt.Errorf`
- **Testing**: Write tests for new functionality

#### Project Structure
```
internal/     - Private application code
pkg/          - Public library code
cmd/          - Application entry points
test/         - Test helpers and mocks
```

### 3. Write Tests

All new code should include tests:

```go
func TestNewFeature(t *testing.T) {
    // Arrange
    mock := mocks.NewMockClient()

    // Act
    result, err := NewFeature(mock)

    // Assert
    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }
    if result == nil {
        t.Error("expected result to be non-nil")
    }
}
```

Run tests:
```bash
task test
task test-coverage
```

### 4. Run Quality Checks

Before committing:

```bash
task check  # Runs fmt, vet, lint, and test
```

Or individually:
```bash
task fmt    # Format code
task vet    # Static analysis
task lint   # Run linter (requires golangci-lint)
task test   # Run tests
```

### 5. Commit Changes

Write clear, descriptive commit messages:

```
Add markdown export format

- Implement markdown converter for ENML
- Add tests for markdown conversion
- Update README with markdown export option
```

Follow these guidelines:
- Use present tense ("Add feature" not "Added feature")
- First line should be a summary (50 chars or less)
- Add detailed description if needed
- Reference issues: "Fixes #123"

### 6. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Create a pull request with:
- Clear title describing the change
- Description of what changed and why
- Link to related issues
- Screenshots if UI-related

## Testing Guidelines

### Unit Tests
- Test all public functions
- Use table-driven tests for multiple scenarios
- Mock external dependencies
- Aim for >80% code coverage

### Test Organization
```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        {"valid input", "test", "TEST", false},
        {"empty input", "", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := FunctionName(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
            }
            if result != tt.expected {
                t.Errorf("got %v, want %v", result, tt.expected)
            }
        })
    }
}
```

### Mocking
Use the existing mock infrastructure in `test/mocks/`:
- `MockEvernoteClient` for API testing
- `MemoryStateManager` for state testing
- `NoOpLimiter` for testing without rate limits

## Documentation

### Code Documentation
- Add GoDoc comments for all exported types and functions
- Include examples for complex functionality
- Update README.md for user-facing changes

### README Updates
When adding features:
- Update the Features section
- Add usage examples
- Update configuration options if applicable

## Pull Request Process

1. **Ensure all tests pass**: `task test`
2. **Update documentation** as needed
3. **Add tests** for new functionality
4. **Run quality checks**: `task check`
5. **Rebase on main** if needed
6. **Request review** from maintainers

### PR Review Checklist
- [ ] Tests pass locally
- [ ] Code follows Go conventions
- [ ] Changes are documented
- [ ] No unnecessary dependencies added
- [ ] Commit messages are clear
- [ ] No sensitive data in code

## Feature Requests and Bug Reports

### Bug Reports
Include:
- Go version
- Operating system
- Steps to reproduce
- Expected vs actual behavior
- Relevant logs or error messages

### Feature Requests
Include:
- Use case description
- Proposed solution
- Alternatives considered
- Willingness to implement

## Development Tips

### Useful Commands

```bash
# Run specific test
go test -run TestDownloader_Run ./internal/downloader

# View coverage in browser
task test-coverage-html

# Build for all platforms
task build-all

# Run with race detection
go test -race ./...

# Profile performance
go test -bench=. -benchmem ./...
```

### Debugging

```go
// Add debug logging
d.logger.Debug("Processing note: %s", note.Title)

// Use testLogger in tests
logger := &testLogger{}
// ... run code
// Check logged messages
if len(logger.messages) == 0 {
    t.Error("expected log messages")
}
```

## Questions?

If you have questions:
1. Check existing issues and PRs
2. Review the README and documentation
3. Ask in a new issue with the "question" label

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.

Thank you for contributing to Evernote Downloader!
