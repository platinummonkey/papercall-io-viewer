# PaperCall.io JSON Viewer

A CLI-based conference talk submission viewer built with Go and [Charm](https://charm.sh/) libraries. Navigate through submissions, rate talks, take notes, and manage your conference review process efficiently.

## Features

- 🖥️ **Terminal User Interface (TUI)** - Beautiful CLI interface powered by Bubble Tea
- ⬅️➡️ **Keyboard Navigation** - Use arrow keys or vim-style navigation (h/l)
- ⭐ **Rating System** - Rate talks from 1-5 stars with visual feedback
- 📝 **Note Taking** - Add personal notes to each submission
- 💾 **Persistent Storage** - Automatically saves ratings and notes to JSON
- 📊 **Top Rated List** - View your highest-rated submissions in order
- 🎨 **Syntax Highlighting** - Clean, readable display with styled components

## Installation

### Download Pre-built Binaries

Download the latest release for your platform from the [releases page](https://github.com/platinummonkey/papercall-json-viewer/releases).

**Linux/macOS:**
```bash
# Download and extract (replace VERSION and OS_ARCH with actual values)
curl -L -o papercall-viewer.tar.gz "https://github.com/platinummonkey/papercall-json-viewer/releases/download/VERSION/papercall-viewer_OS_ARCH.tar.gz"
tar -xzf papercall-viewer.tar.gz
sudo mv papercall-viewer /usr/local/bin/
```

**Windows:**
Download the `.zip` file from releases and extract `papercall-viewer.exe` to a folder in your PATH.

### Build from Source

**Prerequisites:** Go 1.21 or later

```bash
git clone https://github.com/platinummonkey/papercall-json-viewer.git
cd papercall-json-viewer
go build -o papercall-viewer
```

## Usage

### Interactive TUI Mode

Start the interactive viewer:

```bash
papercall-viewer "path/to/submissions.json"
```

### List Top Rated Talks

Display your top-rated submissions in descending order:

```bash
papercall-viewer --top "path/to/submissions.json"
```

## Controls

| Key | Action |
|-----|--------|
| `←` / `→` | Navigate between submissions |
| `h` / `l` | Navigate (vim-style) |
| `n` | Edit notes for current submission |
| `r` | Edit rating (1-5) for current submission |
| `Ctrl+S` | Save notes (when editing) |
| `Enter` | Save rating (when editing) |
| `Esc` | Cancel editing |
| `q` / `Ctrl+C` | Quit application |

## JSON Format

The application expects a JSON array of submission objects. Each submission should have at minimum:

```json
[
  {
    "name": "Speaker Name",
    "email": "speaker@example.com", 
    "title": "Talk Title",
    "abstract": "Talk abstract...",
    "description": "Detailed description...",
    "audience_level": "Intermediate",
    "talk_format": "Talk (45 minutes)",
    "tags": ["tag1", "tag2"],
    "organization": "Company Name"
  }
]
```

The application will work with any JSON structure that includes these basic fields. Additional fields from PaperCall exports (like `bio`, `twitter`, `created_at`, etc.) are supported and will be displayed when available.

## Data Storage

Your ratings and notes are automatically saved to a reviews file named after your submissions file:

- Input: `submissions.json`
- Reviews: `submissions_reviews.json`

The reviews file structure:
```json
{
  "file_path": "path/to/original/file.json",
  "reviews": {
    "unique_submission_id": {
      "rating": 4,
      "notes": "Great technical depth, could use more examples"
    }
  }
}
```

## Example Workflow

1. **Load submissions**: `papercall-viewer conference-submissions.json`
2. **Review each talk**: Navigate with arrow keys, read abstracts and details
3. **Rate talks**: Press `r`, enter 1-5, press Enter
4. **Add notes**: Press `n`, write notes, press Ctrl+S
5. **View top picks**: `papercall-viewer --top conference-submissions.json`

## Dependencies

This project uses several excellent Go libraries:

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components  
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) - Styling and layout
- [Cobra](https://github.com/spf13/cobra) - CLI framework

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with love using the amazing [Charm](https://charm.sh/) toolkit
- Inspired by the need for better conference talk review workflows
