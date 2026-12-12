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
		Short: "Resume an unfinished session or draw three questions for a new one",
		Args:  cobra.NoArgs,
		RunE:  runSession,
	}
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	cmd.Flags().Bool("new", false, "Create a new session even if an unfinished session exists")
	return cmd
}

// runSession resumes saved questions unless a new session is needed or explicitly requested.
func runSession(cmd *cobra.Command, _ []string) error {
	database, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	forceNew, err := cmd.Flags().GetBool("new")
	if err != nil {
		return err
	}
	var id int64
	var selected []draw.Question
	if !forceNew {
		id, selected, err = session.Unfinished(cmd.Context(), database)
		if err != nil {
			return err
		}
	}
	message := "Returning to previous session"
	if id == 0 {
		message = "Starting a new session"
		questions, err := draw.Load()
		if err != nil {
			return err
		}
		if len(questions) < 3 {
			return fmt.Errorf("a session requires at least three questions in the bank")
		}
		indices := rand.Perm(len(questions))
		selected = []draw.Question{questions[indices[0]], questions[indices[1]], questions[indices[2]]}
		id, err = session.Create(cmd.Context(), database, selected)
		if err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s (Session %d)\n\n", message, id); err != nil {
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
