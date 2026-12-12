// This file defines the session command for drawing and saving three practice questions.
package cli

import (
	"cmp"
	"fmt"
	"slices"

	"prepdeck/internal/draw"
	"prepdeck/internal/session"
	"prepdeck/internal/util"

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
	var selected []util.Question
	if !forceNew {
		id, selected, err = session.Unfinished(cmd.Context(), database)
		if err != nil {
			return err
		}
	}
	message := "Returning to previous session"
	if id == 0 {
		message = "Starting a new session"
		selected, err = draw.FromDatabase(cmd.Context(), database, 3)
		if err != nil {
			return err
		}
		id, err = session.Create(cmd.Context(), database, selected)
		if err != nil {
			return err
		}
	}
	completed, err := session.CompletedQuestions(cmd.Context(), database, id)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s (Session %d)\n\n", message, id); err != nil {
		return err
	}
	slices.SortFunc(selected, compareSessionQuestions)
	for i, question := range selected {
		if err := printSessionQuestionHeader(cmd.OutOrStdout(), i+1, completed[question.ID]); err != nil {
			return err
		}
		if err := printQuestion(cmd.OutOrStdout(), question); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
			return err
		}
	}
	return nil
}

// compareSessionQuestions keeps question numbering stable when a session is resumed.
func compareSessionQuestions(a, b util.Question) int {
	return cmp.Compare(a.ID, b.ID)
}
