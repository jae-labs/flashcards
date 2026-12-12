package commands

import (
	"slices"
	"testing"

	"github.com/jae-labs/flashcards/internal/store"
)

func TestAdminCancelsDeletionAndQuitsWithoutChanges(t *testing.T) {
	database := useTestStore(t)
	card := store.Flashcard{
		File: testScienceDeck, Question: testTidesQuestion, Answer: testTidesAnswer, RevisitIn: 3,
	}
	if err := database.InsertFlashcard(card); err != nil {
		t.Fatal(err)
	}
	before, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}

	runInTerminal(t, func() { AdminCmd.Run(AdminCmd, nil) }, []terminalStep{
		{screen: card.Question},
		{screen: card.Answer},
		{screen: "3 days", keys: "d"},
		{screen: "Delete Flashcard ID", keys: "n"},
		{screen: card.Question, keys: "q"},
	})

	after, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(before, after) {
		t.Fatalf("quitting admin changed cards: before %#v, after %#v", before, after)
	}
}

func TestReviewReportsScheduleWriteFailureAndLeavesCardDue(t *testing.T) {
	database := useTestStore(t)
	card := store.Flashcard{File: testScienceDeck, Question: testTidesQuestion, Answer: testTidesAnswer}
	if err := database.InsertFlashcard(card); err != nil {
		t.Fatal(err)
	}
	// Reject updates inside this temporary database without changing the app.
	if _, err := database.DB.Exec(`CREATE TRIGGER reject_reschedule BEFORE UPDATE ON flashcards
		BEGIN SELECT RAISE(ABORT, 'fixture: write unavailable'); END;`); err != nil {
		t.Fatal(err)
	}

	runInTerminal(t, func() { ReviewCmd.Run(ReviewCmd, nil) }, []terminalStep{
		{screen: testPickerScreen, keys: testChooseAllKeys},
		{screen: card.Question, keys: "\r"},
		{screen: card.Answer, keys: "c"},
		{screen: "Revisit in (days)", keys: "7"},
		{screen: "✅ 1", keys: "q"},
		{screen: "DB update error:"},
		{screen: "fixture: write unavailable"},
	})

	due, err := database.GetFlashcardsForReviewByFiles([]string{card.File})
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || due[0].Question != card.Question || due[0].RevisitIn != 0 {
		t.Fatalf("expected the original card to remain due, got %#v", due)
	}
}

func TestReviewReportsUnreadableDeckAfterSelection(t *testing.T) {
	database := useTestStore(t)
	// Model an incomplete database that can list decks but cannot read cards.
	if _, err := database.DB.Exec(`DROP TABLE flashcards;
		CREATE TABLE flashcards (file TEXT NOT NULL);
		INSERT INTO flashcards VALUES ('science.md');`); err != nil {
		t.Fatal(err)
	}
	runInTerminal(t, func() { ReviewCmd.Run(ReviewCmd, nil) }, []terminalStep{
		{screen: testScienceDeck, keys: testChooseAllKeys},
		{screen: "DB query error:"},
	})
}
