// This file verifies atomic session persistence using isolated SQLite databases.
package session_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"prepdeck/internal/session"
	"reflect"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"prepdeck/internal/models"
	"prepdeck/internal/util"
)

// TestCreate verifies question links, metadata reuse, and rollback after a failed insert.
func TestCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.db")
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
	bank, err := util.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	questions := bank[:3]
	for range 2 {
		id, err := session.Create(context.Background(), path, questions)
		if err != nil {
			t.Fatal(err)
		}
		var count, completed int
		if err := db.QueryRow("SELECT COUNT(*) FROM session_questions WHERE session_id = ?", id).Scan(&count); err != nil || count != 3 {
			t.Fatalf("session links = %d, error = %v", count, err)
		}
		if err := db.QueryRow("SELECT completed FROM sessions WHERE id = ?", id).Scan(&completed); err != nil || completed != 0 {
			t.Fatalf("completed = %d, error = %v", completed, err)
		}
	}
	var count int
	orm, err := gorm.Open(sqlite.New(sqlite.Config{DriverName: "sqlite", Conn: db}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	var saved models.Question
	if err := orm.Preload("Category").Preload("Topic").First(&saved, "id = ?", questions[0].ID).Error; err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.Tags, questions[0].Tags) || saved.Category.Name != questions[0].Category || saved.Topic.Name != questions[0].Topic {
		t.Fatalf("question did not round trip: %+v", saved)
	}
	var practice models.Session
	if err := orm.First(&practice, 1).Error; err != nil {
		t.Fatal(err)
	}
	if practice.CreatedAt.IsZero() || practice.FinishedAt != nil || practice.Completed {
		t.Fatalf("unexpected session: %+v", practice)
	}
	finished := time.Now().UTC().Truncate(time.Second)
	if err := orm.Model(&practice).Updates(map[string]any{"finished_at": finished, "completed": true}).Error; err != nil {
		t.Fatal(err)
	}
	if err := orm.First(&practice, 1).Error; err != nil {
		t.Fatal(err)
	}
	if practice.FinishedAt == nil || !practice.FinishedAt.Equal(finished) || !practice.Completed {
		t.Fatalf("session update did not round trip: %+v", practice)
	}
	completion := models.QuestionCompletion{QuestionID: questions[0].ID, SessionID: 1, Completed: true}
	if err := orm.Create(&completion).Error; err != nil {
		t.Fatal(err)
	}
	var loaded models.QuestionCompletion
	if err := orm.Preload("Question").Preload("Session").First(&loaded, completion.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !loaded.Completed || loaded.CompletedAt.IsZero() || loaded.Question.ID != questions[0].ID || loaded.Session.ID != 1 {
		t.Fatalf("completion did not round trip: %+v", loaded)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM questions").Scan(&count); err != nil || count != 3 {
		t.Fatalf("saved questions = %d, error = %v", count, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_link BEFORE INSERT ON session_questions BEGIN SELECT RAISE(ABORT, 'test failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := session.Create(context.Background(), path, bank[3:6]); err == nil {
		t.Fatal("expected failed link to abort session creation")
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&count); err != nil || count != 2 {
		t.Fatalf("sessions after rollback = %d, error = %v", count, err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM questions").Scan(&count); err != nil || count != 3 {
		t.Fatalf("questions after rollback = %d, error = %v", count, err)
	}
}

// TestCreateRejectsInvalidQuestions verifies validation before any database writes.
func TestCreateRejectsInvalidQuestions(t *testing.T) {
	for _, questions := range [][]util.Question{nil, {{ID: "a"}, {ID: "a"}, {ID: "b"}}, {{ID: "a"}, {ID: "b"}, {}}} {
		if _, err := session.Create(context.Background(), filepath.Join(t.TempDir(), "missing.db"), questions); err == nil {
			t.Fatal("expected invalid questions to fail")
		}
	}
}

// TestCreateRequiresExistingDatabase verifies that missing databases are not created implicitly.
func TestCreateRequiresExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	questions := []util.Question{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	if _, err := session.Create(context.Background(), path, questions); err == nil {
		t.Fatal("expected missing database error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("missing database was created: %v", err)
	}
}
