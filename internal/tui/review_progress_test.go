package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestReviewProgressIgnoresFrameFromPreviousCard(t *testing.T) {
	model := NewReviewModel([]store.Flashcard{{Question: "First question"}, {Question: "Second question"}})
	animationCmd := func() tea.Cmd {
		t.Helper()
		model.startTime = time.Now().Add(-model.duration / 2)
		_, tick := model.Update(timer.TickMsg{ID: model.timer.ID()})
		if tick == nil {
			t.Fatal("timer tick did not schedule an animation frame")
		}
		batch, ok := tick().(tea.BatchMsg)
		if !ok || len(batch) == 0 {
			t.Fatal("timer tick did not return the progress and timer commands")
		}
		return batch[0]
	}
	stale := animationCmd()
	model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model.Update(runeKey('i'))
	current := animationCmd()

	// Deliver an old callback after the next card has reset and started its
	// own animation, just as a delayed asynchronous frame can arrive.
	if frame, ok := stale().(progress.FrameMsg); !ok {
		t.Fatal("previous card did not produce a progress frame")
	} else if _, next := model.Update(frame); next != nil {
		t.Error("previous card's frame continued the current card's animation")
	}
	if frame, ok := current().(progress.FrameMsg); !ok {
		t.Fatal("current card did not produce a progress frame")
	} else if _, next := model.Update(frame); next == nil {
		t.Error("current card's frame stopped its own animation")
	}
}
