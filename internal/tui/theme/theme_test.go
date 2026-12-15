package theme

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestThemeDistinguishesInteractiveAndStatusStates(t *testing.T) {
	tests := []struct {
		name     string
		active   lipgloss.Style
		inactive lipgloss.Style
	}{
		{"selection", SelectedStyle, UnselectedStyle},
		{"checkbox", CheckedStyle, UncheckedStyle},
		{"input focus", InputFocusedStyle, InputBlurredStyle},
		{"feedback", ErrorStyle, SuccessStyle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.active.GetForeground() == tt.inactive.GetForeground() {
				t.Errorf("%s states must have distinguishable foreground colors", tt.name)
			}
		})
	}

	if InputFocusedStyle.GetBackground() == InputBlurredStyle.GetBackground() {
		t.Error("focused input needs a distinguishable background")
	}
	if !ErrorStyle.GetBold() || !SuccessStyle.GetBold() {
		t.Error("success and error feedback must be emphasized")
	}
}
