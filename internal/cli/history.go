// This file defines the history command for listing saved sessions and problem names.
package cli

import (
	"fmt"

	"prepdeck/internal/session"

	"github.com/spf13/cobra"
)

// newHistoryCommand builds a command that lists every saved session.
func newHistoryCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "List all sessions, their completion status, and problem names",
		Args:  cobra.NoArgs,
		RunE:  runHistory,
	}
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	return cmd
}

// runHistory prints session statuses and the titles of their saved problems.
func runHistory(cmd *cobra.Command, _ []string) error {
	path, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	entries, err := session.History(cmd.Context(), path)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No sessions found.")
		return err
	}
	for i, entry := range entries {
		if i > 0 {
			if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
				return err
			}
		}
		status := "Incomplete"
		if entry.Completed {
			status = "Completed"
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Session %d\nStatus: %s\n", entry.ID, status); err != nil {
			return err
		}
		for _, name := range entry.ProblemNames {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", name); err != nil {
				return err
			}
		}
	}
	return nil
}
