// This file defines the command for opening the interactive terminal UI.
package cli

import (
	"prepdeck/internal/tui"

	"github.com/spf13/cobra"
)

// newTUICommand builds the command that opens the prepDeck terminal UI.
func newTUICommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Open the prepDeck terminal UI",
		Args:  cobra.NoArgs,
		RunE:  runTUI,
	}
}

// runTUI starts the terminal UI with the command's cancellation context.
func runTUI(cmd *cobra.Command, _ []string) error {
	return tui.Run(cmd.Context())
}
