// This file tests the session command's output and persistence in a temporary database.
package cli_test

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"prepdeck/internal/cli"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"prepdeck/internal/models"
)

// TestSessionCommand verifies that the command prints and saves exactly three questions.
func TestSessionCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prepdeck.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"categories", "topics", "questions", "sessions", "session_questions", "question_completions"} {
		schema, err := os.ReadFile(filepath.Join("..", "..", "sql", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(schema)); err != nil {
			t.Fatal(err)
		}
	}
	loader := cli.RootCommand()
	loader.SetOut(&bytes.Buffer{})
	loader.SetArgs([]string{"load", "--database", path, filepath.Join("..", "..", "data", "questions", "dsa", "bfs.toml")})
	if err := loader.Execute(); err != nil {
		t.Fatal(err)
	}
	// No TOML bank is available from this working directory.
	t.Chdir(t.TempDir())
	t.Setenv("NO_COLOR", "1")
	var output bytes.Buffer
	cmd := cli.RootCommand()
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"session", "--database", path})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(output.String(), "Starting a new session (Session 1)\n") || strings.Count(output.String(), "Title:") != 3 {
		t.Fatalf("unexpected output: %s", output.String())
	}
	for number := 1; number <= 3; number++ {
		if strings.Count(output.String(), fmt.Sprintf("Question %d\n", number)) != 1 {
			t.Fatalf("missing question number %d: %s", number, output.String())
		}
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
	rows.Close()
	original := output.String()
	// runSession checks the selected session ID and total persisted sessions.
	runSession := func(wantID int64, forceNew bool, wantMessage string) string {
		t.Helper()
		var result bytes.Buffer
		command := cli.RootCommand()
		command.SetOut(&result)
		args := []string{"session", "--database", path}
		if forceNew {
			args = append(args, "--new")
		}
		command.SetArgs(args)
		if err := command.Execute(); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(result.String(), fmt.Sprintf("%s (Session %d)\n", wantMessage, wantID)) || strings.Count(result.String(), "Title:") != 3 {
			t.Fatalf("unexpected session output: %s", result.String())
		}
		var sessions int64
		if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&sessions); err != nil || sessions != wantID {
			t.Fatalf("session count = %d, want %d, error = %v", sessions, wantID, err)
		}
		return result.String()
	}
	resumed := runSession(1, false, "Returning to previous session")
	if strings.SplitN(original, "\n\n", 2)[1] != strings.SplitN(resumed, "\n\n", 2)[1] {
		t.Fatal("question numbering or content changed when resuming")
	}
	for _, line := range strings.Split(original, "\n") {
		if strings.HasPrefix(line, "Title:") && !strings.Contains(resumed, line) {
			t.Fatalf("resumed session changed question: %s", line)
		}
	}
	runSession(2, true, "Starting a new session")
	runSession(2, false, "Returning to previous session")
	orm, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", Conn: db}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := orm.Model(&models.Session{}).Where("id IN ?", []int64{1, 2}).Update("completed", true).Error; err != nil {
		t.Fatal(err)
	}
	runSession(3, false, "Starting a new session")
	if err := orm.Model(&models.Session{}).Where("id = ?", 3).Update("finished_at", time.Now()).Error; err != nil {
		t.Fatal(err)
	}
	runSession(4, false, "Starting a new session")
}
