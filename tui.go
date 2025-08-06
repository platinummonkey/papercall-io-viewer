package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	modeViewing = iota
	modeEditingNotes
	modeEditingRating
)

type model struct {
	submissions   []Submission
	userData      *UserData
	currentIndex  int
	mode          int
	notesInput    textarea.Model
	ratingInput   textinput.Model
	viewport      viewport.Model
	windowWidth   int
	windowHeight  int
	ready         bool
	scrollOffset  int
	contentHeight int
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF"))

	contentStyle = lipgloss.NewStyle().
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#874BFD"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262"))

	ratingStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFD700"))

	notesStyle = lipgloss.NewStyle().
			Italic(true).
			Foreground(lipgloss.Color("#87CEEB"))
)

func initialModel() *model {
	submissions, err := loadSubmissions()
	if err != nil {
		log.Fatal(err)
	}

	userData, err := loadUserData()
	if err != nil {
		log.Fatal(err)
	}

	ta := textarea.New()
	ta.Placeholder = "Enter your notes here..."
	ta.CharLimit = 1000
	ta.SetWidth(60)
	ta.SetHeight(5)

	ti := textinput.New()
	ti.Placeholder = "1-5"
	ti.CharLimit = 1
	ti.Width = 5

	vp := viewport.New(78, 22)
	vp.YPosition = 1

	m := model{
		submissions: submissions,
		userData:    userData,
		currentIndex: 0,
		mode:        modeViewing,
		notesInput:  ta,
		ratingInput: ti,
		viewport:    vp,
	}

	m.updateViewportContent()
	return &m
}

func (m *model) updateViewportContent() {
	m.loadCurrentReview()
	m.scrollOffset = 0 // Reset scroll when content changes
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		// Adjust component widths based on terminal size
		notesWidth := max(20, msg.Width-10)
		m.notesInput.SetWidth(notesWidth)
		// Update content style width
		contentStyle = contentStyle.Width(msg.Width - 4)
		return m, nil

	case tea.KeyMsg:
		switch m.mode {
		case modeViewing:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit

			case "left", "h":
				if m.currentIndex > 0 {
					m.currentIndex--
					m.updateViewportContent()
				}

			case "right", "l":
				if m.currentIndex < len(m.submissions)-1 {
					m.currentIndex++
					m.updateViewportContent()
				}

			case "up", "k":
				if m.scrollOffset > 0 {
					m.scrollOffset--
				}

			case "down", "j":
				// Calculate max scroll based on content height vs available height
				availableHeight := m.windowHeight - 6 // Account for borders and padding
				if m.contentHeight > availableHeight {
					maxScroll := m.contentHeight - availableHeight
					if m.scrollOffset < maxScroll {
						m.scrollOffset++
					}
				}

			case "n":
				m.mode = modeEditingNotes
				m.notesInput.Focus()

			case "r":
				m.mode = modeEditingRating
				m.ratingInput.Focus()
			}

		case modeEditingNotes:
			switch msg.String() {
			case "ctrl+s":
				m.saveCurrentReview()
				m.mode = modeViewing

			case "esc":
				m.mode = modeViewing
				m.notesInput.Blur()

			default:
				m.notesInput, cmd = m.notesInput.Update(msg)
			}

		case modeEditingRating:
			switch msg.String() {
			case "enter":
				m.saveCurrentReview()
				m.mode = modeViewing
				m.ratingInput.Blur()

			case "esc":
				m.mode = modeViewing
				m.ratingInput.Blur()

			default:
				m.ratingInput, cmd = m.ratingInput.Update(msg)
			}
		}
	}

	return m, cmd
}

func (m *model) View() string {
	if len(m.submissions) == 0 {
		return "No submissions found."
	}

	sub := m.submissions[m.currentIndex]
	review := m.getCurrentReview()

	var content strings.Builder
	
	// Calculate wrap width based on terminal width
	wrapWidth := max(40, m.windowWidth-8) // Leave margin for borders/padding

	progress := fmt.Sprintf("Submission %d of %d", m.currentIndex+1, len(m.submissions))
	content.WriteString(titleStyle.Render(progress) + "\n\n")

	content.WriteString(headerStyle.Render("Title: ") + wordWrap(sub.Title, wrapWidth) + "\n")
	content.WriteString(headerStyle.Render("Author: ") + sub.Name)
	if sub.Organization != "" {
		content.WriteString(" (" + sub.Organization + ")")
	}
	content.WriteString("\n")
	
	// Add speaker details
	if sub.Location != "" {
		content.WriteString(headerStyle.Render("Location: ") + sub.Location + "\n")
	}
	if sub.Twitter != "" {
		content.WriteString(headerStyle.Render("Twitter: ") + sub.Twitter + "\n")
	}
	if sub.URL != "" {
		content.WriteString(headerStyle.Render("URL: ") + wordWrap(sub.URL, wrapWidth) + "\n")
	}
	
	content.WriteString(headerStyle.Render("Format: ") + sub.TalkFormat + "\n")
	content.WriteString(headerStyle.Render("Level: ") + sub.AudienceLevel + "\n\n")

	// Add bio if present
	if sub.Bio != "" {
		content.WriteString(headerStyle.Render("Bio:\n"))
		content.WriteString(wordWrap(sub.Bio, wrapWidth) + "\n\n")
	}

	content.WriteString(headerStyle.Render("Abstract:\n"))
	content.WriteString(wordWrap(sub.Abstract, wrapWidth) + "\n\n")

	// Add description if present
	if sub.Description != "" {
		content.WriteString(headerStyle.Render("Description:\n"))
		content.WriteString(wordWrap(sub.Description, wrapWidth) + "\n\n")
	}

	if len(sub.Tags) > 0 {
		content.WriteString(headerStyle.Render("Tags: ") + wordWrap(strings.Join(sub.Tags, ", "), wrapWidth) + "\n\n")
	}

	content.WriteString(ratingStyle.Render(fmt.Sprintf("Your Rating: %s", getRatingStars(review.Rating))) + "\n")
	if review.Notes != "" {
		content.WriteString(notesStyle.Render("Your Notes: " + review.Notes) + "\n")
	}

	content.WriteString("\n")

	switch m.mode {
	case modeEditingNotes:
		content.WriteString(headerStyle.Render("Edit Notes (Ctrl+S to save, Esc to cancel):\n"))
		content.WriteString(m.notesInput.View())

	case modeEditingRating:
		content.WriteString(headerStyle.Render("Edit Rating (Enter to save, Esc to cancel):\n"))
		content.WriteString(m.ratingInput.View())

	default:
		content.WriteString(helpStyle.Render("← → / h l: Navigate | ↑ ↓ / j k: Scroll | n: Notes | r: Rating | q: Quit"))
	}

	// Calculate content height for scrolling
	fullContent := content.String()
	m.contentHeight = strings.Count(fullContent, "\n") + 1

	// Apply scrolling by skipping lines
	scrolledContent := applyScroll(fullContent, m.scrollOffset, m.windowHeight, m.contentHeight)

	return contentStyle.Render(scrolledContent)
}

func (m *model) loadCurrentReview() {
	review := m.getCurrentReview()
	
	m.notesInput.SetValue(review.Notes)
	m.ratingInput.SetValue(strconv.Itoa(review.Rating))
}

func (m *model) getCurrentReview() Review {
	sub := m.submissions[m.currentIndex]
	if review, exists := m.userData.Reviews[sub.GetID()]; exists {
		return review
	}
	return Review{}
}

func (m *model) saveCurrentReview() {
	sub := m.submissions[m.currentIndex]
	
	rating := 0
	if r, err := strconv.Atoi(m.ratingInput.Value()); err == nil && r >= 1 && r <= 5 {
		rating = r
	}
	
	review := Review{
		Rating: rating,
		Notes:  m.notesInput.Value(),
	}
	
	m.userData.Reviews[sub.GetID()] = review
	saveUserData(m.userData)
}

func getRatingStars(rating int) string {
	if rating == 0 {
		return "Not rated"
	}
	return strings.Repeat("★", rating) + strings.Repeat("☆", 5-rating)
}

func wordWrap(text string, width int) string {
	if width <= 0 {
		width = 40 // Fallback minimum width
	}
	if len(text) <= width {
		return text
	}
	
	var result strings.Builder
	words := strings.Fields(text)
	lineLength := 0
	
	for i, word := range words {
		// Handle very long words that exceed the width
		if len(word) > width {
			if lineLength > 0 {
				result.WriteString("\n")
				lineLength = 0
			}
			// Break long words
			for len(word) > width {
				result.WriteString(word[:width-1] + "-\n")
				word = word[width-1:]
			}
			if len(word) > 0 {
				result.WriteString(word)
				lineLength = len(word)
			}
			continue
		}
		
		if i > 0 && lineLength+len(word)+1 > width {
			result.WriteString("\n")
			lineLength = 0
		}
		
		if lineLength > 0 {
			result.WriteString(" ")
			lineLength++
		}
		
		result.WriteString(word)
		lineLength += len(word)
	}
	
	return result.String()
}

// Apply vertical scrolling to content
func applyScroll(content string, scrollOffset, windowHeight, contentHeight int) string {
	if scrollOffset == 0 {
		return content
	}

	lines := strings.Split(content, "\n")
	if scrollOffset >= len(lines) {
		return content
	}

	// Calculate available height for content (subtract space for borders, padding)
	availableHeight := windowHeight - 6
	if availableHeight <= 0 {
		availableHeight = 10 // Fallback minimum
	}

	// Determine which lines to show
	startLine := scrollOffset
	endLine := min(len(lines), startLine+availableHeight)

	// Add scroll indicator if there's more content
	scrolledLines := lines[startLine:endLine]
	if startLine > 0 {
		// Add indicator at top if we're scrolled down
		scrolledLines[0] = "▲ (scrolled) " + scrolledLines[0]
	}
	if endLine < len(lines) {
		// Add indicator at bottom if there's more content below
		if len(scrolledLines) > 0 {
			scrolledLines[len(scrolledLines)-1] += " ▼ (more below)"
		}
	}

	return strings.Join(scrolledLines, "\n")
}

// Helper function for min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function for max since Go doesn't have built-in max for int
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func startTUI() {
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}