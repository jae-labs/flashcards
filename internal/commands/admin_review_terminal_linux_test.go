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

func TestReviewKeepsFailedCardDueAndSavesLaterSchedule(t *testing.T) {
	database := useTestStore(t)
	first := store.Flashcard{File: testScienceDeck, Question: testTidesQuestion, Answer: testTidesAnswer}
	second := store.Flashcard{File: testScienceDeck, Question: "Which planet has rings?", Answer: "Saturn."}
	for _, card := range []store.Flashcard{first, second} {
		if err := database.InsertFlashcard(card); err != nil {
			t.Fatal(err)
		}
	}
	// Fail only the seven-day edit. Saving the second card must still work
	// after the first write has been rejected by this temporary database.
	if _, err := database.DB.Exec(`CREATE TRIGGER reject_reschedule BEFORE UPDATE ON flashcards
		WHEN NEW.revisitin = 7
		BEGIN SELECT RAISE(ABORT, 'fixture: write unavailable'); END;`); err != nil {
		t.Fatal(err)
	}

	runInTerminal(t, func() { ReviewCmd.Run(ReviewCmd, nil) }, []terminalStep{
		{screen: testPickerScreen, keys: testChooseAllKeys},
		{screen: first.Question, keys: "\r"},
		{screen: first.Answer, keys: "c"},
		{screen: testRevisitScreen, keys: "7"},
		{screen: second.Question, keys: "\r"},
		{screen: second.Answer, keys: "c"},
		{screen: testRevisitScreen, keys: "3"},
		{screen: "✅ 2", keys: "q"},
		{screen: "DB update error:"},
		{screen: "fixture: write unavailable"},
	})

	cards, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	second.RevisitIn = 3
	if len(cards) != 2 {
		t.Fatalf("got %d saved cards, want exactly 2", len(cards))
	}
	first.ID, second.ID = cards[0].ID, cards[1].ID
	if !slices.Equal(cards, []store.Flashcard{first, second}) {
		t.Fatalf("saved cards = %#v; want failed first card unchanged and second scheduled in three days", cards)
	}

	due, err := database.GetFlashcardsForReviewByFiles([]string{testScienceDeck})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(due, []store.Flashcard{first}) {
		t.Fatalf("due cards = %#v; want only the card whose write failed", due)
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
