package commands

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jae-labs/flashcards/internal/store"
	"golang.org/x/sys/unix"
)

const (
	testRevisitScreen = "Revisit in (days)"
	testPickerScreen  = "please select file(s)"
	testChooseAllKeys = " \r"
)

func TestReviewPersistsOnlyCompletedScheduleChoices(t *testing.T) {
	database := useTestStore(t)
	const selectedFile = "biology.md"
	cards := []store.Flashcard{
		{File: selectedFile, Question: "What does this system do?", Answer: "Circulates blood."},
		{File: selectedFile, Question: "How do plants make sugar?", Answer: "Photosynthesis."},
		// A different deck can legitimately reuse the same prompt.
		{File: "geography.md", Question: "What does this system do?", Answer: "Maps the Earth."},
		{File: selectedFile, Question: "What do mammals breathe?", Answer: "Oxygen.", RevisitIn: -2},
	}
	for _, card := range cards {
		if err := database.InsertFlashcard(card); err != nil {
			t.Fatal(err)
		}
	}

	// Observe even same-value writes: checking only the final intervals
	// can't distinguish a skipped update from a redundant write.
	if _, err := database.DB.Exec(`CREATE TABLE review_write_log (card_id INTEGER NOT NULL);
		CREATE TRIGGER record_review_write AFTER UPDATE OF revisitin ON flashcards
		BEGIN
			INSERT INTO review_write_log (card_id) VALUES (NEW.id);
		END`); err != nil {
		t.Fatal(err)
	}

	runInTerminal(t, func() { ReviewCmd.Run(ReviewCmd, nil) }, []terminalStep{
		{screen: testPickerScreen, keys: "j \r"},
		{screen: cards[0].Question, keys: "\r"},
		{screen: cards[0].Answer, keys: "c"},
		{screen: testRevisitScreen, keys: "7"},
		{screen: cards[1].Question, keys: "\r"},
		{screen: cards[1].Answer, keys: "i"},
		{screen: cards[3].Question, keys: "\r"},
		{screen: cards[3].Answer, keys: "c"},
		{screen: testRevisitScreen, keys: "q"},
		{screen: "revisitin=7"},
	})

	got, err := database.GetAllFlashcards()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(cards) {
		t.Fatalf("got %d cards, want %d", len(got), len(cards))
	}
	// An abandoned schedule must not be written at all. The negative
	// interval makes an accidental zero-day write observable.
	type cardKey struct{ file, question string }
	wantDays := map[cardKey]int{
		{cards[0].File, cards[0].Question}: 7,
		{cards[1].File, cards[1].Question}: 0,
		{cards[2].File, cards[2].Question}: 0,
		{cards[3].File, cards[3].Question}: cards[3].RevisitIn,
	}
	var selectedID int
	for _, card := range got {
		key := cardKey{card.File, card.Question}
		want, ok := wantDays[key]
		if !ok {
			t.Errorf("unexpected or duplicate card %q in %q", card.Question, card.File)
			continue
		}
		if card.RevisitIn != want {
			t.Errorf("%q in %q: revisit interval = %d, want %d", card.Question, card.File, card.RevisitIn, want)
		}
		if card.File == selectedFile && card.Question == cards[0].Question {
			selectedID = card.ID
		}
		delete(wantDays, key)
	}
	if len(wantDays) != 0 {
		t.Errorf("expected cards missing: %v", wantDays)
	}
	if selectedID == 0 {
		t.Fatal("scheduled card not found")
	}

	var writes, writtenID int
	if err := database.DB.QueryRow("SELECT COUNT(*), COALESCE(MAX(card_id), 0) FROM review_write_log").Scan(&writes, &writtenID); err != nil {
		t.Fatal(err)
	}
	if writes != 1 || writtenID != selectedID {
		t.Errorf("schedule writes = %d, recorded card ID = %d; want one write for card ID %d", writes, writtenID, selectedID)
	}
}

func TestReviewHandlesSelectionWithoutDueCards(t *testing.T) {
	database := useTestStore(t)
	if err := database.InsertFlashcard(store.Flashcard{
		File: "biology.md", Question: "Which organ pumps blood?", Answer: "The heart.", RevisitIn: 7,
	}); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, keys, message string
	}{
		{name: "quit selection", keys: "q", message: "No files selected"},
		{name: "select future cards", keys: testChooseAllKeys, message: "No flashcards due for review"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runInTerminal(t, func() { ReviewCmd.Run(ReviewCmd, nil) }, []terminalStep{
				{screen: testPickerScreen, keys: tc.keys},
				{screen: tc.message},
			})
		})
	}
}

type terminalStep struct {
	screen string
	keys   string
	shown  chan<- struct{}
}

// Bubble Tea needs a terminal even when the caller provides stdin. Drive the
// actual command through a Linux pseudo-terminal so keyboard input, both
// screens, and the final database state are tested without sleeps or a real TTY.
func runInTerminal(t *testing.T, run func(), steps []terminalStep) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}
	number, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}
	terminal, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer terminal.Close()
	if err := unix.IoctlSetWinsize(int(terminal.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 30, Col: 100}); err != nil {
		t.Fatal(err)
	}
	if err := master.SetReadDeadline(time.Now().Add(8 * time.Second)); err != nil {
		t.Fatal(err)
	}

	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = terminal, terminal
	defer func() { os.Stdin, os.Stdout = stdin, stdout }()
	driver := make(chan error, 1)
	go func() {
		err := driveTerminal(master, steps)
		if err != nil {
			_ = master.Close() // Unblock the command if a screen did not appear.
		}
		driver <- err
	}()

	run()
	if err := <-driver; err != nil {
		t.Fatal(err)
	}
}

func driveTerminal(master *os.File, steps []terminalStep) error {
	var pending string
	var chunk [4096]byte
	for _, step := range steps {
		for !strings.Contains(pending, step.screen) {
			n, err := master.Read(chunk[:])
			pending += string(chunk[:n])
			if err != nil && !strings.Contains(pending, step.screen) {
				return fmt.Errorf("waiting for %q: %w (terminal output %q)", step.screen, err, pending)
			}
		}
		_, pending, _ = strings.Cut(pending, step.screen)
		if step.shown != nil {
			close(step.shown)
		}
		if step.keys != "" {
			if _, err := master.WriteString(step.keys); err != nil {
				return fmt.Errorf("sending keys after %q: %w", step.screen, err)
			}
		}
	}
	return nil
}
