package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

func TestGetMarkdownFiles(t *testing.T) {
	// Create a temporary directory
	tempDir := t.TempDir()

	// Create some files
	mdFile := filepath.Join(tempDir, "test.md")
	err := os.WriteFile(mdFile, []byte("# Test"), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	markdownFile := filepath.Join(tempDir, "test.markdown")
	err = os.WriteFile(markdownFile, []byte("# Test"), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	txtFile := filepath.Join(tempDir, "test.txt")
	err = os.WriteFile(txtFile, []byte("Test"), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	subDir := filepath.Join(tempDir, "subdir")
	err = os.Mkdir(subDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	subMdFile := filepath.Join(subDir, "sub.md")
	err = os.WriteFile(subMdFile, []byte("# Sub"), 0600)
	if err != nil {
		t.Fatalf("Failed to create sub file: %v", err)
	}

	tests := []struct {
		name     string
		path     string
		expected []string
		wantErr  bool
	}{
		{
			name:     "single file",
			path:     mdFile,
			expected: []string{mdFile},
			wantErr:  false,
		},
		{
			name:     "directory",
			path:     tempDir,
			expected: []string{markdownFile, mdFile, subMdFile}, // sorted?
			wantErr:  false,
		},
		{
			name:     "non-existent file",
			path:     filepath.Join(tempDir, "nonexistent.md"),
			expected: nil,
			wantErr:  true,
		},
		{
			name:     "non-markdown file",
			path:     txtFile,
			expected: []string{},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := getMarkdownFiles(tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("getMarkdownFiles() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if len(result) != len(tt.expected) {
				t.Errorf("getMarkdownFiles() len = %d, expected %d", len(result), len(tt.expected))
				return
			}
			// Sort both for comparison
			// For simplicity, check if all expected are in result
			for _, exp := range tt.expected {
				found := false
				for _, res := range result {
					if res == exp {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("getMarkdownFiles() missing %s in %v", exp, result)
				}
			}
		})
	}
}

func TestGenerationStopsSpinnerAndKeepsResultAfterLateTick(t *testing.T) {
	model := spinnerModel{spinner: spinner.New()}
	if !strings.Contains(model.View().Content, "Generating flashcards") {
		t.Fatal("missing progress message during generation")
	}
	const result = "Failed to generate cards"
	updated, quit := model.Update(generationFinished(result))
	for _, step := range []string{"completion", "late tick"} {
		if step == "late tick" {
			updated, quit = updated.Update(spinner.TickMsg{})
		}
		finished := updated.(spinnerModel)
		if finished.msg != result || finished.View().Content != "" {
			t.Fatalf("%s: message %q, spinner %q", step, finished.msg, finished.View().Content)
		}
		if quit == nil {
			t.Fatalf("%s: missing quit command", step)
		}
		if _, ok := quit().(tea.QuitMsg); !ok {
			t.Fatalf("%s: expected spinner to quit", step)
		}
	}
}
