// This file completes numbered questions and finishes sessions atomically through GORM.
package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"prepdeck/internal/database"
	"prepdeck/internal/models"
)

// CompletedQuestions returns the IDs marked completed within one specific session.
func CompletedQuestions(ctx context.Context, path string, sessionID int64) (map[string]bool, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return nil, err
	}
	defer closeDB()
	var ids []string
	if err := db.WithContext(ctx).Model(&models.QuestionCompletion{}).Where("session_id = ? AND completed = ?", sessionID, true).Pluck("question_id", &ids).Error; err != nil {
		return nil, fmt.Errorf("load question completions: %w", err)
	}
	completed := make(map[string]bool, len(ids))
	for _, id := range ids {
		completed[id] = true
	}
	return completed, nil
}

// Complete marks a one-based question in the current session as completed without falling back to older sessions.
// Repeating a completion preserves its original completion timestamp.
func Complete(ctx context.Context, path string, number int) (int64, bool, error) {
	if number < 1 {
		return 0, false, fmt.Errorf("question number must be a positive integer")
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		return 0, false, err
	}
	defer closeDB()
	var record models.Session
	var finished bool
	// completeQuestion updates the question and session together or rolls back both.
	completeQuestion := func(tx *gorm.DB) error {
		record, finished = models.Session{}, false
		err := tx.Order("id DESC").First(&record).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("no unfinished session; start one with session")
		}
		if err != nil {
			return fmt.Errorf("find current session: %w", err)
		}
		if record.Completed || record.FinishedAt != nil {
			return fmt.Errorf("session %d is already complete; start a new session with session", record.ID)
		}
		var links []models.SessionQuestion
		if err := tx.Where("session_id = ?", record.ID).Order("question_id").Find(&links).Error; err != nil {
			return fmt.Errorf("load session questions: %w", err)
		}
		if number > len(links) {
			return fmt.Errorf("question number must be between 1 and %d", len(links))
		}
		completion := models.QuestionCompletion{SessionID: record.ID, QuestionID: links[number-1].QuestionID, Completed: true}
		if err := tx.Where("session_id = ? AND question_id = ?", record.ID, completion.QuestionID).FirstOrCreate(&completion).Error; err != nil {
			return fmt.Errorf("save question completion: %w", err)
		}
		if !completion.Completed {
			if err := tx.Model(&completion).Updates(map[string]any{"completed": true, "completed_at": time.Now().UTC()}).Error; err != nil {
				return fmt.Errorf("update question completion: %w", err)
			}
		}
		ids := make([]string, len(links))
		for i, link := range links {
			ids[i] = link.QuestionID
		}
		var count int64
		if err := tx.Model(&models.QuestionCompletion{}).Where("session_id = ? AND completed = ? AND question_id IN ?", record.ID, true, ids).Distinct("question_id").Count(&count).Error; err != nil {
			return fmt.Errorf("count completed questions: %w", err)
		}
		finished = count == int64(len(links))
		if finished {
			if err := tx.Model(&record).Updates(map[string]any{"completed": true, "finished_at": time.Now().UTC()}).Error; err != nil {
				return fmt.Errorf("finish session: %w", err)
			}
		}
		return nil
	}
	if err := database.WriteTransaction(ctx, db, completeQuestion); err != nil {
		return 0, false, err
	}
	return record.ID, finished, nil
}
