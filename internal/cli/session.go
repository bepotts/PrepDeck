// This file defines the session command for drawing and saving three practice questions.
package cli

import (
	"fmt"
	"math/rand/v2"

	"prepdeck/internal/draw"
	"prepdeck/internal/session"

	"github.com/spf13/cobra"
)

// newSessionCommand builds a command that persists a session before printing its questions.
func newSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Draw three distinct questions and save a new practice session",
		Args:  cobra.NoArgs,
		RunE:  runSession,
	}
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	return cmd
}

// runSession selects three distinct questions and saves them before printing.
func runSession(cmd *cobra.Command, _ []string) error {
	database, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	questions, err := draw.Load()
	if err != nil {
		return err
	}
	if len(questions) < 3 {
		return fmt.Errorf("a session requires at least three questions in the bank")
	}
	indices := rand.Perm(len(questions))
	selected := []draw.Question{questions[indices[0]], questions[indices[1]], questions[indices[2]]}
	id, err := session.Create(cmd.Context(), database, selected)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Session %d\n\n", id); err != nil {
		return err
	}
	for _, question := range selected {
		if err := printQuestion(cmd.OutOrStdout(), question); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
			return err
		}
	}
	return nil
}
