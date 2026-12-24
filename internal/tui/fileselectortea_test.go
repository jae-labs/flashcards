package tui

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jae-labs/flashcards/internal/tui/keys"
)

var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func stripANSI(s string) string {
	return ansiEscapePattern.ReplaceAllString(s, "")
}

const (
	fileOne   = "/file1.md"
	fileTwo   = "/file2.md"
	fileThree = "/file3.md"
)

func TestFileSelectorNavigatesWithKeys(t *testing.T) {
	files := []string{fileOne, fileTwo, fileThree}

	tests := []struct {
		name           string
		key            string
		initialCursor  int
		expectedCursor int
	}{
		{
			name:           "down arrow",
			key:            keys.Down,
			initialCursor:  0,
			expectedCursor: 1,
		},
		{
			name:           "j key",
			key:            keys.J,
			initialCursor:  0,
			expectedCursor: 1,
		},
		{
			name:           "up arrow",
			key:            keys.Up,
			initialCursor:  1,
			expectedCursor: 0,
		},
		{
			name:           "k key",
			key:            keys.K,
			initialCursor:  1,
			expectedCursor: 0,
		},
		{
			name:           "up at top stays at top",
			key:            keys.Up,
			initialCursor:  0,
			expectedCursor: 0,
		},
		{
			name:           "down at bottom stays at bottom",
			key:            keys.Down,
			initialCursor:  3, // 3 files + "All Files" = 4 total, index 3 is last
			expectedCursor: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFileSelectorModel(files)
			m.cursor = tt.initialCursor

			msg := tea.KeyPressMsg{}
			switch tt.key {
			case keys.Up:
				msg.Code = tea.KeyUp
			case keys.Down:
				msg.Code = tea.KeyDown
			default:
				r := []rune(tt.key)[0]
				msg.Code = r
				msg.Text = tt.key
			}

			updatedModel, _ := m.Update(msg)
			updated := updatedModel.(*FileSelectorModel)

			if updated.cursor != tt.expectedCursor {
				t.Errorf("Update(%s) cursor = %d, want %d", tt.key, updated.cursor, tt.expectedCursor)
			}
		})
	}
}

func TestFileSelectorTogglesCurrentFile(t *testing.T) {
	files := []string{fileOne, fileTwo}
	model := NewFileSelectorModel(files)
	model.cursor = 1 // Position on first actual file

	// Toggle selection with space
	msg := tea.KeyPressMsg{Code: tea.KeySpace}
	updatedModel, _ := model.Update(msg)
	m := updatedModel.(*FileSelectorModel)

	// First file should now be selected
	if !m.selected[fileOne] {
		t.Error("Update(Space) should select the file at cursor")
	}

	// Toggle again to deselect
	updatedModel2, _ := m.Update(msg)
	m2 := updatedModel2.(*FileSelectorModel)

	if m2.selected[fileOne] {
		t.Error("Update(Space) should deselect the file at cursor")
	}
}

func TestFileSelectorTogglesAllFiles(t *testing.T) {
	files := []string{fileOne, fileTwo}
	model := NewFileSelectorModel(files)
	if view := model.View().Content; !strings.Contains(view, "All Files") {
		t.Errorf("missing all-files option: %q", view)
	}

	// Toggle "All Files" to select all
	msg := tea.KeyPressMsg{Code: tea.KeySpace}
	updatedModel, _ := model.Update(msg)
	m := updatedModel.(*FileSelectorModel)

	// Both files should be selected
	if !m.selected[fileOne] || !m.selected[fileTwo] {
		t.Error("Update(Space on All Files) should select all files")
	}

	// Toggle again to deselect all
	updatedModel2, _ := m.Update(msg)
	m2 := updatedModel2.(*FileSelectorModel)

	if m2.selected[fileOne] || m2.selected[fileTwo] {
		t.Error("Update(Space on All Files) should deselect all files")
	}
}

func TestFileSelectorConfirmsSelectedFiles(t *testing.T) {
	files := []string{fileOne, fileTwo}
	model := NewFileSelectorModel(files)
	model.selected[fileOne] = true

	msg := tea.KeyPressMsg{Code: tea.KeyEnter}
	updatedModel, cmd := model.Update(msg)
	m := updatedModel.(*FileSelectorModel)

	if !m.confirmed {
		t.Error("Update(Enter) should set confirmed to true")
	}

	if len(m.selectedFiles) != 1 {
		t.Errorf("Update(Enter) selectedFiles length = %d, want 1", len(m.selectedFiles))
	}

	if cmd == nil {
		t.Error("Update(Enter) should return tea.Quit command")
	}
}

func TestFileSelectorQuitsWithKeyboardShortcuts(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"quit with q", tea.KeyPressMsg{Code: 'q', Text: "q"}},
		{"quit with ctrl+c", tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFileSelectorModel([]string{fileOne})

			updatedModel, cmd := m.Update(tt.msg)
			updated := updatedModel.(*FileSelectorModel)

			if !updated.confirmed {
				t.Error("Update(Quit) should set confirmed to true")
			}

			if len(updated.selectedFiles) != 0 {
				t.Errorf("Update(Quit) selectedFiles length = %d, want 0", len(updated.selectedFiles))
			}

			if cmd == nil {
				t.Error("Update(Quit) should return tea.Quit command")
			}
		})
	}
}

func TestFileSelectorPreservesSelectionOnResize(t *testing.T) {
	files := make([]string, 30)
	for i := range files {
		files[i] = fmt.Sprintf("deck-%02d.md", i+1)
	}
	model := NewFileSelectorModel(files)
	for range 24 {
		model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	}
	model.Update(tea.KeyPressMsg{Code: tea.KeySpace})

	const width = 80
	for _, height := range []int{20, 21, 7, 24} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			model.Update(tea.WindowSizeMsg{Width: width, Height: height})
			view := stripANSI(model.View().Content)
			for _, text := range []string{"❯ ☑ " + files[23], "Enter: Confirm", "Selected: 1 file(s)"} {
				if !strings.Contains(view, text) {
					t.Errorf("view should contain %q, got:\n%s", text, view)
				}
			}
		})
	}

	model.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	model.Update(tea.KeyPressMsg{Code: tea.KeySpace})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got, want := model.GetSelectedFiles(), []string{files[22], files[23]}; !slices.Equal(got, want) {
		t.Errorf("selected files = %v, want %v", got, want)
	}
}

func TestFileSelectorHidesViewAfterConfirmation(t *testing.T) {
	model := NewFileSelectorModel([]string{fileOne})
	model.confirmed = true

	view := model.View().Content

	if view != "" {
		t.Errorf("View() after confirm = %q, want empty string", view)
	}
}

func TestFileSelectorDetectsWhenAllFilesAreSelected(t *testing.T) {
	files := []string{fileOne, fileTwo}
	model := NewFileSelectorModel(files)

	// Initially, no files selected
	if model.areAllFilesSelected() {
		t.Error("areAllFilesSelected() should return false when no files selected")
	}

	// Select one file
	model.selected[fileOne] = true
	if model.areAllFilesSelected() {
		t.Error("areAllFilesSelected() should return false when not all files selected")
	}

	// Select all files
	model.selected[fileTwo] = true
	if !model.areAllFilesSelected() {
		t.Error("areAllFilesSelected() should return true when all files selected")
	}
}

func TestFileSelectorCollectsCurrentSelections(t *testing.T) {
	files := []string{fileOne, fileTwo, fileThree}
	model := NewFileSelectorModel(files)

	// No files selected
	selected := model.getSelectedFiles()
	if len(selected) != 0 {
		t.Errorf("getSelectedFiles() length = %d, want 0", len(selected))
	}

	// Select some files
	model.selected[fileOne] = true
	model.selected[fileThree] = true

	selected = model.getSelectedFiles()
	if len(selected) != 2 {
		t.Errorf("getSelectedFiles() length = %d, want 2", len(selected))
	}

	// Should not include "All Files" option
	for _, f := range selected {
		if f == allFilesOption {
			t.Error("getSelectedFiles() should not include 'All Files' option")
		}
	}
}

func TestFileSelectorReturnsConfirmedSelections(t *testing.T) {
	files := []string{fileOne}
	model := NewFileSelectorModel(files)
	model.selectedFiles = []string{fileOne}

	result := model.GetSelectedFiles()

	if len(result) != 1 {
		t.Errorf("GetSelectedFiles() length = %d, want 1", len(result))
	}

	if result[0] != fileOne {
		t.Errorf("GetSelectedFiles()[0] = %q, want %q", result[0], fileOne)
	}
}
