// This file defines the draw command for selecting and printing a practice question.
package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"prepdeck/internal/draw"
	"prepdeck/internal/util"
)

// newDrawCommand builds the command for drawing one random question.
func newDrawCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "draw",
		Short: "Draw a random question from the question bank",
		Args:  cobra.NoArgs,
		RunE:  runDraw,
	}
}

// runDraw loads the bank and prints one uniformly selected question.
func runDraw(cmd *cobra.Command, _ []string) error {
	dataDir, err := cmd.Flags().GetString("data-dir")
	if err != nil {
		return err
	}
	questions, err := util.Load(dataDir)
	if err != nil {
		return err
	}
	if len(questions) == 0 {
		return fmt.Errorf("question bank is empty")
	}
	selected, err := draw.Select(questions, 1)
	if err != nil {
		return err
	}
	return printQuestion(cmd.OutOrStdout(), selected[0])
}
