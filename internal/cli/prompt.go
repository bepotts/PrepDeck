// This file defines the interactive preparation topic prompt command.
package cli

import (
	"fmt"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"
)

// newPromptCommand builds the interactive preparation prompt command.
func newPromptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "prompt",
		Short: "Try an interactive preparation prompt",
		Args:  cobra.NoArgs,
		RunE:  runPrompt,
	}
}

// runPrompt asks for a preparation topic and prints the submitted value.
func runPrompt(cmd *cobra.Command, _ []string) error {
	var topic string
	form := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("What are you preparing for?").Value(&topic),
	))
	if err := form.RunWithContext(cmd.Context()); err != nil {
		return err
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "prepDeck: %s\n", topic)
	return err
}
