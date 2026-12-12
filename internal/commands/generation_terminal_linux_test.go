package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jae-labs/flashcards/internal/ollama"
	"github.com/jae-labs/flashcards/internal/store"
)

func TestGenerateCommandUsesConfiguredModelAndPersistsResponse(t *testing.T) {
	const (
		defaultModel = "llama3.1"
		envModel     = "env-model"
		flagModel    = "flag-model"
	)
	for _, tc := range []struct {
		name, env, flag, want string
	}{
		{name: "built-in default", want: defaultModel},
		{name: "environment overrides default", env: envModel, want: envModel},
		{name: "flag overrides environment", env: envModel, flag: flagModel, want: flagModel},
		{name: "explicit default flag overrides environment", env: envModel, flag: defaultModel, want: defaultModel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testGenerateCommandModel(t, tc.env, tc.flag, tc.want)
		})
	}
}

func testGenerateCommandModel(t *testing.T, modelEnv, modelFlag, wantModel string) {
	t.Helper()
	dataDir := t.TempDir()
	note := filepath.Join(dataDir, "notes.md")
	const source = "# The red planet"
	if err := os.WriteFile(note, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLASHCARDS_OLLAMA_URL", "http://localhost:11434/api/generate")

	t.Setenv("FLASHCARDS_DATA_DIR", dataDir)
	t.Setenv("FLASHCARDS_MODEL", modelEnv)

	for _, name := range []string{"path", "model"} {
		flag := GenerateCmd.Flag(name)
		previous, changed := flag.Value.String(), flag.Changed
		t.Cleanup(func() {
			if err := flag.Value.Set(previous); err != nil {
				t.Error(err)
			}
			flag.Changed = changed
		})
	}
	previousStore := Store
	t.Cleanup(func() {
		RootCmd.SetArgs(nil)
		Store = previousStore
	})
	args := []string{"generate", "--path", note}
	if modelFlag != "" {
		args = append(args, "--model", modelFlag)
	}
	RootCmd.SetArgs(args)

	spinnerShown := make(chan struct{})
	requestedModel := make(chan string, 1)
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = syntheticGenerationTransport(func(req *http.Request) (*http.Response, error) {
		defer func() { _ = req.Body.Close() }()
		var payload ollama.OllamaRequest
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			return nil, err
		}
		if req.Method != http.MethodPost || !strings.Contains(payload.Prompt, source) {
			return nil, fmt.Errorf("unexpected model request: %s %+v", req.Method, payload)
		}
		requestedModel <- payload.Model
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

	runInTerminal(t, func() {
		if err := RootCmd.Execute(); err != nil {
			t.Fatal(err)
		}
	}, []terminalStep{
		{screen: "Generating flashcards", shown: spinnerShown},
		{screen: "Processed: " + note + " (1 flashcards generated)"},
	})
	select {
	case got := <-requestedModel:
		if got != wantModel {
			t.Errorf("requested model = %q, want %q", got, wantModel)
		}
	default:
		t.Fatal("no model request observed")
	}
	database, err := store.NewStore(filepath.Join(dataDir, "flashcards.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 || cards[0].File != note || cards[0].Question != "Which planet is red?" ||
		cards[0].Answer != "Mars." || cards[0].RevisitIn != 0 {
		t.Fatalf("got %#v, want the generated card due immediately", cards)
	}
}
