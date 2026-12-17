// This file verifies history output, ordering, empty databases, and invalid input.
package cli_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prepdeck/internal/cli"
	"prepdeck/internal/database"
	"prepdeck/internal/session"
	"prepdeck/internal/util"
)

// TestHistoryCommand checks all session states and names without modifying saved data.
func TestHistoryCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	for _, name := range []string{"categories", "topics", "questions", "sessions", "session_questions", "question_completions"} {
		schema, err := os.ReadFile(filepath.Join("..", "..", "sql", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(schema)).Error; err != nil {
			t.Fatal(err)
		}
	}
	// runHistory captures the command's output for the supplied arguments.
	runHistory := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs(append([]string{"history", "--database", path}, args...))
		err := cmd.Execute()
		return output.String(), err
	}
	if out, err := runHistory(); err != nil || out != "No sessions found.\n" {
		t.Fatalf("empty history = %q, %v", out, err)
	}
	questions := []util.Question{
		{ID: "c", Title: "Third problem"},
		{ID: "a", Title: "First problem"},
		{ID: "b", Title: "Second problem"},
	}
	for range 3 {
		if _, err := session.Create(context.Background(), path, questions); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec("UPDATE sessions SET completed = 1 WHERE id = 1").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("UPDATE sessions SET finished_at = CURRENT_TIMESTAMP WHERE id = 2").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO sessions (id, completed) VALUES (4, 0)").Error; err != nil {
		t.Fatal(err)
	}
	want := "Session 4\nStatus: Incomplete\n"
	for id := 3; id >= 1; id-- {
		status := "Completed"
		if id == 3 {
			status = "Incomplete"
		}
		want += fmt.Sprintf("\nSession %d\nStatus: %s\n  - First problem\n  - Second problem\n  - Third problem\n", id, status)
	}
	for range 2 {
		if out, err := runHistory(); err != nil || out != want {
			t.Fatalf("history = %q, %v; want %q", out, err, want)
		}
	}
	if _, err := runHistory("unexpected"); err == nil {
		t.Fatal("expected positional argument error")
	}
	missing := filepath.Join(t.TempDir(), "missing.db")
	if out, err := runHistory("--database", missing); err == nil || out != "" {
		t.Fatalf("missing database = %q, %v", out, err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("history created a missing database: %v", err)
	}
	if err := db.Exec("DROP TABLE session_questions").Error; err != nil {
		t.Fatal(err)
	}
	if out, err := runHistory(); err == nil || !strings.Contains(err.Error(), "load session history") || out != "" {
		t.Fatalf("invalid schema = %q, %v", out, err)
	}
}
