package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jae-labs/flashcards/internal/store"
)

func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestAdminKeyboardNavigationAndReset(t *testing.T) {
	database, err := store.NewStore(filepath.Join(t.TempDir(), "cards.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	for i := range 3 {
		card := store.Flashcard{
			File: "notes.md", Question: fmt.Sprintf("Question %d", i+1),
			Answer: "Answer", RevisitIn: i + 1,
		}
		if err := database.InsertFlashcard(card); err != nil {
			t.Fatal(err)
		}
	}
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	model := NewAdminModel(database, cards)
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	for _, event := range []struct {
		key  tea.KeyType
		want int
	}{
		{tea.KeyPgDown, 2},
		{tea.KeyPgUp, 0},
		{tea.KeyDown, 1},
	} {
		model.Update(tea.KeyMsg{Type: event.key})
		if model.selected != event.want {
			t.Fatalf("key %v selected row %d, want %d", event.key, model.selected, event.want)
		}
	}
	model.Update(runeKey('c'))
	model.Update(runeKey('Q'))
	if model.view != adminCreate || model.questionInput.Value() != "Q" {
		t.Errorf("create form did not accept typing; view %v, question %q", model.view, model.questionInput.Value())
	}
	model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model.Update(runeKey('e'))
	if model.view != adminEdit || model.questionInput.Value() != cards[1].Question {
		t.Errorf("edit form did not load selected card; view %v, question %q", model.view, model.questionInput.Value())
	}
	model.revisitInput.SetValue("oops")
	model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if model.view != adminEdit || model.status.Error != "invalid days" {
		t.Errorf("bad interval should leave the edit form open: view %v, error %q", model.view, model.status.Error)
	}
	model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model.Update(runeKey('d'))
	model.Update(runeKey('n'))
	if model.view != adminList || len(model.flashcards) != len(cards) {
		t.Errorf("canceling delete should preserve the cards; view %v, cards %d", model.view, len(model.flashcards))
	}
	model.Update(runeKey('b'))
	model.Update(runeKey('y'))
	if model.view != adminList || model.status.Success == "" {
		t.Errorf("expected successful bulk reset; view %v, status %#v", model.view, model.status)
	}
	saved, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != len(cards) {
		t.Fatalf("bulk reset changed card count: got %d, want %d", len(saved), len(cards))
	}
	for _, card := range saved {
		if card.RevisitIn != 0 {
			t.Errorf("card %d still has review interval %d", card.ID, card.RevisitIn)
		}
	}
}

func TestAdminReportsClosedDatabaseWithoutClaimingSuccess(t *testing.T) {
	database, err := store.NewStore(filepath.Join(t.TempDir(), "cards.db"))
	if err != nil {
		t.Fatal(err)
	}
	database.Close()
	cards := []store.Flashcard{{ID: 1, Question: "Question", Answer: "Answer", RevisitIn: 3}}
	for _, tc := range []struct {
		name       string
		choose     rune
		confirm    tea.KeyMsg
		remainView adminView
	}{
		{"create", 'c', tea.KeyMsg{Type: tea.KeyEnter}, adminCreate},
		{"edit", 'e', tea.KeyMsg{Type: tea.KeyEnter}, adminEdit},
		{"delete", 'd', runeKey('y'), adminConfirmDelete},
		{"reset", 'b', runeKey('y'), adminList},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := NewAdminModel(database, cards)
			model.Update(runeKey(tc.choose))
			model.revisitInput.SetValue("1")
			model.Update(tc.confirm)
			if model.view != tc.remainView || !strings.Contains(model.status.Error, "database is closed") ||
				model.status.Success != "" {
				t.Errorf("expected error without success; view %v, status %#v", model.view, model.status)
			}
		})
	}
	model := NewAdminModel(database, cards)
	model.reload()
	if !strings.Contains(model.status.Error, "database is closed") || len(model.flashcards) != len(cards) {
		t.Errorf("reload error should preserve cards; result %#v", model.status)
	}
}

func TestFileSelectorShowsSelectedFilesAndScrollsLongPaths(t *testing.T) {
	longPath := strings.Repeat("nested/", 10) + "final-file.md"
	files := []string{"a.md", "b.md", "c.md", "d.md", "e.md", "f.md", "g.md", "h.md", "i.md", longPath}
	model := NewFileSelectorModel(files)
	model.Update(tea.WindowSizeMsg{Width: 33, Height: 13})
	model.Update(tea.KeyMsg{Type: tea.KeySpace})

	view := model.View()
	for _, want := range []string{"☑", "Selected: 10 file(s)", "Showing 1-6 of 11 files"} {
		if !strings.Contains(view, want) {
			t.Errorf("initial selection missing %q:\n%s", want, view)
		}
	}
	for range files {
		model.Update(tea.KeyMsg{Type: tea.KeyDown})
	}
	view = model.View()
	if !strings.Contains(view, "Showing 6-11 of 11 files") ||
		!strings.Contains(view, "final-file.md") || !strings.Contains(view, "...") ||
		strings.Contains(view, longPath) {
		t.Errorf("expected the last selected file to scroll into view with a shortened path:\n%s", view)
	}
}
