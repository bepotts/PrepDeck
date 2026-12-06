// This file defines prepDeck's CLI commands and interactive preparation prompt.
package cli

import (
	"fmt"
	"math/rand/v2"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"

	"prepdeck/internal/tui"
	"prepdeck/internal/version"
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
	root.AddCommand(&cobra.Command{
		Use:   "tui",
		Short: "Open the prepDeck terminal UI",
		Args:  cobra.NoArgs,
		// RunE starts the UI with the command's cancellation context.
		RunE: func(cmd *cobra.Command, _ []string) error {
			return tui.Run(cmd.Context())
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "prompt",
		Short: "Try an interactive preparation prompt",
		Args:  cobra.NoArgs,
		// RunE runs the topic form and writes the submitted topic to the output.
		RunE: func(cmd *cobra.Command, _ []string) error {
			var topic string
			form := huh.NewForm(huh.NewGroup(
				huh.NewInput().Title("What are you preparing for?").Value(&topic),
			))
			if err := form.Run(); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "prepDeck: %s\n", topic)
			return err
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "draw",
		Short: "Draw three challenges",
		Args:  cobra.NoArgs,
		// RunE prints three distinct, randomly selected challenge strings.
		RunE: func(cmd *cobra.Command, _ []string) error {
			challenges := []string{
				"Reverse a string",
				"Implement a stack",
				"Find a duplicate in a list",
				"Traverse a binary tree",
				"Merge two sorted lists",
				"Check whether a word is a palindrome",
			}
			for _, index := range rand.Perm(len(challenges))[:3] {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), challenges[index]); err != nil {
					return err
				}
			}
			return nil
		},
	})
	return root
}
