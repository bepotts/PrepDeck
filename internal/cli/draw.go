// This file defines the draw command for selecting and printing a practice question.
package cli

import (
	"github.com/spf13/cobra"
	"prepdeck/internal/draw"
)

// newDrawCommand builds the command for drawing one random question.
func newDrawCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "draw",
		Short: "Draw a random question from the question bank",
		Args:  cobra.NoArgs,
		RunE:  runDraw,
	}
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	return cmd
}

// runDraw prints one uniformly selected question from the database.
func runDraw(cmd *cobra.Command, _ []string) error {
	path, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	selected, err := draw.FromDatabase(cmd.Context(), path, 1)
	if err != nil {
		return err
	}
	return printQuestion(cmd.OutOrStdout(), selected[0])
}
