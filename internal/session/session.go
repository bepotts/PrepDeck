// This file persists practice sessions and their questions in an Atlas-managed SQLite database.
package session

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"prepdeck/internal/database"
	"prepdeck/internal/models"
	"prepdeck/internal/util"
)

// Unfinished returns the latest unfinished session and its saved questions, if any.
func Unfinished(ctx context.Context, path string) (int64, []util.Question, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return 0, nil, err
	}
	defer closeDB()
	db = db.WithContext(ctx)
	var record models.Session
	err = db.Where("completed = ? AND finished_at IS NULL", false).Order("id DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, fmt.Errorf("find unfinished session: %w", err)
	}
	var links []models.SessionQuestion
	if err := db.Where("session_id = ?", record.ID).Order("question_id").Preload("Question.Category").Preload("Question.Topic").Find(&links).Error; err != nil {
		return 0, nil, fmt.Errorf("load session questions: %w", err)
	}
	if len(links) != 3 {
		return 0, nil, fmt.Errorf("session %d has %d questions, expected three", record.ID, len(links))
	}
	questions := make([]util.Question, 0, len(links))
	for _, link := range links {
		q := link.Question
		questions = append(questions, util.Question{
			ID: q.ID, Title: q.Title, Difficulty: q.Difficulty, Description: q.Description,
			Tags: q.Tags, URL: q.URL, EstimatedMinutes: q.EstimatedMinutes,
			Category: q.Category.Name, Topic: q.Topic.Name,
		})
	}
	return record.ID, questions, nil
}

// Create saves three distinct questions and their session atomically without migrating the database.
func Create(ctx context.Context, path string, questions []util.Question) (int64, error) {
	if len(questions) != 3 {
		return 0, fmt.Errorf("a session requires exactly three questions")
	}
	seen := make(map[string]bool)
	for _, q := range questions {
		if q.ID == "" || seen[q.ID] {
			return 0, fmt.Errorf("session questions must have distinct, nonempty IDs")
		}
		seen[q.ID] = true
	}
	db, closeDB, err := database.Open(path)
	if err != nil {
		return 0, err
	}
	defer closeDB()
	record := models.Session{}
	// saveSession persists the session and all links in one transaction.
	saveSession := func(tx *gorm.DB) error {
		if err := tx.Create(&record).Error; err != nil {
			return fmt.Errorf("create session (apply Atlas migrations first): %w", err)
		}
		links := make([]models.SessionQuestion, 0, len(questions))
		for _, q := range questions {
			if err := database.SaveQuestion(tx, q); err != nil {
				return err
			}
			links = append(links, models.SessionQuestion{SessionID: record.ID, QuestionID: q.ID})
		}
		if err := tx.Omit(clause.Associations).Create(&links).Error; err != nil {
			return fmt.Errorf("link session questions: %w", err)
		}
		return nil
	}
	if err := db.WithContext(ctx).Transaction(saveSession); err != nil {
		return 0, fmt.Errorf("save session: %w", err)
	}
	return record.ID, nil
}
