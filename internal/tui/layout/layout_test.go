package layout

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/jae-labs/flashcards/internal/tui/theme"
)

func TestCalculateContentWidth(t *testing.T) {
	tests := []struct {
		name          string
		terminalWidth int
		expected      int
	}{
		{
			name:          "terminal wider than max",
			terminalWidth: 100,
			expected:      theme.MaxContentWidth,
		},
		{
			name:          "terminal narrower than max",
			terminalWidth: 60,
			expected:      60,
		},
		{
			name:          "terminal equals max",
			terminalWidth: theme.MaxContentWidth,
			expected:      theme.MaxContentWidth,
		},
		{
			name:          "very narrow terminal",
			terminalWidth: 20,
			expected:      20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateContentWidth(tt.terminalWidth)
			if result != tt.expected {
				t.Errorf("CalculateContentWidth(%d) = %d, want %d", tt.terminalWidth, result, tt.expected)
			}
		})
	}
}

func TestResizeLeavesRoomForControlsAndClampsTableHeight(t *testing.T) {
	for _, tt := range []struct{ terminal, table, frame int }{
		{15, theme.MinTableHeight, 10},
		{32, 12, 26},
		{100, theme.MaxTableHeight, 94},
	} {
		if got := CalculateTableHeight(tt.terminal); got != tt.table {
			t.Errorf("terminal %d: table height %d, want %d", tt.terminal, got, tt.table)
		}
		if got := CalculateMaxFrameHeight(tt.terminal); got != tt.frame {
			t.Errorf("terminal %d: frame height %d, want %d", tt.terminal, got, tt.frame)
		}
	}
}

func TestCalculateTableColumnWidths(t *testing.T) {
	tests := []struct {
		name       string
		frameWidth int
	}{
		{
			name:       "normal width",
			frameWidth: 80,
		},
		{
			name:       "narrow width",
			frameWidth: 50,
		},
		{
			name:       "very narrow width",
			frameWidth: 30,
		},
		{
			name:       "wide width",
			frameWidth: 120,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idWidth, questionWidth, answerWidth, revisitInWidth := CalculateTableColumnWidths(tt.frameWidth)

			// All widths should be positive
			if idWidth <= 0 || questionWidth <= 0 || answerWidth <= 0 || revisitInWidth <= 0 {
				t.Errorf("CalculateTableColumnWidths(%d) returned non-positive width(s): id=%d, q=%d, a=%d, r=%d",
					tt.frameWidth, idWidth, questionWidth, answerWidth, revisitInWidth)
			}

			// Question width should be larger than answer width (55/45 split)
			if questionWidth < answerWidth {
				t.Errorf("CalculateTableColumnWidths(%d): questionWidth=%d should be >= answerWidth=%d",
					tt.frameWidth, questionWidth, answerWidth)
			}
		})
	}
}

func TestBottomBarKeepsProgressAtTheEdgesWithoutWrapping(t *testing.T) {
	for _, center := range []string{"", "Review"} {
		bar := CreateBottomBar(60, "1/10", center, "10%")
		if lipgloss.Height(bar) != 1 || lipgloss.Width(bar) != 56 ||
			!strings.HasPrefix(bar, "1/10") || !strings.HasSuffix(bar, "10%") {
			t.Errorf("misaligned progress bar: %q", bar)
		}
		if center != "" && strings.Index(bar, center) != 25 {
			t.Errorf("review label is not centered: %q", bar)
		}
	}
}
