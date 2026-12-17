// This file tests validated file and directory imports and atomic database writes.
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

// TestLoadCommand verifies imports, idempotence, validation before writes, and rollback.
func TestLoadCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	for _, name := range []string{"categories", "topics", "questions"} {
		schema, err := os.ReadFile(filepath.Join("..", "..", "sql", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(schema)).Error; err != nil {
			t.Fatal(err)
		}
	}
	// runLoad executes the real command against the isolated test database.
	runLoad := func(args ...string) (string, error) {
		t.Helper()
		var output bytes.Buffer
		cmd := cli.RootCommand()
		cmd.SetOut(&output)
		cmd.SetArgs(append([]string{"load", "--database", path}, args...))
		err := cmd.Execute()
		return output.String(), err
	}
	good := filepath.Join("..", "test_files", "good")
	if out, err := runLoad(filepath.Join(good, "arrays.toml")); err != nil || !strings.Contains(out, "Loaded 1 questions") {
		t.Fatalf("output=%q error=%v", out, err)
	}
	for _, flag := range []string{"--directory", "-d"} {
		if _, err := runLoad(flag, good); err != nil {
			t.Fatal(err)
		}
	}
	var count int64
	if err := db.Model(&models.Question{}).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("questions=%d error=%v", count, err)
	}
	var question models.Question
	if err := db.Preload("Category").Preload("Topic").First(&question, "id = ?", "test-arrays-001").Error; err != nil {
		t.Fatal(err)
	}
	if question.Category.Name != "dsa" || question.Topic.Name != "arrays" || len(question.Tags) != 1 {
		t.Fatalf("unexpected question: %+v", question)
	}
	mixed := t.TempDir()
	valid, err := os.ReadFile(filepath.Join(good, "arrays.toml"))
	if err != nil {
		t.Fatal(err)
	}
	valid = bytes.ReplaceAll(valid, []byte("test-arrays-001"), []byte("new-question"))
	if err := os.WriteFile(filepath.Join(mixed, "a-valid.toml"), valid, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mixed, "z-invalid.toml"), []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := runLoad("-d", mixed); err == nil {
		t.Fatal("expected mixed directory to fail")
	}
	if err := db.Model(&models.Question{}).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("validation wrote data: %d, %v", count, err)
	}
	if err := os.Remove(filepath.Join(mixed, "z-invalid.toml")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mixed, "duplicate.toml"), valid, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := runLoad("-d", mixed); err == nil || !strings.Contains(err.Error(), "duplicate question ID") {
		t.Fatalf("expected duplicate ID error: %v", err)
	}
	if err := db.Exec("DELETE FROM questions").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DELETE FROM topics").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DELETE FROM categories").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`CREATE TRIGGER reject_question BEFORE INSERT ON questions WHEN NEW.id = 'test-strings-001' BEGIN SELECT RAISE(ABORT, 'test failure'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := runLoad("-d", good); err == nil {
		t.Fatal("expected database failure")
	}
	for _, model := range []any{&models.Question{}, &models.Category{}, &models.Topic{}} {
		if err := db.Model(model).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("partial import: %T count=%d error=%v", model, count, err)
		}
	}
}

// TestLoadValidatesBeforeOpeningDatabase verifies invalid input cannot create a database file.
func TestLoadValidatesBeforeOpeningDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	cmd := cli.RootCommand()
	cmd.SetArgs([]string{"load", "--database", path, "-d", filepath.Join("..", "test_files", "bad")})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "schema_version") {
		t.Fatalf("expected validation error: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("database unexpectedly created: %v", err)
	}
}
