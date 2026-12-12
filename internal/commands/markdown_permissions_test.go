package commands

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownDirectoryReportsUnreadableSubdirectory(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "archive")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	withholdPermission(t, blocked)
	if _, err := os.ReadDir(blocked); !errors.Is(err, fs.ErrPermission) {
		t.Skipf("fixture permissions are not enforced: %v", err)
	}

	_, err := getMarkdownFiles(dir)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("got %v, want a permission error instead of silently omitting the archive", err)
	}
}

func TestGenerateReportsUnreadableMarkdownWithoutSaving(t *testing.T) {
	database := useTestStore(t)
	note := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(note, []byte("# Synthetic notes"), 0600); err != nil {
		t.Fatal(err)
	}
	withholdPermission(t, note)
	if _, err := os.ReadFile(note); !errors.Is(err, fs.ErrPermission) {
		t.Skipf("fixture permissions are not enforced: %v", err)
	}
	t.Setenv("FLASHCARDS_OLLAMA_URL", "http://localhost:11434/api/generate")

	flags := GenerateCmd.Flags()
	oldPath, err := flags.GetString("path")
	if err != nil {
		t.Fatal(err)
	}
	pathFlag := flags.Lookup("path")
	wasChanged := pathFlag.Changed
	t.Cleanup(func() {
		if err := flags.Set("path", oldPath); err != nil {
			t.Error(err)
		}
		pathFlag.Changed = wasChanged
	})
	if err := flags.Set("path", note); err != nil {
		t.Fatal(err)
	}

	output := captureCommandOutput(t, func() { GenerateCmd.Run(GenerateCmd, nil) })
	if !strings.Contains(output, "Read error:") || !strings.Contains(output, "notes.md") {
		t.Fatalf("got %q, want a diagnostic naming the unreadable file", output)
	}
	cards, err := database.GetAllFlashcards()
	if err != nil || len(cards) != 0 {
		t.Fatalf("got %#v, %v; unreadable notes should not add cards", cards, err)
	}
}

func withholdPermission(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	permissions := info.Mode().Perm()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, permissions); err != nil {
			t.Error(err)
		}
	})
}
