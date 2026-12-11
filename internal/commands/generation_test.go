package commands

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jae-labs/flashcards/internal/store"
)

type syntheticGenerationTransport func(*http.Request) (*http.Response, error)

func (f syntheticGenerationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGenerationReportsResultAndPersistsCards(t *testing.T) {
	const url = "http://localhost:11434/api/generate"
	const note = "planets.md"
	const question = "Which planet is red?"
	const answer = "Mars."

	for _, tc := range []struct {
		name, response, want string
		status               int
		wantCards            []store.Flashcard
	}{
		{
			name: "model response saves a due card", status: http.StatusOK,
			response:  `{"response":"Q: Which planet is red?\nA: Mars.","done":true}`,
			want:      "Processed: planets.md (1 flashcards generated)",
			wantCards: []store.Flashcard{{File: note, Question: question, Answer: answer}},
		},
		{
			name: "unusable model response saves nothing", status: http.StatusOK,
			response: `{"response":"No pairs","done":true}`,
			want:     "No flashcards inserted for: planets.md",
		},
		{
			name: "model error reaches the terminal", status: http.StatusServiceUnavailable,
			want: "Ollama error: unexpected status code: 503",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			database := useTestStore(t)
			transport := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = transport })
			http.DefaultTransport = syntheticGenerationTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.String() != url {
					return nil, fmt.Errorf("unexpected model URL: %s", req.URL)
				}
				return &http.Response{
					StatusCode: tc.status,
					Body:       io.NopCloser(strings.NewReader(tc.response)),
				}, nil
			})

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			program := tea.NewProgram(spinnerModel{
				spinner: spinner.New(),
				generate: func() tea.Msg {
					return generateFlashcards(ctx, database, "test-model", url, "# Planet notes", note)
				},
			}, tea.WithContext(ctx), tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
			final, err := program.Run()
			if err != nil {
				t.Fatal(err)
			}
			result, ok := final.(spinnerModel)
			if !ok || !result.done || result.msg != tc.want {
				t.Fatalf("terminal ended with %#v, want result %q", final, tc.want)
			}

			cards, err := database.GetAllFlashcards()
			if err != nil {
				t.Fatal(err)
			}
			for i := range cards {
				cards[i].ID = 0 // The autoincremented ID is not a behavior under test.
			}
			if !slices.Equal(cards, tc.wantCards) {
				t.Errorf("got %#v, want %#v", cards, tc.wantCards)
			}
		})
	}
}
