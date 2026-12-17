// This file verifies restored interactive command registration without starting terminal UIs.
package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"prepdeck/internal/cli"
)

// TestInteractiveCommands verifies help and argument validation for both restored commands.
func TestInteractiveCommands(t *testing.T) {
	for _, name := range []string{"tui", "prompt"} {
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs([]string{name, "--help"})
		if err := cmd.Execute(); err != nil || !strings.Contains(output.String(), "prepdeck "+name) {
			t.Fatalf("command %s: output=%q error=%v", name, output.String(), err)
		}
		invalid := cli.RootCommand()
		invalid.SetArgs([]string{name, "unexpected"})
		if err := invalid.Execute(); err == nil {
			t.Fatalf("command %s accepted unexpected arguments", name)
		}
	}
}
