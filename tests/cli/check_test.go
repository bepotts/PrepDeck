// This file tests TOML validation through the check command and existing question bank.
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

// TestCheckCommand verifies valid input, required fields, invalid types, and CLI arguments.
func TestCheckCommand(t *testing.T) {
	const valid = `schema_version = 1
category = "dsa"
topic = "arrays"
[[question]]
id = "one"
title = "Example"
difficulty = "easy"
description = "Solve the problem."
tags = ["arrays"]
url = "https://example.com/problem"
estimated_minutes = 15
`
	// checkCase describes one document and its expected validation diagnostic.
	type checkCase struct {
		name    string
		content string
		want    string
	}
	cases := []checkCase{
		{"valid", valid, ""},
		{"syntax", "[", "decode"},
		{"version", strings.Replace(valid, "schema_version = 1", "schema_version = 2", 1), "schema_version"},
		{"blank metadata", strings.Replace(valid, `topic = "arrays"`, `topic = " "`, 1), "topic"},
		{"empty questions", "schema_version = 1\ncategory = 'dsa'\ntopic = 'arrays'", "[[question]]"},
		{"wrong integer type", strings.Replace(valid, "estimated_minutes = 15", `estimated_minutes = "15"`, 1), "decode"},
		{"negative minutes", strings.Replace(valid, "estimated_minutes = 15", "estimated_minutes = -1", 1), "positive integer"},
		{"wrong tag type", strings.Replace(valid, `tags = ["arrays"]`, `tags = [1]`, 1), "decode"},
		{"unknown field", valid + "extra = true\n", "decode"},
		{"duplicate ID", valid + "[[question]]" + strings.Split(valid, "[[question]]")[1], "duplicate question ID"},
	}
	// Every field in the TOML Question model is required by check.
	for _, line := range strings.Split(strings.TrimSpace(valid), "\n") {
		if line == "[[question]]" {
			continue
		}
		name := strings.TrimSpace(strings.SplitN(line, "=", 2)[0])
		cases = append(cases, checkCase{"missing " + name, strings.Replace(valid, line+"\n", "", 1), name})
	}
	for _, tc := range cases {
		// runCase checks command validation and success output for one document.
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "questions.toml")
			if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			var output bytes.Buffer
			cmd := cli.RootCommand()
			cmd.SetOut(&output)
			cmd.SetArgs([]string{"check", path})
			err := cmd.Execute()
			if tc.want == "" {
				if err != nil || !strings.Contains(output.String(), "Valid question file:") {
					t.Fatalf("output=%q error=%v", output.String(), err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) || output.Len() != 0 {
				t.Fatalf("output=%q error=%v, want %q", output.String(), err, tc.want)
			}
		})
	}
	for _, args := range [][]string{{"check"}, {"check", "a", "b"}, {"check", filepath.Join(t.TempDir(), "missing.toml")}} {
		cmd := cli.RootCommand()
		cmd.SetArgs(args)
		if err := cmd.Execute(); err == nil {
			t.Fatalf("expected failure for %v", args)
		}
	}
}

// TestCheckExistingBank verifies all current TOML documents conform to the validator.
func TestCheckExistingBank(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "data", "questions", "dsa", "*.toml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("find question files: %v", err)
	}
	for _, path := range paths {
		if err := util.CheckFile(path); err != nil {
			t.Error(err)
		}
	}
}
