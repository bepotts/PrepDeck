// This file defines the check command for validating TOML question files.
package cli

import (
	"fmt"

	"prepdeck/internal/util"

	"github.com/spf13/cobra"
)

// newCheckCommand builds a command that validates a question file or directory.
func newCheckCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check <file> | check --directory <path>",
		Short: "Validate TOML question files against the question bank format",
		Args:  validateCheckArgs,
		RunE:  runCheck,
	}
	cmd.Flags().StringP("directory", "d", "", "Recursively validate all TOML files in a directory")
	return cmd
}

// validateCheckArgs requires either one file or a nonempty directory flag.
func validateCheckArgs(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("directory") {
		directory, err := cmd.Flags().GetString("directory")
		if err != nil {
			return err
		}
		if directory == "" || len(args) != 0 {
			return fmt.Errorf("use %s <file> or %s --directory <path>", cmd.Name(), cmd.Name())
		}
		return nil
	}
	return cobra.ExactArgs(1)(cmd, args)
}

// runCheck reports success only after all metadata and questions pass validation.
func runCheck(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("directory") {
		directory, err := cmd.Flags().GetString("directory")
		if err != nil {
			return err
		}
		count, err := util.CheckDirectory(directory)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Valid question directory: %s (%d TOML files)\n", directory, count)
		return err
	}
	if err := util.CheckFile(args[0]); err != nil {
		return err
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "Valid question file: %s\n", args[0])
	return err
}
