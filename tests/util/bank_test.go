// This file verifies on-disk question loading and invalid-bank error handling.
package util_test

import (
	"prepdeck/internal/util"
	"strings"
	"testing"
	"testing/fstest"
)

// TestLoad verifies that the data directory questions retain their file metadata.
func TestLoad(t *testing.T) {
	questions, err := util.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) != 121 {
		t.Fatalf("loaded %d questions, want 121", len(questions))
	}
	first := questions[0]
	if first.ID != "dsa-arrays-001" || first.Category != "dsa" || first.Topic != "arrays" || first.EstimatedMinutes != 15 {
		t.Fatalf("unexpected first question: %+v", first)
	}
}

// TestLoadBankErrors checks that malformed documents cannot silently enter the bank.
func TestLoadBankErrors(t *testing.T) {
	const valid = "schema_version = 1\ncategory = 'dsa'\ntopic = 'bfs'\n[[question]]\nid = 'one'\n"
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{"syntax", "[", "decode questions/test.toml"},
		{"version", strings.Replace(valid, "schema_version = 1", "schema_version = 2", 1), "unsupported schema_version"},
		{"metadata", strings.Replace(valid, "topic = 'bfs'", "topic = ''", 1), "category, topic"},
		{"empty", "schema_version = 1\ncategory = 'dsa'\ntopic = 'bfs'", "at least one question"},
		{"missing ID", strings.Replace(valid, "id = 'one'", "title = 'Example'", 1), "question ID is required"},
		{"duplicate", valid + "[[question]]\nid = 'one'\n", "duplicate question ID"},
		{"unknown field", valid + "unknown = true\n", "decode questions/test.toml"},
	}
	for _, tc := range cases {
		// runCase verifies the diagnostic for one invalid TOML document.
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"questions/test.toml": {Data: []byte(tc.content)}}
			questions, err := util.LoadFS(files)
			if err == nil || !strings.Contains(err.Error(), tc.want) || questions != nil {
				t.Fatalf("loadBank() = %v, %v; want nil and error containing %q", questions, err, tc.want)
			}
		})
	}
}

// TestLoadBankNested verifies recursive discovery and skipping unrelated files.
func TestLoadBankNested(t *testing.T) {
	files := fstest.MapFS{
		"questions/other/nested/topic.toml": {Data: []byte("schema_version = 1\ncategory = 'other'\ntopic = 'nested'\n[[question]]\nid = 'nested-001'\n")},
		"questions/notes.txt":               {Data: []byte("not TOML")},
	}
	questions, err := util.LoadFS(files)
	if err != nil || len(questions) != 1 {
		t.Fatalf("loadBank() = %v, %v; want one question", questions, err)
	}
	if questions[0].Category != "other" || questions[0].Topic != "nested" {
		t.Fatalf("missing nested metadata: %+v", questions[0])
	}
}
