// This file tests database-only question selection and insufficient-bank errors.
package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prepdeck/internal/cli"
	"prepdeck/internal/database"
	"prepdeck/internal/models"
)

// TestDatabaseQuestionSelection checks stored content is used without a TOML directory.
func TestDatabaseQuestionSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.db")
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
	// runCommand captures the real command output using the isolated database.
	runCommand := func(name string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs([]string{name, "--database", path})
		err := cmd.Execute()
		return output.String(), err
	}
	for _, name := range []string{"draw", "session"} {
		if _, err := runCommand(name); err == nil || !strings.Contains(err.Error(), "import questions with load") {
			t.Fatalf("expected empty database error for %s: %v", name, err)
		}
	}
	loader := cli.RootCommand()
	loader.SetOut(&bytes.Buffer{})
	loader.SetArgs([]string{"load", "--database", path, filepath.Join("..", "test_files", "good", "arrays.toml")})
	if err := loader.Execute(); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&models.Question{}).Where("id = ?", "test-arrays-001").Update("title", "Database-only title").Error; err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	out, err := runCommand("draw")
	if err != nil || !strings.Contains(out, "Database-only title") || !strings.Contains(out, "Category: dsa") || !strings.Contains(out, "Topic: arrays") {
		t.Fatalf("output=%q error=%v", out, err)
	}
	if _, err := runCommand("session"); err == nil || !strings.Contains(err.Error(), "need at least 3") {
		t.Fatalf("expected insufficient questions error: %v", err)
	}
	var count int64
	if err := db.Model(&models.Session{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("failed selection created session: %d, %v", count, err)
	}
}
