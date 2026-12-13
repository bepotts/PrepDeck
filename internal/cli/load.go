// This file defines the load command for validated, atomic imports of TOML questions.
package cli

import (
	"fmt"

	"gorm.io/gorm"
	"prepdeck/internal/database"
	"prepdeck/internal/util"

	"github.com/spf13/cobra"
)

// newLoadCommand builds the file and directory import command.
func newLoadCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "load <file> | load --directory <path>",
		Short: "Validate and import TOML questions into the database",
		Args:  validateCheckArgs,
		RunE:  runLoad,
	}
	cmd.Flags().StringP("directory", "d", "", "Recursively import TOML files from a directory")
	cmd.Flags().String("database", "prepdeck.db", "Path to the existing Atlas-managed SQLite database")
	return cmd
}

// runLoad validates all input before opening the database and importing in one transaction.
func runLoad(cmd *cobra.Command, args []string) error {
	directory, err := cmd.Flags().GetString("directory")
	if err != nil {
		return err
	}
	var questions []util.Question
	if cmd.Flags().Changed("directory") {
		questions, err = util.ReadDirectory(directory)
	} else {
		questions, err = util.ReadFile(args[0])
	}
	if err != nil {
		return err
	}
	path, err := cmd.Flags().GetString("database")
	if err != nil {
		return err
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		return err
	}
	defer closeDB()
	// importQuestions saves all validated questions and metadata atomically.
	importQuestions := func(tx *gorm.DB) error {
		for _, question := range questions {
			if err := database.SaveQuestion(tx, question); err != nil {
				return err
			}
		}
		return nil
	}
	if err := db.WithContext(cmd.Context()).Transaction(importQuestions); err != nil {
		return fmt.Errorf("load questions (apply Atlas migrations first): %w", err)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Loaded %d questions (existing question IDs kept unchanged).\n", len(questions))
	return err
}
