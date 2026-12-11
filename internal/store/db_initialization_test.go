package store

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewStoreRejectsDirectoryAsDatabase(t *testing.T) {
	database, err := NewStore(t.TempDir())
	if database != nil {
		database.Close()
	}
	if err == nil || database != nil {
		t.Fatalf("NewStore(directory) = (%v, %v); want no store and initialization error", database, err)
	}
}

func TestNewStoreRejectsSchemaWithoutReviewColumn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("CREATE TABLE flashcards (id INTEGER PRIMARY KEY, file TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	database, err := NewStore(path)
	if database != nil {
		database.Close()
	}
	if database != nil || err == nil || !strings.Contains(err.Error(), "failed to create index") {
		t.Fatalf("NewStore(legacy schema) = (%v, %v); want contextual index error", database, err)
	}
}

func TestListFilesRejectsNullFilename(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec("CREATE TABLE flashcards (file TEXT); INSERT INTO flashcards VALUES (NULL)"); err != nil {
		t.Fatal(err)
	}
	database := &Store{DB: db}
	files, err := database.GetUniqueFiles()
	if files != nil || err == nil || !strings.Contains(err.Error(), "failed to scan file") {
		t.Fatalf("GetUniqueFiles() = (%v, %v); want a contextual scan error", files, err)
	}
}
