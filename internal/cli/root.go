// This file defines prepDeck's CLI commands and interactive preparation prompt.
package cli

import (
	"fmt"
	"math/rand/v2"
	"prepdeck/internal/draw"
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
	root.AddCommand(&cobra.Command{
		Use:   "draw",
		Short: "Draw a random question from the question bank",
		Args:  cobra.NoArgs,
		RunE:  runDraw,
	})
	root.AddCommand(newSessionCommand())
	return root
}

// runDraw loads the bank and prints one uniformly selected question.
func runDraw(cmd *cobra.Command, _ []string) error {
	questions, err := draw.Load()
	if err != nil {
		return err
	}
	if len(questions) == 0 {
		return fmt.Errorf("question bank is empty")
	}
	question := questions[rand.IntN(len(questions))]
	return printQuestion(cmd.OutOrStdout(), question)
}
