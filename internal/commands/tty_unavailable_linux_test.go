package commands

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestCLIReportsUnavailableTerminal(t *testing.T) {
	const ttylessCLI = "FLASHCARDS_TEST_WITHOUT_TERMINAL"
	if os.Getenv(ttylessCLI) == "1" {
		http.DefaultTransport = syntheticGenerationTransport(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("generation must not contact a model without a terminal")
		})
		for i, arg := range os.Args {
			if arg == testArgSeparator {
				RootCmd.SetArgs(os.Args[i+1:])
				Execute()
				return
			}
		}
		t.Fatal("missing subprocess argument separator")
	}

	dataDir := t.TempDir()
	path := filepath.Join(dataDir, "flashcards.db")
	db, err := store.NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.InsertFlashcard(store.Flashcard{
		File: testScienceDeck, Question: testTidesQuestion, Answer: testTidesAnswer,
	}); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(note, []byte("# Synthetic notes"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, diagnostic string
		extraArgs        []string
	}{
		{name: testAdminCommand, diagnostic: "Error running admin TUI:"},
		{name: testReviewCommand, diagnostic: "Error running file selector:"},
		{name: testGenerateCommand, diagnostic: "TUI error:", extraArgs: []string{testPathFlag, note}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			args := append([]string{"-test.run=^TestCLIReportsUnavailableTerminal$", testArgSeparator, tc.name}, tc.extraArgs...)
			executable, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cli := exec.CommandContext(ctx, executable, args...)
			cli.Env = append(os.Environ(), ttylessCLI+"=1", "FLASHCARDS_DATA_DIR="+dataDir,
				"FLASHCARDS_OLLAMA_URL=http://localhost:11434/api/generate")
			// A new session cannot inherit a controlling terminal from the caller.
			cli.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			output, err := cli.CombinedOutput()
			if err != nil || !strings.Contains(string(output), tc.diagnostic) {
				t.Fatalf("got %v and %q, want %q without hanging", err, output, tc.diagnostic)
			}
		})
	}

	cards, err := db.GetAllFlashcards()
	if err != nil || len(cards) != 1 || cards[0].File != testScienceDeck || cards[0].RevisitIn != 0 {
		t.Fatalf("terminal startup should not change cards: got %#v, %v", cards, err)
	}
}
