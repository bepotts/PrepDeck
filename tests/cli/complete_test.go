// This file tests numbered completions, session selection, idempotence, and atomic finishing.
package cli_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"prepdeck/internal/cli"
	"prepdeck/internal/database"
	"prepdeck/internal/models"
	"prepdeck/internal/session"
	"prepdeck/internal/util"
)

// TestCompleteCommand verifies completions against the latest unfinished session.
func TestCompleteCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.db")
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
	// runComplete executes the command against a temporary database and captures output.
	runComplete := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs(append([]string{"complete", "--database", path}, args...))
		err := cmd.Execute()
		return output.String(), err
	}
	if _, err := runComplete("1"); err == nil || !strings.Contains(err.Error(), "no unfinished session") {
		t.Fatalf("expected missing session: %v", err)
	}
	bank, err := util.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := session.Create(context.Background(), path, []util.Question{bank[2], bank[0], bank[1]}); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{nil, {"one"}, {"0"}, {"4"}, {"1", "2"}, {"--", "-1"}} {
		if _, err := runComplete(args...); err == nil {
			t.Fatalf("expected invalid argument error: %v", args)
		}
	}
	var count int64
	if err := db.Model(&models.QuestionCompletion{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("invalid input wrote completions: %d, %v", count, err)
	}
	if out, err := runComplete("1"); err != nil || !strings.Contains(out, "Question 1 completed (Session 2)") {
		t.Fatalf("output=%q error=%v", out, err)
	}
	var first models.QuestionCompletion
	if err := db.First(&first).Error; err != nil {
		t.Fatal(err)
	}
	if first.QuestionID != bank[0].ID || first.SessionID != 2 || !first.Completed || first.CompletedAt.IsZero() {
		t.Fatalf("wrong completion: %+v", first)
	}
	var display bytes.Buffer
	show := cli.RootCommand()
	show.SetOut(&display)
	show.SetArgs([]string{"session", "--database", path})
	if err := show.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(display.String(), "Question 1\nStatus: Completed\n") || !strings.Contains(display.String(), "Question 2\nStatus: Pending\n") || !strings.Contains(display.String(), "Question 3\nStatus: Pending\n") {
		t.Fatalf("incorrect completion display: %s", display.String())
	}
	olderStatus, err := session.CompletedQuestions(context.Background(), path, 1)
	if err != nil || len(olderStatus) != 0 {
		t.Fatalf("completion leaked into another session: %v, %v", olderStatus, err)
	}
	if _, err := runComplete("1"); err != nil {
		t.Fatal(err)
	}
	var repeated models.QuestionCompletion
	if err := db.First(&repeated).Error; err != nil {
		t.Fatal(err)
	}
	if !repeated.CompletedAt.Equal(first.CompletedAt) {
		t.Fatal("repeat completion changed timestamp")
	}
	if err := db.Model(&models.QuestionCompletion{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("repeat created duplicates: %d, %v", count, err)
	}
	if _, err := runComplete("2"); err != nil {
		t.Fatal(err)
	}
	var current models.Session
	if err := db.First(&current, 2).Error; err != nil {
		t.Fatal(err)
	}
	if current.Completed || current.FinishedAt != nil {
		t.Fatal("session finished before all questions completed")
	}
	if err := db.Exec(`CREATE TRIGGER reject_finish BEFORE UPDATE ON sessions BEGIN SELECT RAISE(ABORT, 'test failure'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := runComplete("3"); err == nil {
		t.Fatal("expected finish failure")
	}
	if err := db.Model(&models.QuestionCompletion{}).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("failed finish did not roll back: %d, %v", count, err)
	}
	if err := db.Exec("DROP TRIGGER reject_finish").Error; err != nil {
		t.Fatal(err)
	}
	if out, err := runComplete("3"); err != nil || !strings.Contains(out, "Session 2 completed.") {
		t.Fatalf("output=%q error=%v", out, err)
	}
	if err := db.First(&current, 2).Error; err != nil {
		t.Fatal(err)
	}
	if !current.Completed || current.FinishedAt == nil {
		t.Fatal("session completion not saved")
	}
	var older models.Session
	if err := db.First(&older, 1).Error; err != nil {
		t.Fatal(err)
	}
	if older.Completed || older.FinishedAt != nil {
		t.Fatal("changed unrelated session")
	}
	if out, err := runComplete("3"); err == nil || !strings.Contains(err.Error(), "already complete") || out != "" {
		t.Fatalf("completion retry should reject the finished current session: output=%q error=%v", out, err)
	}
	if err := db.Model(&models.QuestionCompletion{}).Where("session_id = ?", 1).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("completion retry modified the older session: count=%d error=%v", count, err)
	}
	id, _, created, err := session.Start(context.Background(), path, false)
	if err != nil || !created || id != 3 {
		t.Fatalf("starting after completion should create a session: id=%d created=%v error=%v", id, created, err)
	}
}
