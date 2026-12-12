// This file persists practice sessions and their questions in an Atlas-managed SQLite database.
package session

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"prepdeck/internal/database"
	"prepdeck/internal/draw"
	"prepdeck/internal/models"
	"prepdeck/internal/util"
)

// Unfinished returns the current session if it is unfinished, without falling back to older sessions.
func Unfinished(ctx context.Context, path string) (int64, []util.Question, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return 0, nil, err
	}
	defer closeDB()
	db = db.WithContext(ctx)
	var record models.Session
	err = db.Order("id DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil, nil
	}
	if err != nil {
		return 0, nil, fmt.Errorf("find unfinished session: %w", err)
	}
	if record.Completed || record.FinishedAt != nil {
		return 0, nil, nil
	}
	questions, err := sessionQuestions(db, record.ID)
	return record.ID, questions, err
}

// sessionQuestions loads saved questions in their stable display order.
func sessionQuestions(db *gorm.DB, id int64) ([]util.Question, error) {
	var links []models.SessionQuestion
	if err := db.Where("session_id = ?", id).Order("question_id").Preload("Question.Category").Preload("Question.Topic").Find(&links).Error; err != nil {
		return nil, fmt.Errorf("load session questions: %w", err)
	}
	if len(links) != 3 {
		return nil, fmt.Errorf("session %d has %d questions, expected three", id, len(links))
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
	return questions, nil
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
	var id int64
	// saveSession resets attempt state and persists all records atomically.
	saveSession := func(tx *gorm.DB) error {
		var err error
		id, err = createSession(tx, questions)
		return err
	}
	if err := database.WriteTransaction(ctx, db, saveSession); err != nil {
		return 0, fmt.Errorf("save session: %w", err)
	}
	return id, nil
}

// createSession persists a session and its questions within the caller's transaction.
func createSession(tx *gorm.DB, questions []util.Question) (int64, error) {
	record := models.Session{}
	if err := tx.Create(&record).Error; err != nil {
		return 0, fmt.Errorf("create session (apply Atlas migrations first): %w", err)
	}
	links := make([]models.SessionQuestion, 0, len(questions))
	for _, q := range questions {
		if err := database.SaveQuestion(tx, q); err != nil {
			return 0, err
		}
		links = append(links, models.SessionQuestion{SessionID: record.ID, QuestionID: q.ID})
	}
	if err := tx.Omit(clause.Associations).Create(&links).Error; err != nil {
		return 0, fmt.Errorf("link session questions: %w", err)
	}
	return record.ID, nil
}

// Start atomically resumes the current unfinished session or creates one, with an explicit new-session bypass.
func Start(ctx context.Context, path string, forceNew bool) (int64, []util.Question, bool, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return 0, nil, false, err
	}
	defer closeDB()
	var id int64
	var questions []util.Question
	var created bool
	// findOrCreate runs after acquiring the SQLite write lock, preventing duplicate sessions.
	findOrCreate := func(tx *gorm.DB) error {
		id, questions, created = 0, nil, false
		if !forceNew {
			var current models.Session
			err := tx.Order("id DESC").First(&current).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("find current session: %w", err)
			}
			if err == nil && !current.Completed && current.FinishedAt == nil {
				id = current.ID
				questions, err = sessionQuestions(tx, id)
				return err
			}
		}
		selected, err := draw.FromDB(tx, 3)
		if err != nil {
			return err
		}
		id, err = createSession(tx, selected)
		if err != nil {
			return err
		}
		questions, created = selected, true
		return nil
	}
	if err := database.WriteTransaction(ctx, db, findOrCreate); err != nil {
		return 0, nil, false, err
	}
	return id, questions, created, nil
}
