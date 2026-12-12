package store

import (
	"strings"
	"testing"
)

func TestClosedStoreReportsReadErrors(t *testing.T) {
	database := setupTestDB(t)
	database.Close()

	t.Run("due cards", func(t *testing.T) {
		cards, err := database.GetFlashcardsForReview()
		if cards != nil || err == nil || !strings.Contains(err.Error(), "failed to query flashcards for review") {
			t.Fatalf("GetFlashcardsForReview() = (%v, %v); want contextual query error", cards, err)
		}
	})
	t.Run("due cards in selected files", func(t *testing.T) {
		cards, err := database.GetFlashcardsForReviewByFiles([]string{testFileOne})
		if cards != nil || err == nil || !strings.Contains(err.Error(), "failed to query flashcards for review by files") {
			t.Fatalf("GetFlashcardsForReviewByFiles() = (%v, %v); want contextual query error", cards, err)
		}
	})
	t.Run("files", func(t *testing.T) {
		files, err := database.GetUniqueFiles()
		if files != nil || err == nil || !strings.Contains(err.Error(), "failed to query unique files") {
			t.Fatalf("GetUniqueFiles() = (%v, %v); want contextual query error", files, err)
		}
	})
	t.Run("all cards", func(t *testing.T) {
		cards, err := database.GetAllFlashcards()
		if cards != nil || err == nil {
			t.Fatalf("GetAllFlashcards() = (%v, %v); want query error", cards, err)
		}
	})
	t.Run("processing status", func(t *testing.T) {
		processed, err := database.IsFileProcessed(testFileOne)
		if processed || err == nil {
			t.Fatalf("IsFileProcessed() = (%v, %v); want false and query error", processed, err)
		}
	})
}

func TestReadRejectsFractionalReviewInterval(t *testing.T) {
	database := setupTestDB(t)
	t.Cleanup(database.Close)
	if _, err := database.DB.Exec(
		"INSERT INTO flashcards (file, question, answer, revisitin) VALUES (?, ?, ?, ?)",
		testFileOne, questionOneDB, answerOneDB, -0.5,
	); err != nil {
		t.Fatalf("insert malformed review interval into test database: %v", err)
	}

	cases := []struct {
		name string
		read func() ([]Flashcard, error)
	}{
		{"all", database.GetAllFlashcards},
		{"due", database.GetFlashcardsForReview},
		{"due by file", func() ([]Flashcard, error) {
			return database.GetFlashcardsForReviewByFiles([]string{testFileOne})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cards, err := tc.read()
			if cards != nil || err == nil {
				t.Fatalf("read returned (%v, %v); want no cards and a scan error for fractional interval", cards, err)
			}
		})
	}
}

func TestListCardsRejectsPartialResultsWhenSQLiteIterationFails(t *testing.T) {
	database := setupTestDB(t)
	t.Cleanup(database.Close)
	// The first row is readable, but SQLite cannot evaluate the second
	// row's answer. This fails during iteration, not when scanning values.
	if _, err := database.DB.Exec(`INSERT INTO flashcards (file, question, answer, revisitin)
		VALUES ('fixture.md', 'First', 'Readable', 0), ('fixture.md', 'Second', 'Invalid', 1);
		ALTER TABLE flashcards RENAME TO fixture_cards;
		CREATE VIEW flashcards AS
			SELECT id, file, question, revisitin,
			       CASE WHEN revisitin = 1 THEN abs(-9223372036854775808) ELSE answer END AS answer
			FROM fixture_cards;`); err != nil {
		t.Fatal(err)
	}

	cards, err := database.GetAllFlashcards()
	if cards != nil || err == nil || !strings.Contains(err.Error(), "integer overflow") {
		t.Fatalf("GetAllFlashcards() = (%#v, %v); want no partial cards and the SQLite error", cards, err)
	}
}
