package store

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const (
	testFileOne         = "/test/1.md"
	testFileTwo         = "/test/2.md"
	testFileThree       = "/test/3.md"
	testReviewFileOne   = "/test/file1.md"
	testReviewFileTwo   = "/test/file2.md"
	testReviewFileThree = "/test/file3.md"
	questionOneDB       = "Q1"
	questionTwoDB       = "Q2"
	questionThreeDB     = "Q3"
	answerOneDB         = "A1"
	answerTwo           = "A2"
	answerThree         = "A3"
)

func TestNewStore(t *testing.T) {
	// Create a temporary database file
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	defer store.Close()

	// Check if database file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("Database file was not created")
	}
}

func TestInsertFlashcard(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	flashcard := Flashcard{
		File:      "/test/file.md",
		Question:  "What is 2+2?",
		Answer:    "4",
		RevisitIn: 0,
	}

	err := store.InsertFlashcard(flashcard)
	if err != nil {
		t.Errorf("InsertFlashcard() error = %v", err)
	}

	// Verify the flashcard was inserted
	cards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if len(cards) != 1 {
		t.Errorf("Expected 1 flashcard, got %d", len(cards))
	}

	if cards[0].Question != flashcard.Question {
		t.Errorf("Expected question '%s', got '%s'", flashcard.Question, cards[0].Question)
	}
}

func TestGetFlashcardsForReview(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	// Insert test flashcards
	flashcards := []Flashcard{
		{File: testFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: -1},    // Due
		{File: testFileTwo, Question: questionTwoDB, Answer: answerTwo, RevisitIn: 5},       // Not due
		{File: testFileThree, Question: questionThreeDB, Answer: answerThree, RevisitIn: 0}, // Due
	}

	for _, fc := range flashcards {
		err := store.InsertFlashcard(fc)
		if err != nil {
			t.Fatalf("InsertFlashcard() error = %v", err)
		}
	}

	// Get flashcards for review
	dueCards, err := store.GetFlashcardsForReview()
	if err != nil {
		t.Fatalf("GetFlashcardsForReview() error = %v", err)
	}

	if len(dueCards) != 2 {
		t.Errorf("Expected 2 flashcards due for review, got %d", len(dueCards))
	}
}

func TestUpdateFlashcard(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	// Insert a flashcard
	fc := Flashcard{File: testFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 0}
	err := store.InsertFlashcard(fc)
	if err != nil {
		t.Fatalf("InsertFlashcard() error = %v", err)
	}

	// Get the inserted flashcard
	cards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if len(cards) != 1 {
		t.Fatalf("Expected 1 flashcard, got %d", len(cards))
	}

	// Update the flashcard
	cards[0].RevisitIn = 5
	err = store.UpdateFlashcard(cards[0])
	if err != nil {
		t.Errorf("UpdateFlashcard() error = %v", err)
	}

	// Verify the update
	updatedCards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if updatedCards[0].RevisitIn != 5 {
		t.Errorf("Expected RevisitIn 5, got %d", updatedCards[0].RevisitIn)
	}
}

func TestDeleteFlashcard(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	// Insert a flashcard
	fc := Flashcard{File: testFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 0}
	err := store.InsertFlashcard(fc)
	if err != nil {
		t.Fatalf("InsertFlashcard() error = %v", err)
	}

	// Get the inserted flashcard ID
	cards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if len(cards) != 1 {
		t.Fatalf("Expected 1 flashcard, got %d", len(cards))
	}

	id := cards[0].ID

	// Delete the flashcard
	err = store.DeleteFlashcard(id)
	if err != nil {
		t.Errorf("DeleteFlashcard() error = %v", err)
	}

	// Verify the deletion
	remainingCards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if len(remainingCards) != 0 {
		t.Errorf("Expected 0 flashcards after deletion, got %d", len(remainingCards))
	}
}

func TestIsFileProcessed(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	filePath := "/test/file.md"

	// Check before processing
	processed, err := store.IsFileProcessed(filePath)
	if err != nil {
		t.Fatalf("IsFileProcessed() error = %v", err)
	}

	if processed {
		t.Error("Expected file to be unprocessed initially")
	}

	// Insert a flashcard from the file
	fc := Flashcard{File: filePath, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 0}
	err = store.InsertFlashcard(fc)
	if err != nil {
		t.Fatalf("InsertFlashcard() error = %v", err)
	}

	// Check after processing
	processed, err = store.IsFileProcessed(filePath)
	if err != nil {
		t.Fatalf("IsFileProcessed() error = %v", err)
	}

	if !processed {
		t.Error("Expected file to be processed after insertion")
	}
}

func TestUpdateFlashcardFull(t *testing.T) {
	db := setupTestDB(t)
	t.Cleanup(db.Close)

	first := Flashcard{File: testFileOne, Question: questionOneDB, Answer: answerOneDB}
	second := Flashcard{File: testFileTwo, Question: questionTwoDB, Answer: answerTwo}
	for _, card := range []Flashcard{first, second} {
		if err := db.InsertFlashcard(card); err != nil {
			t.Fatal(err)
		}
	}
	before, err := db.GetAllFlashcards()
	if err != nil || len(before) != 2 {
		t.Fatalf("initial cards = %+v, %v; want two cards", before, err)
	}

	moved := Flashcard{
		ID: before[0].ID, File: testFileThree,
		Question: "Updated question", Answer: "Updated answer", RevisitIn: 10,
	}
	if err := db.UpdateFlashcardFull(moved); err != nil {
		t.Fatal(err)
	}

	second.ID = before[1].ID
	got, err := db.GetAllFlashcards()
	if err != nil || !slices.Equal(got, []Flashcard{second, moved}) {
		t.Fatalf("updated catalog = %+v, %v; want untouched due card followed by moved card", got, err)
	}

	files, err := db.GetUniqueFiles()
	if err != nil || !slices.Equal(files, []string{testFileTwo, testFileThree}) {
		t.Fatalf("listed files = %v, %v; want only the two current files", files, err)
	}

	due, err := db.GetFlashcardsForReviewByFiles([]string{testFileOne, testFileTwo, testFileThree})
	if err != nil || !slices.Equal(due, []Flashcard{second}) {
		t.Fatalf("selected review cards = %+v, %v; want only the untouched due card", due, err)
	}
}

func TestGetUniqueFiles(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	// Insert flashcards from different files
	flashcards := []Flashcard{
		{File: testReviewFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 0},
		{File: testReviewFileTwo, Question: questionTwoDB, Answer: answerTwo, RevisitIn: 0},
		{File: testReviewFileOne, Question: questionThreeDB, Answer: answerThree, RevisitIn: 0}, // Duplicate file
		{File: testReviewFileThree, Question: "Q4", Answer: "A4", RevisitIn: 0},
	}

	for _, fc := range flashcards {
		err := store.InsertFlashcard(fc)
		if err != nil {
			t.Fatalf("InsertFlashcard() error = %v", err)
		}
	}

	// Get unique files
	files, err := store.GetUniqueFiles()
	if err != nil {
		t.Fatalf("GetUniqueFiles() error = %v", err)
	}

	// Should return 3 unique files
	if len(files) != 3 {
		t.Errorf("Expected 3 unique files, got %d", len(files))
	}

	// Check that files are sorted
	expectedFiles := []string{testReviewFileOne, testReviewFileTwo, testReviewFileThree}
	for i, expected := range expectedFiles {
		if i >= len(files) {
			t.Errorf("Missing file at index %d", i)
			continue
		}
		if files[i] != expected {
			t.Errorf("Expected file '%s' at index %d, got '%s'", expected, i, files[i])
		}
	}
}

func TestGetFlashcardsForReviewByFiles(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	// Insert flashcards from different files with different review statuses
	flashcards := []Flashcard{
		{File: testReviewFileOne, Question: questionOneDB, Answer: answerOneDB, RevisitIn: 0},    // Due, file1
		{File: testReviewFileOne, Question: questionTwoDB, Answer: answerTwo, RevisitIn: 5},      // Not due, file1
		{File: testReviewFileTwo, Question: questionThreeDB, Answer: answerThree, RevisitIn: -1}, // Due, file2
		{File: testReviewFileTwo, Question: "Q4", Answer: "A4", RevisitIn: 0},                    // Due, file2
		{File: testReviewFileThree, Question: "Q5", Answer: "A5", RevisitIn: 0},                  // Due, file3
	}

	for _, fc := range flashcards {
		err := store.InsertFlashcard(fc)
		if err != nil {
			t.Fatalf("InsertFlashcard() error = %v", err)
		}
	}

	// Test 1: Get flashcards for a single file
	selectedFiles := []string{testReviewFileOne}
	cards, err := store.GetFlashcardsForReviewByFiles(selectedFiles)
	if err != nil {
		t.Fatalf("GetFlashcardsForReviewByFiles() error = %v", err)
	}

	if len(cards) != 1 {
		t.Errorf("Expected 1 flashcard for file1.md, got %d", len(cards))
	}

	if len(cards) > 0 && cards[0].Question != questionOneDB {
		t.Errorf("Expected %s, got %s", questionOneDB, cards[0].Question)
	}

	// Test 2: Get flashcards for multiple files
	selectedFiles = []string{testReviewFileOne, testReviewFileTwo}
	cards, err = store.GetFlashcardsForReviewByFiles(selectedFiles)
	if err != nil {
		t.Fatalf("GetFlashcardsForReviewByFiles() error = %v", err)
	}

	if len(cards) != 3 {
		t.Errorf("Expected 3 flashcards for file1.md and file2.md, got %d", len(cards))
	}

	// Test 3: Get flashcards for all files
	selectedFiles = []string{testReviewFileOne, testReviewFileTwo, testReviewFileThree}
	cards, err = store.GetFlashcardsForReviewByFiles(selectedFiles)
	if err != nil {
		t.Fatalf("GetFlashcardsForReviewByFiles() error = %v", err)
	}

	if len(cards) != 4 {
		t.Errorf("Expected 4 flashcards for all files, got %d", len(cards))
	}

	// Test 4: Get flashcards for empty file list
	selectedFiles = []string{}
	cards, err = store.GetFlashcardsForReviewByFiles(selectedFiles)
	if err != nil {
		t.Fatalf("GetFlashcardsForReviewByFiles() error = %v", err)
	}

	if len(cards) != 0 {
		t.Errorf("Expected 0 flashcards for empty file list, got %d", len(cards))
	}

	// Test 5: Get flashcards for non-existent file
	selectedFiles = []string{"/test/nonexistent.md"}
	cards, err = store.GetFlashcardsForReviewByFiles(selectedFiles)
	if err != nil {
		t.Fatalf("GetFlashcardsForReviewByFiles() error = %v", err)
	}

	if len(cards) != 0 {
		t.Errorf("Expected 0 flashcards for non-existent file, got %d", len(cards))
	}
}

// setupTestDB creates a temporary database for testing
func setupTestDB(t *testing.T) *Store {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")

	store, err := NewStore(dbPath)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	return store
}

func TestNewStoreHandlesInvalidPath(t *testing.T) {
	// Test with invalid path (e.g., directory that doesn't exist and can't be created)
	invalidPath := "/invalid/path/that/does/not/exist/test.db"
	store, err := NewStore(invalidPath)

	// On some systems, this might succeed if the directory can be created
	// or fail if it can't. Either way, we should handle it gracefully.
	if err != nil {
		// Expected error for invalid path
		if store != nil {
			t.Error("NewStore() should return nil store on error")
		}
	} else {
		// If it succeeded, clean up
		if store != nil {
			store.Close()
		}
	}
}

func TestGetFlashcardsForReviewReturnsEmptyDatabaseResults(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	cards, err := store.GetFlashcardsForReview()
	if err != nil {
		t.Fatalf("GetFlashcardsForReview() error = %v", err)
	}

	if len(cards) != 0 {
		t.Errorf("Expected 0 flashcards in empty database, got %d", len(cards))
	}
}

func TestGetUniqueFilesReturnsEmptyDatabaseResults(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	files, err := store.GetUniqueFiles()
	if err != nil {
		t.Fatalf("GetUniqueFiles() error = %v", err)
	}

	if len(files) != 0 {
		t.Errorf("Expected 0 files in empty database, got %d", len(files))
	}
}

func TestGetAllFlashcardsReturnsEmptyDatabaseResults(t *testing.T) {
	store := setupTestDB(t)
	defer store.Close()

	cards, err := store.GetAllFlashcards()
	if err != nil {
		t.Fatalf("GetAllFlashcards() error = %v", err)
	}

	if len(cards) != 0 {
		t.Errorf("Expected 0 flashcards in empty database, got %d", len(cards))
	}
}

func TestReviewSelectionPersistsLiteralFileNamesAndSchedule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cards.db")
	db, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	selectedFile := "/notes/user's draft.md"
	otherFile := "/notes/unrelated.md"
	for _, card := range []Flashcard{
		{File: selectedFile, Question: "Due", Answer: "User's answer", RevisitIn: 0},
		{File: selectedFile, Question: "Scheduled", Answer: "Later", RevisitIn: 4},
		{File: otherFile, Question: "Unrelated", Answer: "Other", RevisitIn: 0},
	} {
		if err := db.InsertFlashcard(card); err != nil {
			t.Fatal(err)
		}
	}
	due, err := db.GetFlashcardsForReviewByFiles([]string{selectedFile, "' OR 1=1 --"})
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 1 || due[0].File != selectedFile || due[0].Question != "Due" ||
		due[0].Answer != "User's answer" || due[0].RevisitIn != 0 {
		t.Fatalf("selected due cards = %+v; want only the literal matching due card", due)
	}

	due[0].RevisitIn = 7
	if err := db.UpdateFlashcard(due[0]); err != nil {
		t.Fatal(err)
	}
	db.Close()

	reopened, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	due, err = reopened.GetFlashcardsForReviewByFiles([]string{selectedFile})
	if err != nil || len(due) != 0 {
		t.Fatalf("selected due cards after reopening = %+v, %v; want none", due, err)
	}
	due, err = reopened.GetFlashcardsForReview()
	if err != nil || len(due) != 1 || due[0].File != otherFile {
		t.Fatalf("all due cards after reopening = %+v, %v; want the unrelated card", due, err)
	}
}
