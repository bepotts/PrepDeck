// This file builds the root CLI command and registers its subcommands.
package cli

import (
	"prepdeck/internal/version"

	"github.com/spf13/cobra"
)

// RootCommand builds the prepDeck command tree.
func RootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "prepdeck",
		Version:       version.Version,
		Short:         "prepDeck — Draw your next challenge",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(drawCommand())
	root.AddCommand(sessionCommand())
	root.AddCommand(historyCommand())
	root.AddCommand(checkCommand())
	root.AddCommand(loadCommand())
	root.AddCommand(completeCommand())
	root.AddCommand(tuiCommand())
	root.AddCommand(promptCommand())
	return root
}
