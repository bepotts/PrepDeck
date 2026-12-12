// This file tests the session command's output and persistence in a temporary database.
package cli_test

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"prepdeck/internal/cli"
	"strings"
	"testing"
)

// TestSessionCommand verifies that the command prints and saves exactly three questions.
func TestSessionCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prepdeck.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"categories", "topics", "questions", "sessions", "session_questions"} {
		schema, err := os.ReadFile(filepath.Join("..", "..", "sql", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(schema)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("NO_COLOR", "1")
	var output bytes.Buffer
	cmd := cli.NewCommand()
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"session", "--database", path})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "Session 1") || strings.Count(output.String(), "Title:") != 3 {
		t.Fatalf("unexpected output: %s", output.String())
	}
	rows, err := db.Query("SELECT q.title FROM questions q JOIN session_questions sq ON sq.question_id = q.id WHERE sq.session_id = 1")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(output.String(), title) {
			t.Fatalf("saved question %q missing from output", title)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("saved %d questions, want 3", count)
	}
}
