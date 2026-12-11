package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jae-labs/flashcards/internal/commands"
)

func TestMainPrintsHelp(t *testing.T) {
	var output bytes.Buffer
	originalOutput := commands.RootCmd.OutOrStdout()
	commands.RootCmd.SetOut(&output)
	commands.RootCmd.SetArgs([]string{"--help"})
	t.Cleanup(func() {
		commands.RootCmd.SetOut(originalOutput)
		commands.RootCmd.SetArgs(nil)
	})

	main()

	for _, want := range []string{"Usage:", "generate", "review", "admin"} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("help missing %q in %s", want, &output)
		}
	}
}
