package tui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/timer"
	tea "charm.land/bubbletea/v2"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestReviewTimeoutKeepsPendingSchedule(t *testing.T) {
	model := NewReviewModel([]store.Flashcard{{Question: "Which planet is red?", Answer: "Mars."}})
	id := model.timer.ID()
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.Update(runeKey('c'))

	model.Update(timer.TimeoutMsg{ID: id})
	if !strings.Contains(model.View().Content, "Revisit in (days)") {
		t.Error("timeout dismissed the schedule menu after the answer was marked correct")
	}

	model.Update(runeKey('7'))
	if got := model.FlashcardRevisitIn(0); got != 7 {
		t.Errorf("revisit interval = %d, want the selected 7 days", got)
	}
}

func TestReviewTimeoutRevealsOnlyTheCurrentCard(t *testing.T) {
	model := NewReviewModel([]store.Flashcard{
		{Question: "Which planet is red?", Answer: "Mars."},
		{Question: "What do mammals breathe?", Answer: "Oxygen."},
	})
	previousID := model.timer.ID()
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	model.Update(runeKey('i'))

	model.Update(timer.TimeoutMsg{ID: previousID})
	if screen := model.View().Content; !strings.Contains(screen, "What do mammals breathe?") || strings.Contains(screen, "Oxygen.") {
		t.Errorf("a previous card's timeout should leave the current question visible: %q", screen)
	}

	model.Update(timer.TimeoutMsg{ID: model.timer.ID()})
	if screen := model.View().Content; !strings.Contains(screen, "Oxygen.") {
		t.Errorf("the current question's timeout should reveal its answer: %q", screen)
	}
}
