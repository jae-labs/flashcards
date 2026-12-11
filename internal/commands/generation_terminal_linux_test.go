package commands

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateCommandPersistsModelResponse(t *testing.T) {
	database := useTestStore(t)
	note := filepath.Join(t.TempDir(), "notes.md")
	const source = "# The red planet"
	if err := os.WriteFile(note, []byte(source), 0600); err != nil {
		t.Fatal(err)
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

	spinnerShown := make(chan struct{})
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = syntheticGenerationTransport(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		if err := req.Body.Close(); err != nil {
			return nil, err
		}
		if req.Method != http.MethodPost || !strings.Contains(string(body), source) {
			return nil, fmt.Errorf("unexpected model request: %s %s", req.Method, body)
		}
		// Complete only after the actual terminal has rendered the spinner.
		select {
		case <-spinnerShown:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"response":"Q: Which planet is red?\nA: Mars.","done":true}`)),
		}, nil
	})

	runInTerminal(t, func() { GenerateCmd.Run(GenerateCmd, nil) }, []terminalStep{
		{screen: "Generating flashcards", shown: spinnerShown},
		{screen: "Processed: " + note + " (1 flashcards generated)"},
	})
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].File != note || cards[0].Question != "Which planet is red?" ||
		cards[0].Answer != "Mars." || cards[0].RevisitIn != 0 {
		t.Fatalf("got %#v, want the generated card due immediately", cards)
	}
}
