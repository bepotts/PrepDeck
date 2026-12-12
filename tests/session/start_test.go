// This file verifies atomic session lookup and creation under concurrent SQLite writers.
package session_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"prepdeck/internal/database"
	"prepdeck/internal/models"
	"prepdeck/internal/session"
	"prepdeck/internal/util"
)

// TestConcurrentStart verifies default invocations share one session while --new bypasses reuse.
func TestConcurrentStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent.db")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	for _, name := range []string{"categories", "topics", "questions", "sessions", "session_questions"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "sql", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(string(data)).Error; err != nil {
			t.Fatal(err)
		}
	}
	bank, err := util.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range bank[:6] {
		if err := database.SaveQuestion(db, q); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// result captures one concurrent session invocation without calling testing methods in a worker.
	type result struct {
		id        int64
		questions []util.Question
		created   bool
		err       error
	}
	// runConcurrent releases workers together to exercise separate SQLite connections.
	runConcurrent := func(workers int, forceNew bool) []result {
		t.Helper()
		ready := make(chan struct{})
		results := make([]result, workers)
		var group sync.WaitGroup
		for i := range workers {
			group.Add(1)
			// startSession records one worker's lookup-or-create result.
			go func() {
				defer group.Done()
				<-ready
				results[i].id, results[i].questions, results[i].created, results[i].err = session.Start(ctx, path, forceNew)
			}()
		}
		close(ready)
		group.Wait()
		return results
	}
	results := runConcurrent(8, false)
	created := 0
	var expected map[string]bool
	for _, r := range results {
		if r.err != nil || r.id != 1 || len(r.questions) != 3 {
			t.Fatalf("unexpected session result: %+v", r)
		}
		if r.created {
			created++
		}
		if expected == nil {
			expected = make(map[string]bool)
			for _, q := range r.questions {
				expected[q.ID] = true
			}
		}
		for _, q := range r.questions {
			if !expected[q.ID] {
				t.Fatal("concurrent callers returned different questions")
			}
		}
	}
	if created != 1 {
		t.Fatalf("created %d sessions, want one", created)
	}
	forced := runConcurrent(2, true)
	if forced[0].err != nil || forced[1].err != nil || !forced[0].created || !forced[1].created || forced[0].id == forced[1].id {
		t.Fatalf("forced sessions were not created independently: %+v", forced)
	}
	var count int64
	if err := db.Model(&models.Session{}).Count(&count).Error; err != nil || count != 3 {
		t.Fatalf("session count=%d error=%v", count, err)
	}
	if err := db.Model(&models.SessionQuestion{}).Count(&count).Error; err != nil || count != 9 {
		t.Fatalf("question link count=%d error=%v", count, err)
	}
}
