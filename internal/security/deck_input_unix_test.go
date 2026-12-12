//go:build darwin || linux

package security

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestValidateFilePathRejectsNamedPipe(t *testing.T) {
	notes := filepath.Join(t.TempDir(), "notes.md")
	// The extension looks like Markdown, but opening this pipe could wait indefinitely.
	if err := unix.Mkfifo(notes, 0600); err != nil {
		t.Fatal(err)
	}
	err := ValidateFilePath(notes)
	if err == nil || !strings.Contains(err.Error(), "not a regular file or directory") || !strings.Contains(err.Error(), notes) {
		t.Fatalf("want a diagnostic identifying the unsupported notes file, got %v", err)
	}
}
