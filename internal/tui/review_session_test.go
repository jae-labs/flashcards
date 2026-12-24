package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestReviewSessionHidesAnswersAndReportsResults(t *testing.T) {
	const (
		firstQuestion  = "What metal has the symbol Ag?"
		firstAnswer    = "Silver"
		secondQuestion = "What shape has four equal sides and four right angles?"
		secondAnswer   = "Square"
	)
	model := NewReviewModel([]store.Flashcard{
		{Question: firstQuestion, Answer: firstAnswer},
		{Question: secondQuestion, Answer: secondAnswer},
	})
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 25})

	assertScreen := func(step string, visible, hidden []string) {
		t.Helper()
		screen := model.View().Content
		for _, want := range visible {
			if !strings.Contains(screen, want) {
				t.Errorf("%s: screen missing %q", step, want)
			}
		}
		for _, unwanted := range hidden {
			if strings.Contains(screen, unwanted) {
				t.Errorf("%s: screen leaked %q", step, unwanted)
			}
		}
	}

	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	assertScreen("before revealing the first answer", []string{firstQuestion, "1/2"}, []string{firstAnswer, secondAnswer})
	model.Update(enter)
	assertScreen("after revealing the first answer", []string{firstAnswer, "Answer:"}, []string{secondAnswer})

	model.Update(runeKey('c'))
	assertScreen("after marking the first answer correct", []string{"Revisit in (days)"}, nil)
	model.Update(runeKey('3'))
	assertScreen("before revealing the second answer", []string{secondQuestion, "2/2", "✅ 1", "❌ 0"}, []string{secondAnswer, firstAnswer})
	if !model.FlashcardWasCorrect(0) || model.FlashcardRevisitIn(0) != 3 {
		t.Error("first card should be correct and due in three days")
	}

	model.Update(enter)
	assertScreen("after revealing the second answer", []string{secondAnswer, "Answer:"}, nil)
	model.Update(runeKey('i'))
	assertScreen("after finishing the session", []string{"2/2", "✅ 1", "❌ 1"}, []string{firstAnswer, secondAnswer})
	if model.FlashcardWasCorrect(1) || model.FlashcardRevisitIn(1) != 0 {
		t.Error("second card should be incorrect with no positive revisit interval")
	}
}
