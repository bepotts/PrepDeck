// This file tests recursive directory validation and its long and short CLI flags.
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prepdeck/internal/cli"
	"prepdeck/internal/util"
)

// TestCheckDirectory verifies recursive checks, both flags, and failures across multiple files.
func TestCheckDirectory(t *testing.T) {
	directory := filepath.Join("..", "test_files", "good")
	for _, flag := range []string{"--directory", "-d"} {
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs([]string{"check", flag, directory})
		if err := cmd.Execute(); err != nil || !strings.Contains(output.String(), "2 TOML files") {
			t.Fatalf("flag %s: output=%q error=%v", flag, output.String(), err)
		}
	}
	var output bytes.Buffer
	cmd := cli.RootCommand()
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"check", "-d", filepath.Join("..", "test_files", "bad")})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "invalid_question.toml") || !strings.Contains(err.Error(), "wrong_type.toml") || !strings.Contains(err.Error(), "missing_schema.toml") || !strings.Contains(err.Error(), "missing_topic.toml") || !strings.Contains(err.Error(), "syntax.toml") || output.Len() != 0 {
		t.Fatalf("output=%q error=%v", output.String(), err)
	}
	for _, args := range [][]string{
		{"check", "-d", t.TempDir()},
		{"check", "-d", filepath.Join(directory, "missing")},
		{"check", "-d", filepath.Join(directory, "arrays.toml")},
		{"check", "-d", directory, "extra.toml"},
		{"check", "--directory="},
	} {
		command := cli.RootCommand()
		command.SetArgs(args)
		if err := command.Execute(); err == nil {
			t.Fatalf("expected failure for %v", args)
		}
	}
}

// TestCheckDirectoryDuplicateIDs verifies check and load reject the same cross-file duplicates.
func TestCheckDirectoryDuplicateIDs(t *testing.T) {
	directory := t.TempDir()
	data, err := os.ReadFile(filepath.Join("..", "test_files", "good", "arrays.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first.toml", "second.toml"} {
		if err := os.WriteFile(filepath.Join(directory, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	_, importErr := util.ReadDirectory(directory)
	if importErr == nil {
		t.Fatal("expected import validation to reject duplicate IDs")
	}
	for _, flag := range []string{"-d", "--directory"} {
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs([]string{"check", flag, directory})
		err := cmd.Execute()
		if err == nil || err.Error() != importErr.Error() || !strings.Contains(err.Error(), "duplicate question ID") || output.Len() != 0 {
			t.Fatalf("check and import disagree: output=%q check=%v import=%v", output.String(), err, importErr)
		}
	}
}
