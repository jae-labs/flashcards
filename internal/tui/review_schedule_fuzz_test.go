package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jae-labs/flashcards/internal/store"
)

func FuzzReviewScheduleKeepsEachCardInterval(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4})    // Every displayed interval.
	f.Add([]byte{4, 0, 1, 0, 3}) // Incorrect answers between scheduled cards.
	f.Add([]byte{2, 5, 4, 1})    // Exit the menu without scheduling; later cards are untouched.
	f.Add([]byte{0})             // One incorrect card completes the session.
	f.Fuzz(func(t *testing.T, actions []byte) {
		const maxCards = 16
		if len(actions) == 0 {
			return
		}
		if len(actions) > maxCards {
			actions = actions[:maxCards]
		}

		// The displayed interval choices are 1, 3, 7 and 9 days; an
		// incorrect answer or an exit before selection must not schedule.
		choices := [...]struct {
			key  rune
			days int
		}{{'i', 0}, {'1', 1}, {'3', 3}, {'7', 7}, {'9', 9}, {'q', 0}}
		cards := make([]store.Flashcard, len(actions))
		model := NewReviewModel(cards)
		want := make([]int, len(cards))
		assertSchedule := func(stage string, current int) {
			t.Helper()
			for i, days := range want {
				if got := model.FlashcardRevisitIn(i); got != days {
					t.Fatalf("%s, reviewing card %d: card %d interval = %d, want %d", stage, current, i, got, days)
				}
			}
		}

		for i, action := range actions {
			choice := choices[int(action)%len(choices)]
			// A scheduling key cannot commit while the question is shown.
			model.Update(runeKey('1'))
			assertSchedule("before reveal", i)
			model.Update(tea.KeyMsg{Type: tea.KeyEnter})
			if choice.key != 'i' {
				model.Update(runeKey('c'))
				model.Update(runeKey('2')) // Not an advertised interval.
				assertSchedule("before valid selection", i)
			}
			model.Update(runeKey(choice.key))
			want[i] = choice.days
			assertSchedule("after decision", i)
			if choice.key == 'q' {
				break
			}
		}
	})
}
