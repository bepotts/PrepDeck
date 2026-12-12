// This file selects random practice questions without replacement.
package draw

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"math/rand/v2"

	"prepdeck/internal/database"
	"prepdeck/internal/models"
	"prepdeck/internal/util"
)

// FromDatabase draws distinct stored questions with their category and topic metadata.
func FromDatabase(ctx context.Context, path string, count int) ([]util.Question, error) {
	db, closeDB, err := database.Open(path)
	if err != nil {
		return nil, err
	}
	defer closeDB()
	return FromDB(db.WithContext(ctx), count)
}

// FromDB selects questions using the caller's connection or transaction.
func FromDB(db *gorm.DB, count int) ([]util.Question, error) {
	var records []models.Question
	if err := db.Preload("Category").Preload("Topic").Order("id").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("read questions (apply Atlas migrations first): %w", err)
	}
	if len(records) < count {
		return nil, fmt.Errorf("need at least %d questions in the database; found %d; import questions with load", count, len(records))
	}
	questions := make([]util.Question, 0, len(records))
	for _, q := range records {
		questions = append(questions, util.Question{
			ID: q.ID, Title: q.Title, Difficulty: q.Difficulty, Description: q.Description,
			Tags: q.Tags, URL: q.URL, EstimatedMinutes: q.EstimatedMinutes,
			Category: q.Category.Name, Topic: q.Topic.Name,
		})
	}
	return Select(questions, count)
}

// Select draws count distinct entries from the bank without changing its order.
func Select(questions []util.Question, count int) ([]util.Question, error) {
	if count < 1 || count > len(questions) {
		return nil, fmt.Errorf("cannot draw %d questions from a bank of %d", count, len(questions))
	}
	indices := rand.Perm(len(questions))
	selected := make([]util.Question, count)
	for i := range selected {
		selected[i] = questions[indices[i]]
	}
	return selected, nil
}
