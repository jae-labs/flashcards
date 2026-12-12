package commands

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestRootDefaultsToReviewWithNewDatabase(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	t.Setenv("FLASHCARDS_DATA_DIR", dataDir)
	previousStore := Store
	t.Cleanup(func() { Store = previousStore })
	RootCmd.SetArgs([]string{})
	t.Cleanup(func() { RootCmd.SetArgs(nil) })

	output := captureCommandOutput(t, Execute)
	if !strings.Contains(output, "Generate flashcards first") {
		t.Errorf("expected empty database guidance, got %q", output)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "flashcards.db")); err != nil {
		t.Fatalf("expected the new database file: %v", err)
	}
	if Store == nil {
		t.Fatal("expected a store to have been initialized")
	}
	if err := Store.DB.Ping(); err == nil {
		t.Error("expected the database connection to close at the end of the command")
	}
}

func TestCommandsReportUnavailableDatabase(t *testing.T) {
	database := useTestStore(t)
	database.Close()

	cases := []struct {
		name string
		run  func()
		want string
	}{
		{testReviewCommand, func() { ReviewCmd.Run(ReviewCmd, nil) }, "Failed to get files from database"},
		{testAdminCommand, func() { AdminCmd.Run(AdminCmd, nil) }, "DB error"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output := captureCommandOutput(t, tc.run)
			if !strings.Contains(output, tc.want) {
				t.Errorf("expected %q, got %q", tc.want, output)
			}
		})
	}
}

func TestGenerateSkipsAlreadyProcessedFile(t *testing.T) {
	database := useTestStore(t)
	notePath := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(notePath, []byte("# Existing notes\n"), 0600); err != nil {
		t.Fatal(err)
	}
	card := store.Flashcard{File: notePath, Question: "Original question?", Answer: "Original answer"}
	if err := database.InsertFlashcard(card); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLASHCARDS_OLLAMA_URL", "http://localhost:11434/api/generate")
	t.Setenv("FLASHCARDS_MODEL", "test-model")
	previousModel := Model
	Model = ""
	t.Cleanup(func() { Model = previousModel })

	flags := GenerateCmd.Flags()
	previousPath, err := flags.GetString("path")
	if err != nil {
		t.Fatal(err)
	}
	pathFlag := flags.Lookup("path")
	previousChanged := pathFlag.Changed
	t.Cleanup(func() {
		if err := flags.Set("path", previousPath); err != nil {
			t.Error(err)
		}
		pathFlag.Changed = previousChanged
	})
	if err := flags.Set("path", notePath); err != nil {
		t.Fatal(err)
	}

	output := captureCommandOutput(t, func() { GenerateCmd.Run(GenerateCmd, nil) })
	if !strings.Contains(output, "Skipping already processed: "+notePath) {
		t.Errorf("expected the existing file to be skipped, got %q", output)
	}
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].Question != card.Question || cards[0].Answer != card.Answer {
		t.Errorf("existing card was altered or duplicated: %#v", cards)
	}
}

func useTestStore(t *testing.T) *store.Store {
	t.Helper()
	database, err := store.NewStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	previousStore := Store
	Store = database
	t.Cleanup(func() {
		database.Close()
		Store = previousStore
	})
	return database
}

func captureCommandOutput(t *testing.T, run func()) string {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()

	originalOutput := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = originalOutput }()
	run()

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}
