# PaperCall JSON Viewer - AI Agent Documentation

## Project Overview

**Repository**: `github.com/platinummonkey/papercall-json-viewer`  
**Language**: Go (1.21+)  
**Primary Purpose**: CLI-based conference talk submission review and rating system  
**License**: MIT  

## Architecture & Technology Stack

### Core Technologies
- **Go**: Primary language (modules, standard library)
- **Charm.sh Ecosystem**:
  - `bubbletea` - Terminal User Interface framework
  - `bubbles` - UI components (textarea, textinput)
  - `lipgloss` - Styling and layout library
- **CLI Framework**: `cobra` for command-line interface
- **Build System**: GoReleaser for cross-platform releases
- **CI/CD**: GitHub Actions

### Project Structure
```
.
├── main.go           # CLI entry point, argument parsing, top-rated functionality
├── types.go          # Data structures (Submission, UserData, Review)
├── tui.go            # Terminal UI implementation, navigation, editing modes
├── go.mod            # Go module dependencies
├── .goreleaser.yaml  # Cross-platform build configuration
├── .github/workflows/release.yml  # GitHub Actions CI/CD
├── README.md         # User documentation
├── LICENSE           # MIT license
└── AGENT.md          # This file - AI tool documentation
```

## Core Data Structures

### Submission (from PaperCall.io JSON exports)
```go
type Submission struct {
    Name           string    `json:"name"`           // Speaker name
    Email          string    `json:"email"`          // Speaker email (used in ID generation)
    Title          string    `json:"title"`          // Talk title
    Abstract       string    `json:"abstract"`       // Short description
    Description    string    `json:"description"`    // Detailed description
    AudienceLevel  string    `json:"audience_level"` // Beginner/Intermediate/Advanced
    TalkFormat     string    `json:"talk_format"`    // Talk/Workshop/Lightning
    Tags           []string  `json:"tags"`           // Topic tags
    Organization   string    `json:"organization"`   // Speaker's company
    // Additional optional fields: Avatar, Bio, Twitter, URL, etc.
}
```

### UserData (persistent storage)
```go
type UserData struct {
    FilePath string            `json:"file_path"`      // Original submissions file path
    Reviews  map[string]Review `json:"reviews"`        // Keyed by submission ID
}

type Review struct {
    Rating int    `json:"rating"`  // 1-5 star rating
    Notes  string `json:"notes"`   // Personal notes
}
```

## Key Functions & Behavior

### File Operations
- **Input**: Expects JSON array of submission objects
- **Output**: Creates `{filename}_reviews.json` for persistent storage
- **ID Generation**: `email + "_" + title` creates unique submission identifiers

### TUI State Machine
- **modeViewing**: Default navigation mode
- **modeEditingNotes**: Text area for note input
- **modeEditingRating**: Single character input (1-5)

### Navigation Commands
- Arrow keys (←/→) or vim-style (h/l) for submission navigation
- 'n' to edit notes, 'r' to edit rating
- 'q' or Ctrl+C to quit
- Escape to cancel editing

## CLI Interface

### Primary Command
```bash
papercall-viewer [submissions.json]
```

### Flags
- `--top`: List top-rated submissions in descending order
- `--help`: Display usage information

## Build & Release Process

### Local Development
```bash
go mod tidy
go build -o papercall-viewer
```

### Release Process
- Git tag triggers GitHub Actions workflow
- GoReleaser builds for multiple platforms (Linux, Windows, macOS)
- Creates GitHub releases with binaries
- Supports Homebrew tap integration

### Cross-Platform Support
- **Linux**: 386, amd64, arm, arm64
- **macOS**: amd64, arm64 (Apple Silicon)
- **Windows**: 386, amd64

## Common Use Cases & Workflows

### Conference Organizer Workflow
1. Export submissions from PaperCall.io to JSON
2. Load file in papercall-viewer
3. Navigate through submissions reading abstracts
4. Rate talks (1-5 stars) based on quality/fit
5. Add notes about specific concerns or highlights
6. Use `--top` flag to generate ranked list for final selection

### Data Flow
1. **Load**: Parse JSON submissions array
2. **Display**: Show formatted submission with TUI
3. **Edit**: Capture user ratings/notes in memory
4. **Persist**: Save to `{filename}_reviews.json` immediately
5. **Aggregate**: Generate top-rated lists on demand

## Integration Points

### Input Data Sources
- PaperCall.io JSON exports (primary)
- Any JSON array matching the basic schema structure
- Compatible with CFP (Call for Papers) systems exporting similar formats

### Output Formats
- Human-readable top-rated list (CLI output)
- JSON reviews file for external processing
- Could be extended for CSV, markdown, or other formats

## Extension Opportunities

### Potential Enhancements
- **Filtering**: By tags, audience level, format
- **Search**: Full-text search across abstracts/descriptions
- **Export**: Generate selection reports in various formats
- **Collaboration**: Multi-reviewer support with conflict resolution
- **Integration**: Direct API integration with conference management systems

### Code Organization for Extensions
- `types.go`: Add new data structures
- `tui.go`: Extend UI modes and key bindings
- `main.go`: Add new CLI commands and flags

## Dependencies & Constraints

### Runtime Requirements
- No external runtime dependencies (static binary)
- Works on any terminal supporting ANSI escape sequences
- Minimal system requirements (runs on Raspberry Pi)

### Development Dependencies
- Go 1.21+ (uses modern Go features)
- Git (for version control and releases)
- GitHub (for CI/CD and distribution)

## Security Considerations
- Reads local files only (no network access)
- Creates files in current directory with standard permissions
- No sensitive data handling (beyond submission content)
- MIT license allows commercial use

## Performance Characteristics
- Memory usage scales with submission count (entire dataset loaded)
- Suitable for typical conference submission volumes (hundreds to thousands)
- Instant navigation between submissions (no lazy loading)
- File I/O only on startup and save operations

This documentation provides comprehensive context for AI tools to understand, extend, or maintain the PaperCall JSON Viewer project.