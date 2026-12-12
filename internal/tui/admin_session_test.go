package tui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jae-labs/flashcards/internal/store"
	"github.com/jae-labs/flashcards/internal/tui/layout"
)

const manualCatalogFile = "manual"

func TestAdminSessionCreatesAndDeletesOnlyTheSelectedCard(t *testing.T) {
	database, err := store.NewStore(filepath.Join(t.TempDir(), "cards.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	model := NewAdminModel(database, nil)
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 25})
	requireScreen := func(want string) {
		t.Helper()
		if screen := model.View(); !strings.Contains(screen, want) {
			t.Fatalf("screen missing %q:\n%s", want, screen)
		}
	}
	storedCards := func() []store.Flashcard {
		t.Helper()
		cards, err := database.GetAllFlashcards()
		if err != nil {
			t.Fatal(err)
		}
		return cards
	}

	for _, key := range "edb" {
		model.Update(runeKey(key))
		requireScreen("No flashcards. Press 'c' to create.")
	}
	if cards := storedCards(); len(cards) != 0 {
		t.Fatalf("actions on an empty deck created rows: %+v", cards)
	}

	tab := tea.KeyMsg{Type: tea.KeyTab}
	enter := tea.KeyMsg{Type: tea.KeyEnter}
	typeText := func(value string) {
		model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(value)})
	}
	create := func(question, answer, days string) {
		t.Helper()
		model.Update(runeKey('c'))
		typeText(question)
		model.Update(tab)
		typeText(answer)
		model.Update(tab)
		typeText(days)
		model.Update(enter)
		requireScreen("Flashcard created")
	}

	create("Lowest planet orbit?", "Mercury", "1")
	create("Largest planet?", "Jupiter", "7")
	cards := storedCards()
	if len(cards) != 2 {
		t.Fatalf("two creates yielded %d rows: %+v", len(cards), cards)
	}
	want := []store.Flashcard{
		{ID: cards[0].ID, File: manualCatalogFile, Question: "Lowest planet orbit?", Answer: "Mercury", RevisitIn: 1},
		{ID: cards[1].ID, File: manualCatalogFile, Question: "Largest planet?", Answer: "Jupiter", RevisitIn: 7},
	}
	if !slices.Equal(cards, want) {
		t.Fatalf("saved cards = %+v; want %+v", cards, want)
	}

	model.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	model.Update(runeKey('d'))
	requireScreen(fmt.Sprintf("Delete Flashcard ID %d?", cards[1].ID))
	model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if got := storedCards(); !slices.Equal(got, cards) {
		t.Fatalf("canceling delete changed the deck: %+v", got)
	}
	model.Update(runeKey('d'))
	model.Update(runeKey('y'))
	requireScreen(fmt.Sprintf("Deleted flashcard %d", cards[1].ID))

	if got := storedCards(); !slices.Equal(got, cards[:1]) {
		t.Fatalf("deleting the selected card must preserve the other card: %+v", got)
	}
}

func TestAdminReloadReportsReadFailureAndCanRecover(t *testing.T) {
	database, err := store.NewStore(filepath.Join(t.TempDir(), "cards.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	initial := store.Flashcard{File: manualCatalogFile, Question: "Largest ocean?", Answer: "Pacific"}
	if err := database.InsertFlashcard(initial); err != nil {
		t.Fatal(err)
	}
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	model := NewAdminModel(database, cards)
	model.Update(tea.WindowSizeMsg{Width: 100, Height: 25})

	if _, err := database.DB.Exec("ALTER TABLE flashcards RENAME TO unavailable_cards"); err != nil {
		t.Fatal(err)
	}
	model.Update(runeKey('r'))
	failed := model.View()
	if !strings.Contains(failed, "no such table: flashcards") || strings.Contains(failed, "Table refreshed") {
		t.Errorf("failed refresh must report the database error instead of success: %q", failed)
	}
	if !strings.Contains(failed, initial.Question) {
		t.Fatal("failed refresh discarded the previous card")
	}

	if _, err := database.DB.Exec("ALTER TABLE unavailable_cards RENAME TO flashcards"); err != nil {
		t.Fatal(err)
	}
	next := store.Flashcard{File: manualCatalogFile, Question: "Smallest ocean?", Answer: "Arctic"}
	if err := database.InsertFlashcard(next); err != nil {
		t.Fatal(err)
	}
	model.Update(runeKey('r'))
	recovered := model.View()
	if !strings.Contains(recovered, "Table refreshed") || strings.Contains(recovered, "no such table") ||
		!strings.Contains(recovered, initial.Question) || !strings.Contains(recovered, next.Question) {
		t.Fatalf("recovered refresh should show success and both cards: %q", recovered)
	}
}

func TestAdminViewFitsUnicodeTextByTerminalColumns(t *testing.T) {
	database, err := store.NewStore(filepath.Join(t.TempDir(), "cards.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)

	const terminalWidth = 100
	_, questionWidth, answerWidth, _ := layout.CalculateTableColumnWidths(layout.CalculateContentWidth(terminalWidth))
	question := strings.Repeat("é", questionWidth-1) + "?"
	answer := strings.Repeat("界", answerWidth) + "UNSHOWN"
	wantAnswer := strings.Repeat("界", (answerWidth-1)/2) + "…"

	card := store.Flashcard{File: manualCatalogFile, Question: question, Answer: answer}
	if err := database.InsertFlashcard(card); err != nil {
		t.Fatal(err)
	}
	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	model := NewAdminModel(database, cards)
	model.Update(tea.WindowSizeMsg{Width: terminalWidth, Height: 25})
	screen := model.View()

	if !utf8.ValidString(screen) || strings.ContainsRune(screen, utf8.RuneError) {
		t.Error("table rendering corrupted a character")
	}
	if !strings.Contains(screen, question) {
		t.Errorf("question fits its terminal columns but was clipped: %q", screen)
	}
	if !strings.Contains(screen, wantAnswer) || strings.Contains(screen, "UNSHOWN") {
		t.Errorf("wide answer must clip at the terminal column and retain the ellipsis: %q", screen)
	}
}
