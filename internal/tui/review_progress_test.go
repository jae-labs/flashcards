package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jae-labs/flashcards/internal/store"
)

func TestReviewCountdownRemainsVisibleAcrossCards(t *testing.T) {
	const viewportHeight = 24
	const narrowWidth = 32
	const wideWidth = 80
	const firstQuestion = "First prompt"
	const secondQuestion = "Second prompt"
	model := NewReviewModel([]store.Flashcard{{Question: firstQuestion}, {Question: secondQuestion}})
	assertPrompt := func(question string) {
		t.Helper()
		view := model.View().Content
		for _, want := range []string{question, "q: Quit", string(model.progress.Empty)} {
			if !strings.Contains(view, want) {
				t.Errorf("prompt, controls or countdown %q missing in %q", want, view)
			}
		}
	}

	model.Update(tea.WindowSizeMsg{Width: wideWidth, Height: viewportHeight})
	assertPrompt(firstQuestion)
	model.Update(tea.WindowSizeMsg{Width: narrowWidth, Height: viewportHeight})
	assertPrompt(firstQuestion)

	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.Update(runeKey('i'))
	assertPrompt(secondQuestion)
	model.Update(tea.WindowSizeMsg{Width: wideWidth, Height: viewportHeight})
	assertPrompt(secondQuestion)
}
