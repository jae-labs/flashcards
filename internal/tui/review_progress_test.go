package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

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

func TestReviewCountdownFitsNarrowViewportAcrossCards(t *testing.T) {
	const viewportHeight = 24
	const narrowWidth = 32
	const wideWidth = 80
	const narrowCountdown = 28
	const firstQuestion = "First prompt"
	const secondQuestion = "Second prompt"
	model := NewReviewModel([]store.Flashcard{{Question: firstQuestion}, {Question: secondQuestion}})
	originalBarWidth := model.progress.Width
	assertPrompt := func(width, barWidth int, question string) {
		t.Helper()
		view := model.View()
		if got := lipgloss.Width(view); got != width {
			t.Errorf("rendered width = %d, want %d", got, width)
		}
		if !strings.Contains(view, question) || !strings.Contains(view, "q: Quit") {
			t.Errorf("prompt or controls missing in %q", view)
		}
		empty := string(model.progress.Empty)
		linesWithBar := 0
		for line := range strings.SplitSeq(view, "\n") {
			if count := strings.Count(line, empty); count != 0 {
				linesWithBar++
				if count != barWidth {
					t.Errorf("countdown width = %d, want %d", count, barWidth)
				}
			}
		}
		if linesWithBar != 1 {
			t.Errorf("countdown spans %d lines, want 1", linesWithBar)
		}
	}

	model.Update(tea.WindowSizeMsg{Width: wideWidth, Height: viewportHeight})
	assertPrompt(wideWidth, originalBarWidth, firstQuestion)
	model.Update(tea.WindowSizeMsg{Width: narrowWidth, Height: viewportHeight})
	assertPrompt(narrowWidth, narrowCountdown, firstQuestion)

	model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model.Update(runeKey('i'))
	assertPrompt(narrowWidth, narrowCountdown, secondQuestion)
	model.Update(tea.WindowSizeMsg{Width: wideWidth, Height: viewportHeight})
	assertPrompt(wideWidth, originalBarWidth, secondQuestion)
}
