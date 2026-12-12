package tui

import (
	"fmt"
	"strings"

	"github.com/jae-labs/flashcards/internal/tui/keys"
	"github.com/jae-labs/flashcards/internal/tui/layout"
	"github.com/jae-labs/flashcards/internal/tui/theme"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	allFilesOption = "📚 All Files"
)

// FileSelectorModel represents the file selection screen
type FileSelectorModel struct {
	files         []string        // List of file paths
	selected      map[string]bool // Map of selected files
	cursor        int             // Current cursor position
	width         int             // Terminal width
	height        int             // Terminal height
	confirmed     bool            // Whether user confirmed selection
	selectedFiles []string        // Final selected files after confirmation
}

// NewFileSelectorModel creates a new file selector model
func NewFileSelectorModel(files []string) *FileSelectorModel {
	selected := make(map[string]bool)
	// Add "All Files" option at the beginning
	allFiles := append([]string{allFilesOption}, files...)

	return &FileSelectorModel{
		files:    allFiles,
		selected: selected,
		cursor:   0,
	}
}

func (m *FileSelectorModel) Init() tea.Cmd {
	return nil
}

func (m *FileSelectorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case keys.CtrlC, keys.Q:
			// User quit - return empty selection
			m.confirmed = true
			m.selectedFiles = []string{}
			return m, tea.Quit

		case keys.Up, keys.K:
			if m.cursor > 0 {
				m.cursor--
			}

		case keys.Down, keys.J:
			if m.cursor < len(m.files)-1 {
				m.cursor++
			}

		case keys.Space: // Spacebar to toggle selection
			currentFile := m.files[m.cursor]
			if currentFile == allFilesOption {
				// Toggle all files
				allSelected := m.areAllFilesSelected()
				if allSelected {
					// Deselect all
					m.selected = make(map[string]bool)
				} else {
					// Select all
					for _, f := range m.files {
						if f != allFilesOption {
							m.selected[f] = true
						}
					}
				}
			} else {
				// Toggle individual file
				m.selected[currentFile] = !m.selected[currentFile]
			}

		case keys.Enter:
			// Confirm selection
			m.confirmed = true
			m.selectedFiles = m.getSelectedFiles()
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m *FileSelectorModel) View() string {
	if m.confirmed {
		return ""
	}

	// Use layout helper for content width
	width := layout.CalculateContentWidth(m.width)

	var s strings.Builder

	// Budget rows for the list before spending space on decorative padding.
	frame := layout.CreateFrame(width,
		layout.WithAlignment(lipgloss.Left, lipgloss.Top),
		layout.WithPadding(0, 2))
	if width > 0 {
		frame = frame.Width(max(1, width-frame.GetHorizontalBorderSize()))
	}
	innerWidth := max(1, frame.GetWidth()-frame.GetHorizontalPadding())
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(theme.ColorPrimary)).
		Width(innerWidth).
		Align(lipgloss.Center)
	const titleText = "Welcome 👋 please select file(s) to get started!"
	title := titleStyle.Render(titleText)
	help := theme.InfoStyle.Render("↑/↓: Navigate • Space: Toggle • Enter: Confirm • q: Quit")

	selectedStatus := ""
	if selectedCount := len(m.getSelectedFiles()); selectedCount > 0 {
		selectedStatus = theme.SuccessStyle.Width(innerWidth).Render(fmt.Sprintf("Selected: %d file(s)", selectedCount))
	}
	scrollStatus := func(first, last int) string {
		return theme.InfoStyle.Width(innerWidth).Render(fmt.Sprintf("(Showing %d-%d of %d files)", first, last, len(m.files)))
	}

	maxVisible := 15 // Bootstrap before Bubble Tea reports the window size.
	statusGap := "\n"
	if m.height > 0 {
		available := m.height - lipgloss.Height(title) - frame.GetVerticalFrameSize() - lipgloss.Height(help)
		if selectedStatus != "" {
			available -= lipgloss.Height(selectedStatus)
		}
		if len(m.files) > available {
			// Reserve the height of the longest possible indicator.
			available -= lipgloss.Height(scrollStatus(len(m.files), len(m.files)))
		}
		maxVisible = max(1, available)
		statusGap = ""
		// Once every file fits, unused rows can restore the decorative spacing.
		paddingHeight := 4 // Two title and two frame padding rows.
		if selectedStatus != "" {
			paddingHeight++
		}
		if available-len(m.files) >= paddingHeight {
			statusGap = "\n"
		}
	}
	if statusGap != "" {
		frame = frame.Padding(1, 2)
		title = titleStyle.Padding(1, 0).Render(titleText)
	}

	s.WriteString(title)
	s.WriteString("\n")

	// Calculate scroll offset
	scrollOffset := 0
	if m.cursor >= maxVisible {
		scrollOffset = m.cursor - maxVisible + 1
	}

	// Render file list
	for i := scrollOffset; i < len(m.files) && i < scrollOffset+maxVisible; i++ {
		file := m.files[i]
		cursor := " "
		if i == m.cursor {
			cursor = theme.CursorStyle.Render("❯")
		}

		checkbox := theme.UncheckedStyle.Render("☐")
		itemStyle := theme.UnselectedStyle

		if file == allFilesOption {
			// Check if all files are selected
			if m.areAllFilesSelected() {
				checkbox = theme.CheckedStyle.Render("☑")
				itemStyle = theme.SelectedStyle
			}
		} else {
			// Regular file
			if m.selected[file] {
				checkbox = theme.CheckedStyle.Render("☑")
				itemStyle = theme.SelectedStyle
			}
		}

		// Truncate long file paths for display
		displayFile := file
		maxWidth := width - 10
		if maxWidth < 20 {
			maxWidth = 20
		}
		if len(displayFile) > maxWidth {
			displayFile = "..." + displayFile[len(displayFile)-maxWidth+3:]
		}

		fmt.Fprintf(&s, "%s %s %s\n", cursor, checkbox, itemStyle.Render(displayFile))
	}

	if len(m.files) > maxVisible {
		s.WriteString(statusGap)
		s.WriteString(scrollStatus(scrollOffset+1, min(scrollOffset+maxVisible, len(m.files))))
		s.WriteString("\n")
	}
	if selectedStatus != "" {
		s.WriteString(statusGap)
		s.WriteString(selectedStatus)
		s.WriteString("\n")
	}

	content := strings.TrimSuffix(s.String(), "\n")
	return layout.CenterContent(m.width, m.height, frame.Render(content)+"\n"+help)
}

// areAllFilesSelected checks if all files (excluding "All Files" option) are selected
func (m *FileSelectorModel) areAllFilesSelected() bool {
	if len(m.selected) == 0 {
		return false
	}
	for _, f := range m.files {
		if f != allFilesOption && !m.selected[f] {
			return false
		}
	}
	return true
}

// getSelectedFiles returns the list of selected file paths
func (m *FileSelectorModel) getSelectedFiles() []string {
	var selected []string
	for _, f := range m.files {
		if f != allFilesOption && m.selected[f] {
			selected = append(selected, f)
		}
	}
	return selected
}

// GetSelectedFiles returns the final selected files after confirmation
func (m *FileSelectorModel) GetSelectedFiles() []string {
	return m.selectedFiles
}
