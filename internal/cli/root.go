// This file builds the root CLI command and registers its subcommands.
package cli

import (
	"prepdeck/internal/version"

	"github.com/spf13/cobra"
)

// NewCommand builds the prepDeck command tree.
func NewCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "prepdeck",
		Version:       version.Version,
		Short:         "prepDeck — Draw your next challenge",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newDrawCommand())
	root.AddCommand(newSessionCommand())
	root.AddCommand(newHistoryCommand())
	root.AddCommand(newCheckCommand())
	root.AddCommand(newLoadCommand())
	root.AddCommand(newCompleteCommand())
	root.AddCommand(newTUICommand())
	root.AddCommand(newPromptCommand())
	return root
}
