// This file defines the complete command for numbered questions in the current session.
package cli

import (
	"fmt"
	"strconv"

	"prepdeck/internal/session"

	"github.com/spf13/cobra"
)

// newCompleteCommand builds a command for completing exactly one numbered question.
func newCompleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "complete <question-number>",
		Short: "Mark a numbered question complete in the current unfinished session",
		Args:  cobra.ExactArgs(1),
		RunE:  runComplete,
	}
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	return cmd
}

// runComplete validates the question number and reports the persisted completion.
func runComplete(cmd *cobra.Command, args []string) error {
	number, err := strconv.Atoi(args[0])
	if err != nil || number < 1 {
		return fmt.Errorf("question number must be a positive integer")
	}
	path, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	id, finished, err := session.Complete(cmd.Context(), path, number)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Question %d completed (Session %d).\n", number, id); err != nil {
		return err
	}
	if finished {
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Session %d completed.\n", id)
	}
	return err
}
