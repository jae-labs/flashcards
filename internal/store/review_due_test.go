package store

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const reviewDay = 24 * time.Hour

func TestPersistedReviewScheduleBecomesDueAtDeadline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "review.db")
	db, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	at := time.Date(2040, time.March, 9, 17, 0, 0, 0, time.UTC)
	now := at
	db.now = func() time.Time { return now }
	selected := Flashcard{File: testFileOne, Question: questionOneDB, Answer: answerOneDB}
	other := Flashcard{File: testFileTwo, Question: questionTwoDB, Answer: answerTwo}
	if err := db.InsertFlashcard(selected); err != nil {
		t.Fatal(err)
	}
	if err := db.InsertFlashcard(other); err != nil {
		t.Fatal(err)
	}
	due, err := db.GetFlashcardsForReviewByFiles([]string{selected.File})
	if err != nil || len(due) != 1 {
		t.Fatalf("new card not due: cards = %#v, error = %v", due, err)
	}
	selected = due[0]
	selected.RevisitIn = 1
	if err := db.UpdateFlashcard(selected); err != nil {
		t.Fatal(err)
	}
	db.Close()
	db, err = NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	db.now = func() time.Time { return now }

	for _, tc := range []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "before", now: at.Add(reviewDay - time.Second)},
		{name: "exact", now: at.Add(reviewDay), want: true},
		{name: "after", now: at.Add(reviewDay + time.Second), want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now = tc.now
			all, err := db.GetFlashcardsForReview()
			if err != nil {
				t.Fatal(err)
			}
			byFile, err := db.GetFlashcardsForReviewByFiles([]string{selected.File})
			if err != nil {
				t.Fatal(err)
			}
			wantAll := []string{other.Question}
			var wantSelected []Flashcard
			if tc.want {
				wantAll = []string{selected.Question, other.Question}
				wantSelected = []Flashcard{selected}
			}
			gotAll := make([]string, 0, len(all))
			for _, card := range all {
				gotAll = append(gotAll, card.Question)
			}
			if !slices.Equal(gotAll, wantAll) || !slices.Equal(byFile, wantSelected) {
				t.Fatalf("all = %v, selected = %#v; want %v and %#v", gotAll, byFile, wantAll, wantSelected)
			}
		})
	}
}

func TestReviewMigrationKeepsLegacyIntervalsWithoutGuessingDeadlines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	legacy, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Exec(`CREATE TABLE flashcards (
		id INTEGER PRIMARY KEY AUTOINCREMENT, file TEXT NOT NULL, question TEXT NOT NULL,
		answer TEXT NOT NULL, revisitin INTEGER DEFAULT 0, created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP);
		INSERT INTO flashcards (file, question, answer, revisitin, updated_at) VALUES
		('legacy.md', 'Old scheduled card', 'A', 1, '2000-01-01 00:00:00'),
		('legacy.md', 'Old due card', 'B', 0, '2000-01-01 00:00:00');`)
	_ = legacy.Close()
	if err != nil {
		t.Fatal(err)
	}

	db, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	db.now = func() time.Time { return time.Date(2040, time.January, 1, 0, 0, 0, 0, time.UTC) }
	due, err := db.GetFlashcardsForReview()
	if err != nil || len(due) != 1 || due[0].Question != "Old due card" {
		t.Fatalf("eligible legacy cards = %#v, %v; want only the formerly due card", due, err)
	}
	var interval int
	var deadline sql.NullInt64
	err = db.DB.QueryRow("SELECT revisitin, review_due_at FROM flashcards WHERE id = 1").Scan(&interval, &deadline)
	if err != nil || interval != 1 || deadline.Valid {
		t.Fatalf("legacy interval = %d, deadline = %#v, error = %v; want original interval without deadline", interval, deadline, err)
	}
}

func TestAdminEditDoesNotRestartUnchangedInterval(t *testing.T) {
	db := setupTestDB(t)
	t.Cleanup(db.Close)
	at := time.Date(2040, time.March, 9, 17, 0, 0, 0, time.UTC)
	now := at
	db.now = func() time.Time { return now }
	if err := db.InsertFlashcard(Flashcard{File: testFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 1}); err != nil {
		t.Fatal(err)
	}
	cards, err := db.GetAllFlashcards()
	if err != nil || len(cards) != 1 {
		t.Fatalf("list after insert = %#v, %v", cards, err)
	}
	card := cards[0]
	now = at.Add(reviewDay - time.Second)
	card.Answer = "Updated answer"
	if err := db.UpdateFlashcardFull(card); err != nil {
		t.Fatal(err)
	}
	assertDue := func(want bool) {
		t.Helper()
		due, err := db.GetFlashcardsForReview()
		if err != nil || (want && !slices.Equal(due, []Flashcard{card})) || (!want && len(due) != 0) {
			t.Fatalf("due = %#v, error = %v; want card due = %t", due, err, want)
		}
	}
	assertDue(false)
	now = at.Add(reviewDay)
	assertDue(true)
	card.RevisitIn = 2
	if err := db.UpdateFlashcardFull(card); err != nil {
		t.Fatal(err)
	}
	assertDue(false)
	now = at.Add(3 * reviewDay)
	assertDue(true)
	card.RevisitIn = 0
	if err := db.UpdateFlashcard(card); err != nil {
		t.Fatal(err)
	}
	assertDue(true)
}
